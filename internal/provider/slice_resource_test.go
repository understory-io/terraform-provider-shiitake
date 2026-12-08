package provider

import (
	"fmt"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const clickHouseBlock = `
  clickhouse = {
    user             = "shiitake_bookings_batch"
    databases        = ["bookings__internal", "bookings__bookings"]
    public_databases = ["bookings__bookings"]
    reads            = []
  }`

func sliceConfig(server, extra string) string {
	return fmt.Sprintf(`
provider "shiitake" {
  server = %q
}

resource "shiitake_slice" "test" {
  name    = "bookings-batch"
  project = "canopy-models"
  domain  = "payments"
  image   = "ghcr.io/understory-io/canopy-models/payments/bookings/batch:abc1234"
%s
}
`, server, extra)
}

func TestSliceClickHouseIsSentOnlyWhenDeclared(t *testing.T) {
	fake, server := startFakeSchedule(t)
	without := sliceConfig(server, "")
	with := sliceConfig(server, clickHouseBlock)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerFactories(),
		Steps: []resource.TestStep{
			{
				Config: without,
				Check:  fake.checkClickHouseUser("bookings-batch", ""),
			},
			{
				Config: with,
				Check: resource.ComposeTestCheckFunc(
					fake.checkClickHouseUser("bookings-batch", "shiitake_bookings_batch"),
					resource.TestCheckResourceAttr("shiitake_slice.test", "clickhouse.public_databases.0", "bookings__bookings"),
					resource.TestCheckResourceAttr("shiitake_slice.test", "clickhouse.reads.#", "0"),
				),
			},
			{
				Config:   with,
				PlanOnly: true,
			},
			{
				Config: without,
				Check: resource.ComposeTestCheckFunc(
					fake.checkClickHouseUser("bookings-batch", "shiitake_bookings_batch"),
					resource.TestCheckNoResourceAttr("shiitake_slice.test", "clickhouse"),
				),
			},
		},
	})
}

func TestSliceWithoutDeclaredBlocksPlansNoDiffAgainstAServerThatHoldsThem(t *testing.T) {
	fake, server := startFakeSchedule(t)
	var registers int

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: providerFactories(),
		Steps: []resource.TestStep{
			{Config: sliceConfig(server, clickHouseBlock+triggerBlock+portsBlock)},
			{
				Config: sliceConfig(server, ""),
				Check: func(*terraform.State) error {
					registers = fake.registerCount()
					return nil
				},
			},
			{
				Config:   sliceConfig(server, ""),
				PlanOnly: true,
				Check: func(*terraform.State) error {
					if got := fake.registerCount(); got != registers {
						return fmt.Errorf("a no-diff plan registered the slice: %d registrations, want %d", got, registers)
					}
					return nil
				},
			},
		},
	})
}

func (f *fakeSchedule) checkClickHouseUser(name, want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		spec := f.stored(name)
		if spec == nil {
			return fmt.Errorf("slice %q is not registered", name)
		}
		got := spec.GetClickhouse().GetUser()
		if got != want {
			return fmt.Errorf("stored clickhouse.user = %q, want %q", got, want)
		}
		if want != "" && !slices.Equal(spec.GetClickhouse().GetDatabases(), []string{"bookings__internal", "bookings__bookings"}) {
			return fmt.Errorf("stored clickhouse.databases = %v", spec.GetClickhouse().GetDatabases())
		}
		return nil
	}
}
