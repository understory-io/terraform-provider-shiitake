package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/understory-io/terraform-provider-shiitake/internal/shiitake"
)

type clickHouseModel struct {
	User            types.String `tfsdk:"user"`
	Databases       []string     `tfsdk:"databases"`
	PublicDatabases []string     `tfsdk:"public_databases"`
	Reads           []string     `tfsdk:"reads"`
}

func clickHouseSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		MarkdownDescription: "The ClickHouse storage shiitake-server provisions for this slice, as `shiitake generate` " +
			"writes it into the `clickhouse` block of `.shiitake/registration.json`.\n\n" +
			"Leaving the block out means the slice does not declare its storage: nothing is sent and the server " +
			"keeps what it already holds. Removing the block therefore stops declaring it, and does not remove " +
			"the storage. Deploy a shiitake-server that knows `SliceSpec.clickhouse` first: an older one drops it, and " +
			"a declared block then shows a diff on every plan that no apply clears.",
		Optional: true,
		Attributes: map[string]schema.Attribute{
			"user": schema.StringAttribute{
				MarkdownDescription: "The ClickHouse user the slice runs as.",
				Required:            true,
			},
			"databases": schema.ListAttribute{
				MarkdownDescription: "Databases the slice owns and writes.",
				ElementType:         types.StringType,
				Required:            true,
			},
			"public_databases": schema.ListAttribute{
				MarkdownDescription: "The subset of `databases` other slices may read.",
				ElementType:         types.StringType,
				Required:            true,
			},
			"reads": schema.ListAttribute{
				MarkdownDescription: "Databases of other slices this slice reads: the manifest's `reads_from`.",
				ElementType:         types.StringType,
				Required:            true,
			},
		},
	}
}

func (m *clickHouseModel) toClient() *shiitake.ClickHouse {
	if m == nil {
		return nil
	}
	return &shiitake.ClickHouse{
		User:            m.User.ValueString(),
		Databases:       m.Databases,
		PublicDatabases: m.PublicDatabases,
		Reads:           m.Reads,
	}
}

// clickHouseFromClient keeps empty lists empty rather than null, because the
// generated block always writes all of them and a null would read as drift.
func clickHouseFromClient(ch *shiitake.ClickHouse) *clickHouseModel {
	if ch == nil {
		return nil
	}
	return &clickHouseModel{
		User:            types.StringValue(ch.User),
		Databases:       nonNil(ch.Databases),
		PublicDatabases: nonNil(ch.PublicDatabases),
		Reads:           nonNil(ch.Reads),
	}
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
