package provider

import (
	"cmp"
	"context"
	"net"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	shiitakev1 "github.com/understory-io/terraform-provider-shiitake/gen/shiitake/v1"
)

// fakeSchedule keeps registrations in memory with the server's rules: a block
// the request leaves unset keeps the stored one, ports are stored sorted by
// ref (dataset before bi), and declared-empty ports read back as unset.
type fakeSchedule struct {
	shiitakev1.UnimplementedScheduleServiceServer

	mu        sync.Mutex
	slices    map[string]*shiitakev1.SliceSpec
	registers int
}

func startFakeSchedule(t *testing.T) (*fakeSchedule, string) {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeSchedule{slices: map[string]*shiitakev1.SliceSpec{}}
	srv := grpc.NewServer()
	shiitakev1.RegisterScheduleServiceServer(srv, fake)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	return fake, "http://" + lis.Addr().String()
}

func (f *fakeSchedule) RegisterSlice(_ context.Context, req *shiitakev1.RegisterSliceRequest) (*shiitakev1.RegisterSliceResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	spec := proto.Clone(req.GetSpec()).(*shiitakev1.SliceSpec)
	if old, ok := f.slices[spec.GetName()]; ok {
		keepUnset(spec, old)
	}
	slices.SortFunc(spec.GetPorts().GetPorts(), func(a, b *shiitakev1.DeclaredPort) int {
		return cmp.Or(cmp.Compare(portKind(a.GetRef()), portKind(b.GetRef())), cmp.Compare(a.GetRef(), b.GetRef()))
	})
	f.slices[spec.GetName()] = spec
	f.registers++
	return &shiitakev1.RegisterSliceResponse{Name: spec.GetName()}, nil
}

func (f *fakeSchedule) GetSlice(_ context.Context, req *shiitakev1.GetSliceRequest) (*shiitakev1.GetSliceResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	spec, ok := f.slices[req.GetName()]
	if !ok {
		return &shiitakev1.GetSliceResponse{}, nil
	}
	read := proto.Clone(spec).(*shiitakev1.SliceSpec)
	if len(read.GetPorts().GetPorts()) == 0 {
		read.Ports = nil
	}
	return &shiitakev1.GetSliceResponse{Found: true, State: &shiitakev1.SliceState{Spec: read}}, nil
}

func portKind(ref string) int {
	if strings.HasPrefix(ref, "dataset://") {
		return 0
	}
	return 1
}

func keepUnset(spec, old *shiitakev1.SliceSpec) {
	if spec.Clickhouse == nil {
		spec.Clickhouse = old.GetClickhouse()
	}
	if spec.Trigger == nil {
		spec.Trigger = old.GetTrigger()
	}
	if spec.Ports == nil {
		spec.Ports = old.GetPorts()
	}
}

func (f *fakeSchedule) PruneSlice(_ context.Context, req *shiitakev1.PruneSliceRequest) (*shiitakev1.PruneSliceResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.slices, req.GetName())
	return &shiitakev1.PruneSliceResponse{}, nil
}

func (f *fakeSchedule) stored(name string) *shiitakev1.SliceSpec {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.slices[name]
}

func (f *fakeSchedule) registerCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.registers
}

func providerFactories() map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"shiitake": providerserver.NewProtocol6WithError(New("test")()),
	}
}
