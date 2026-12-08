package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const triggerBlock = `
  trigger = {
    trigger = "change"
    runtime = "views"
    inputs  = ["dataset://bookings/bookings-events", "dataset://external/fx-rates"]
    passive = ["dataset://external/fx-rates"]
  }`

// In `shiitake generate`'s order, which is not the order the server stores.
const portsBlock = `
  ports = [{
    ref        = "bi://analytics/bi"
    database   = "analytics__bi"
    access     = "private"
    generation = "v0"
  }, {
    ref        = "dataset://analytics/fx-rates"
    database   = "analytics__fx_rates"
    access     = "private"
    generation = "v1"
  }]`

func TestSliceTriggerAndPortsAreSentOnlyWhenDeclared(t *testing.T) {
	fake, server := startFakeSchedule(t)
	declared := sliceConfig(server, triggerBlock+portsBlock)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerFactories(),
		Steps: []resource.TestStep{
			{Config: sliceConfig(server, "")},
			{
				Config: declared,
				Check:  fake.checkGraph("bookings-batch", "views", 2),
			},
			{Config: declared, PlanOnly: true},
			{
				Config: sliceConfig(server, ""),
				Check: resource.ComposeTestCheckFunc(
					fake.checkGraph("bookings-batch", "views", 2),
					resource.TestCheckNoResourceAttr("shiitake_slice.test", "trigger"),
					resource.TestCheckNoResourceAttr("shiitake_slice.test", "ports"),
				),
			},
		},
	})
}

func TestSliceDeclaringNoPortsPlansNoDiff(t *testing.T) {
	fake, server := startFakeSchedule(t)
	none := sliceConfig(server, "\n  ports = []")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerFactories(),
		Steps: []resource.TestStep{
			{Config: sliceConfig(server, portsBlock)},
			{
				Config: none,
				Check: resource.ComposeTestCheckFunc(
					fake.checkGraph("bookings-batch", "", 0),
					resource.TestCheckResourceAttr("shiitake_slice.test", "ports.#", "0"),
				),
			},
			{Config: none, PlanOnly: true},
		},
	})
}

func (f *fakeSchedule) checkGraph(name, runtime string, ports int) resource.TestCheckFunc {
	return func(*terraform.State) error {
		spec := f.stored(name)
		if spec == nil {
			return fmt.Errorf("slice %q is not registered", name)
		}
		if got := spec.GetTrigger().GetRuntime(); got != runtime {
			return fmt.Errorf("stored trigger.runtime = %q, want %q", got, runtime)
		}
		if spec.GetPorts() == nil {
			return fmt.Errorf("stored ports are unset, want %d declared", ports)
		}
		if got := len(spec.GetPorts().GetPorts()); got != ports {
			return fmt.Errorf("stored %d ports, want %d", got, ports)
		}
		return nil
	}
}
