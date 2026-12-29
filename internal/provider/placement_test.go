package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestPlacementValidateConfig(t *testing.T) {
	workloads := []struct {
		noun   string
		r      resource.ResourceWithValidateConfig
		s      schema.Schema
		values map[string]tftypes.Value
	}{
		{"app", &appResource{}, appSchema(), map[string]tftypes.Value{}},
		{"service", newServiceResource("lyngbak").(resource.ResourceWithValidateConfig), serviceSchema(), map[string]tftypes.Value{"service_type": dsStr("postgres")}},
		{"bucket", newBucketResource("lyngbak").(resource.ResourceWithValidateConfig), bucketSchema(), map[string]tftypes.Value{}},
	}
	for _, w := range workloads {
		with := func(extra map[string]tftypes.Value) string {
			values := map[string]tftypes.Value{}
			for k, v := range w.values {
				values[k] = v
			}
			for k, v := range extra {
				values[k] = v
			}
			return strings.Join(dataStoreErrors(t, w.r, w.s, values), "\n")
		}
		ok := []map[string]tftypes.Value{
			{"resource_id": dsStr("r")},
			{"billing": dsStr("resource"), "resource_id": dsStr("r")},
			{"billing": dsStr("pay_per_use")},
			{"billing": dsStr("workspace_pool"), "region_code": dsStr("eu")},
			{"billing": tftypes.NewValue(tftypes.String, tftypes.UnknownValue)},
		}
		for i, v := range ok {
			if errs := with(v); errs != "" {
				t.Errorf("%s ok case %d: %s", w.noun, i, errs)
			}
		}
		bad := []struct {
			values map[string]tftypes.Value
			want   string
		}{
			{map[string]tftypes.Value{}, "resource_id is required unless billing is pay_per_use or workspace_pool"},
			{map[string]tftypes.Value{"billing": dsStr("pay_per_use"), "resource_id": dsStr("r")}, "runs without a resource"},
			{map[string]tftypes.Value{"resource_id": dsStr("r"), "region_code": dsStr("eu")}, "`region_code` is only used with billing"},
		}
		for i, c := range bad {
			if errs := with(c.values); !strings.Contains(errs, c.want) {
				t.Errorf("%s bad case %d: errors %q do not mention %q", w.noun, i, errs, c.want)
			}
		}
		if w.noun == "bucket" {
			continue
		}
		require(t, with(map[string]tftypes.Value{"billing": dsStr("pay_per_use"), "size": dsStr("hobby-1c-2g"), "tier": dsStr("hobby")}) == "")
		for _, c := range []struct {
			values map[string]tftypes.Value
			want   string
		}{
			{map[string]tftypes.Value{"resource_id": dsStr("r"), "size": dsStr("hobby-1c-2g")}, "`size` is only used with billing"},
			{map[string]tftypes.Value{"resource_id": dsStr("r"), "tier": dsStr("pro")}, "`tier` is only used with billing"},
			{map[string]tftypes.Value{"billing": dsStr("pay_per_use"), "size": dsStr("hobby-1c-2g"), "tier": dsStr("pro")}, "`size` hobby-1c-2g is a hobby size"},
			{map[string]tftypes.Value{"billing": dsStr("pay_per_use"), "cpu_size": dsNum(0.5)}, "takes `size`, not `cpu_size` and `ram_size`"},
			{map[string]tftypes.Value{"billing": dsStr("workspace_pool"), "ram_size": dsNum(512)}, "takes `size`, not `cpu_size` and `ram_size`"},
		} {
			if errs := with(c.values); !strings.Contains(errs, c.want) {
				t.Errorf("%s: errors %q do not mention %q", w.noun, errs, c.want)
			}
		}
	}
	storage := map[string]tftypes.Value{"service_type": dsStr("shared_storage"), "mount_point": dsStr("/data"), "billing": dsStr("pay_per_use"), "size": dsStr("hobby-1c-2g")}
	require(t, strings.Contains(strings.Join(dataStoreErrors(t, newServiceResource("lyngbak").(resource.ResourceWithValidateConfig), serviceSchema(), storage), "\n"), "`size` is not supported for a shared_storage service"))
}

func TestPlacementReplaces(t *testing.T) {
	ctx := context.Background()
	obj := tftypes.NewValue(tftypes.Object{}, map[string]tftypes.Value{})
	run := func(m planmodifier.String, state, plan types.String) bool {
		req := planmodifier.StringRequest{
			State: tfsdk.State{Raw: obj}, Plan: tfsdk.Plan{Raw: obj},
			StateValue: state, PlanValue: plan, ConfigValue: plan,
		}
		resp := &planmodifier.StringResponse{PlanValue: plan}
		m.PlanModifyString(ctx, req, resp)
		return resp.RequiresReplace
	}
	s, null := types.StringValue, types.StringNull()

	billing := billingAttribute("app").PlanModifiers[0]
	require(t, !run(billing, null, s("resource")))
	require(t, !run(billing, s("pay_per_use"), s("workspace_pool")))
	require(t, run(billing, s("resource"), s("pay_per_use")))
	require(t, run(billing, s("workspace_pool"), s("resource")))
	require(t, run(billing, null, s("pay_per_use")))
	require(t, run(billing, s("resource"), types.StringUnknown()))

	tier := tierAttribute("app").PlanModifiers[0]
	require(t, run(tier, s("hobby"), s("pro")))
	require(t, !run(tier, null, s("pro")))
	require(t, !run(tier, s("pro"), null))

	size := sizeAttribute("app").PlanModifiers[0]
	require(t, run(size, s("hobby-1c-2g"), s("pro-1c-2g")))
	require(t, run(size, s("pro-2c-4g"), s("hobby-2c-4g")))
	require(t, run(size, s("free"), s("pro-1c-2g")))
	require(t, !run(size, s("hobby-1c-2g"), s("hobby-2c-4g")))
	require(t, !run(size, s("pro-1c-2g"), s("pro-4c-8g")))
	require(t, !run(size, s("free"), s("hobby-1c-2g")))
	require(t, !run(size, null, s("pro-1c-2g")))
	require(t, !run(size, s("pro-1c-2g"), null))
	require(t, !run(size, s("hobby-1c-2g"), types.StringUnknown()))

	region := serviceSchema().Attributes["region_code"].(schema.StringAttribute).PlanModifiers[0]
	require(t, !run(region, null, s("eu")))
	require(t, !run(region, s("eu"), s("eu-east-1")))
	require(t, !run(region, s("eu"), null))
	require(t, run(region, s("eu"), s("us")))
}

func TestKeepBilling(t *testing.T) {
	s := types.StringValue
	require(t, keepBilling(s("pay_per_use"), "workspace_pool").Equal(s("pay_per_use")))
	require(t, keepBilling(s("workspace_pool"), "pay_per_use").Equal(s("workspace_pool")))
	require(t, keepBilling(types.StringNull(), "workspace_pool").Equal(s("workspace_pool")))
	require(t, keepBilling(types.StringUnknown(), "pay_per_use").Equal(s("pay_per_use")))
	require(t, keepBilling(s("resource"), "pay_per_use").Equal(s("pay_per_use")))
	require(t, keepBilling(types.StringNull(), "").Equal(s("resource")))
}
