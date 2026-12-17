package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestLongRegionCode(t *testing.T) {
	for value, ok := range map[string]bool{"eu-east-1": true, "us-east-1": true, "eu": false, "us": false, "": false} {
		req := validator.StringRequest{Path: path.Root("region_code"), ConfigValue: types.StringValue(value)}
		var resp validator.StringResponse
		longRegionCode().ValidateString(context.Background(), req, &resp)
		if resp.Diagnostics.HasError() == ok {
			t.Errorf("%q: ok=%v, diags=%v", value, ok, resp.Diagnostics)
		}
	}
}
