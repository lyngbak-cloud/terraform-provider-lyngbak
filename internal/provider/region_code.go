package provider

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// shortcut: the short code is the long code's first segment (eu-east-1 is eu), true of every
// region today; read short_code from GET /regions once the Go client exposes it.
func sameRegion(a, b string) bool {
	short := func(code string) string { return strings.SplitN(code, "-", 2)[0] }
	return a == b || short(a) == b || short(b) == a
}

// The API answers with the short code; keep the spelling already in config or state
// so writing either code plans no change.
func keepRegion(prior types.String, got string) types.String {
	if knownString(prior) && sameRegion(prior.ValueString(), got) {
		return prior
	}
	return types.StringValue(got)
}
