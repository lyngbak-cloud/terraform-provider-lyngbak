package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const billingResource = "resource"

// A state written before billing existed has none, and everything then ran on a resource.
func onResource(v types.String) bool {
	return v.IsNull() || v.ValueString() == billingResource
}

func billingAttribute(noun string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional: true, Computed: true,
		Default: stringdefault.StaticString(billingResource),
		MarkdownDescription: "Where the " + noun + " runs: `resource` (the default) on the compute resource named by `resource_id`, `pay_per_use` without a resource on Usage Billing (not on an enterprise contract), or `workspace_pool` without a resource in an enterprise contract's pool, refused when the pool has no room. " +
			"In a workspace without a subscription the first workload on Usage Billing is refused with a checkout link; complete it and apply again. " +
			"Moving between a resource and the other two replaces the " + noun + ". The API reports `workspace_pool` for a workload without a resource while the workspace is on an enterprise contract and `pay_per_use` otherwise; the configured value is kept, so signing or ending a contract plans no change, and changing it between `pay_per_use` and `workspace_pool` sends nothing to the API.",
		Validators: []validator.String{stringvalidator.OneOf(billingResource, "pay_per_use", "workspace_pool")},
		PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIf(func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
			resp.RequiresReplace = req.PlanValue.IsUnknown() || onResource(req.StateValue) != onResource(req.PlanValue)
		}, "Moving between a resource and Usage Billing or the workspace pool replaces it.", "Moving between a resource and Usage Billing or the workspace pool replaces it.")},
	}
}

func keepBilling(prior types.String, got string) types.String {
	if got == "" {
		got = billingResource
	}
	if knownString(prior) && !onResource(prior) && got != billingResource {
		return prior
	}
	return types.StringValue(got)
}

func placementRegionAttribute(noun string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional: true, Computed: true,
		MarkdownDescription: "Region code, for example `eu`; the long code, such as `eu-east-1`, works too. Set it only with `billing` `pay_per_use` or `workspace_pool`: when omitted the API picks a region the workspace already runs in, or the first active region. On a resource it is the resource's region. Changing it to another region replaces the " + noun + ".",
		PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown(), requiresReplaceIfOtherRegion()},
	}
}

func sizeAttribute(noun string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		MarkdownDescription: "With `billing` `pay_per_use` or `workspace_pool`, a size code from `GET /api/v1/workspace/pay_per_use/sizes`, for example `hobby-1c-2g`. It sets `cpu_size` and `ram_size`, which cannot be configured then. Changing it resizes the " + noun + " in place within its CPU class; changing it to a size of the other class (`hobby-` to `pro-` or back) replaces the " + noun + ". Setting it where it was empty, as after import or on the default size, never replaces, and the API refuses a size of the other class then. Write-only: the API does not return it, so it is kept from the configuration and is empty after import.",
		PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIf(func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
			from, to := sizeClass(req.StateValue.ValueString()), sizeClass(req.PlanValue.ValueString())
			resp.RequiresReplace = from != "" && to != "" && from != to
		}, "Changing to a size of the other CPU class replaces it.", "Changing to a size of the other CPU class replaces it.")},
	}
}

// shortcut: the class is read from the code's prefix, as the API names its sizes (free runs on shared CPU); revisit if the API adds a class.
func sizeClass(size string) string {
	switch {
	case size == "free" || strings.HasPrefix(size, "hobby-"):
		return "hobby"
	case strings.HasPrefix(size, "pro-"):
		return "pro"
	}
	return ""
}

func tierAttribute(noun string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional:            true,
		MarkdownDescription: "With `billing` `pay_per_use` or `workspace_pool`, the CPU class: `hobby` (shared CPU, the default) or `pro` (dedicated). A `size` implies its class, so this is only needed for the default size of `pro`. Set with `size`, it must be the size's class. Changing it between `hobby` and `pro` replaces the " + noun + "; setting it where it was empty, as after import, or removing it does not. Write-only: the API does not return it, so it is kept from the configuration and is empty after import.",
		Validators:          []validator.String{stringvalidator.OneOf("hobby", "pro")},
		PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIf(func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
			resp.RequiresReplace = !req.StateValue.IsNull() && !req.PlanValue.IsNull()
		}, "Changing the CPU class replaces it.", "Changing the CPU class replaces it.")},
	}
}

func validatePlacement(cfg tfsdk.Config, noun string) diag.Diagnostics {
	var diags diag.Diagnostics
	c := newDataStoreConfig(cfg)
	billing, known := c.str("billing")
	if !c.set("billing") {
		billing, known = billingResource, true
	}
	if !known {
		return diags
	}
	refuse := func(name, detail string) {
		if c.set(name) {
			diags.AddAttributeError(path.Root(name), "Unsupported attribute", detail)
		}
	}
	if billing == billingResource {
		if v, ok := c["resource_id"]; ok && v.IsNull() {
			diags.AddAttributeError(path.Root("resource_id"), "Missing resource_id", "resource_id is required unless billing is pay_per_use or workspace_pool.")
		}
		for _, n := range []string{"region_code", "size", "tier"} {
			refuse(n, fmt.Sprintf("`%s` is only used with billing `pay_per_use` or `workspace_pool`; on a resource the %s takes the resource's.", n, noun))
		}
		return diags
	}
	refuse("resource_id", fmt.Sprintf("`resource_id` is not used with billing `%s`: the %s runs without a resource.", billing, noun))
	for _, n := range []string{"cpu_size", "ram_size"} {
		refuse(n, fmt.Sprintf("A %s with billing `%s` takes `size`, not `cpu_size` and `ram_size`.", noun, billing))
	}
	size, _ := c.str("size")
	if tier, ok := c.str("tier"); ok && sizeClass(size) != "" && sizeClass(size) != tier {
		diags.AddAttributeError(path.Root("tier"), "Conflicting tier", fmt.Sprintf("`size` %s is a %s size, so `tier` cannot be %s. A size implies its class: leave `tier` out.", size, sizeClass(size), tier))
	}
	return diags
}

// The API resizes to the size's CPU and RAM, which the plan cannot know.
func planSizeChange(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var planSize, stateSize types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("size"), &planSize)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("size"), &stateSize)...)
	if resp.Diagnostics.HasError() || planSize.IsNull() || planSize.Equal(stateSize) {
		return
	}
	for _, n := range []string{"cpu_size", "ram_size"} {
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root(n), types.Float64Unknown())...)
	}
}
