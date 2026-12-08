package provider

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/understory-io/terraform-provider-shiitake/internal/shiitake"
)

type triggerModel struct {
	Trigger types.String `tfsdk:"trigger"`
	Runtime types.String `tfsdk:"runtime"`
	Inputs  []string     `tfsdk:"inputs"`
	Passive []string     `tfsdk:"passive"`
}

type portModel struct {
	Ref        types.String `tfsdk:"ref"`
	Database   types.String `tfsdk:"database"`
	Access     types.String `tfsdk:"access"`
	Generation types.String `tfsdk:"generation"`
}

const graphRequirement = "Deploy a shiitake-server that knows `SliceSpec.trigger` and `SliceSpec.ports` first: " +
	"an older one drops them, and a declared block then shows a diff on every plan that no apply clears."

func triggerSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		MarkdownDescription: "What makes the slice due and what it reads, as `shiitake generate` writes it into the " +
			"`trigger` block of `.shiitake/registration.json`.\n\n" +
			"Leaving it out means the slice does not declare it: nothing is sent and the server keeps what it " +
			"already holds. " + graphRequirement,
		Optional: true,
		Attributes: map[string]schema.Attribute{
			"trigger": keywordAttribute("`schedule` (runs on its cron) or `change` (runs when an input moves).",
				"schedule", "change"),
			"runtime": keywordAttribute("`container` (runs the image) or `views` (refreshes views in place).",
				"container", "views"),
			"inputs": schema.ListAttribute{
				MarkdownDescription: "Dataset keys the slice reads, e.g. `dataset://crm/companies`.",
				ElementType:         types.StringType,
				Required:            true,
			},
			"passive": schema.ListAttribute{
				MarkdownDescription: "The inputs that are read but never a reason to run.",
				ElementType:         types.StringType,
				Required:            true,
			},
		},
	}
}

// portsSchema is a set because the server stores ports sorted by ref, not in
// the order `shiitake generate` writes them; a list would never settle.
func portsSchema() schema.SetNestedAttribute {
	return schema.SetNestedAttribute{
		MarkdownDescription: "The ports the slice produces, as `shiitake generate` writes them into the `ports` " +
			"array of `.shiitake/registration.json`.\n\n" +
			"Leaving it out means the slice does not declare them: nothing is sent and the server keeps what it " +
			"already holds. An empty set declares that the slice produces none. A port moving between two slices " +
			"can fail the apply if the gaining slice registers first; a second apply settles it. " + graphRequirement,
		Optional: true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"ref": schema.StringAttribute{
					MarkdownDescription: "`dataset://<domain>/<name>` or `bi://<domain>/<name>`.",
					Required:            true,
				},
				"database": schema.StringAttribute{
					MarkdownDescription: "The port's database, `<domain>__<name>`.",
					Required:            true,
				},
				"access":     keywordAttribute("`public` or `private`.", "public", "private"),
				"generation": schema.StringAttribute{MarkdownDescription: "E.g. `v1`.", Required: true},
			},
		},
	}
}

func keywordAttribute(description string, keywords ...string) schema.StringAttribute {
	return schema.StringAttribute{
		MarkdownDescription: description,
		Required:            true,
		Validators:          []validator.String{stringvalidator.OneOf(keywords...)},
	}
}

func (m *triggerModel) toClient() *shiitake.Trigger {
	if m == nil {
		return nil
	}
	return &shiitake.Trigger{
		Trigger: m.Trigger.ValueString(),
		Runtime: m.Runtime.ValueString(),
		Inputs:  m.Inputs,
		Passive: m.Passive,
	}
}

func triggerFromClient(t *shiitake.Trigger) *triggerModel {
	if t == nil {
		return nil
	}
	return &triggerModel{
		Trigger: types.StringValue(t.Trigger),
		Runtime: types.StringValue(t.Runtime),
		Inputs:  nonNil(t.Inputs),
		Passive: nonNil(t.Passive),
	}
}

func portsToClient(ports *[]portModel) *[]shiitake.Port {
	if ports == nil {
		return nil
	}
	out := make([]shiitake.Port, 0, len(*ports))
	for _, p := range *ports {
		out = append(out, shiitake.Port{
			Ref:        p.Ref.ValueString(),
			Database:   p.Database.ValueString(),
			Access:     p.Access.ValueString(),
			Generation: p.Generation.ValueString(),
		})
	}
	return &out
}

// portsFromClient reads unset as an empty set: the server returns a declared
// "none" as unset, and the caller only refreshes ports that were declared.
func portsFromClient(ports *[]shiitake.Port) *[]portModel {
	out := []portModel{}
	if ports == nil {
		return &out
	}
	for _, p := range *ports {
		out = append(out, portModel{
			Ref:        types.StringValue(p.Ref),
			Database:   types.StringValue(p.Database),
			Access:     types.StringValue(p.Access),
			Generation: types.StringValue(p.Generation),
		})
	}
	return &out
}
