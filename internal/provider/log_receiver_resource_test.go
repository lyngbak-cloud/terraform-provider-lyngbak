package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/lyngbak-cloud/lyngbak-go"
)

func TestLogReceiverSchema(t *testing.T) {
	s := logReceiverSchema()
	if diags := s.ValidateImplementation(context.Background()); diags.HasError() {
		t.Fatal(diags)
	}
	checkResourceDescriptions(t, "", s.Attributes)
	require(t, slices.Equal(replacedAttributes(s), []string{"kind"}))
	credentials := s.Attributes["credentials"].(schema.SingleNestedAttribute)
	require(t, credentials.Optional && !credentials.Computed)
	for _, name := range []string{"username", "password", "api_key", "access_key_id", "secret_access_key"} {
		require(t, credentials.Attributes[name].IsSensitive())
	}
	require(t, len(credentials.Attributes) == len(logCredentialTypes))
	for _, name := range []string{"projects", "apps", "services"} {
		require(t, s.Attributes[name].IsOptional() && !s.Attributes[name].IsComputed())
	}
}

func TestLogStorageSchema(t *testing.T) {
	s := logStorageSchema()
	if diags := s.ValidateImplementation(context.Background()); diags.HasError() {
		t.Fatal(diags)
	}
	checkResourceDescriptions(t, "", s.Attributes)
	replaced := replacedAttributes(s)
	slices.Sort(replaced)
	require(t, slices.Equal(replaced, []string{"scope", "scope_id"}))
}

func TestLogReceiverFreeTierWarnings(t *testing.T) {
	cell := func(set string, automatic bool) map[string]lyngbak.LogRoutingCell {
		return map[string]lyngbak.LogRoutingCell{"lr1": {Set: &set, Automatic: automatic}}
	}
	apps := types.MapValueMust(types.StringType, map[string]attr.Value{"a": types.StringValue("on"), "b": types.StringValue("off")})
	m := logReceiverModel{ID: types.StringValue("lr1"), Apps: apps}
	diags := m.refreshCells(map[logTarget]lyngbak.LogRoutingRow{
		{"app", "a"}: {Name: "hobby", Free: true, Cells: cell("off", true)},
		{"app", "b"}: {Name: "other", Free: true, Cells: cell("off", true)},
	})
	require(t, !diags.HasError() && diags.WarningsCount() == 1 && strings.Contains(diags[0].Detail(), "hobby (app a)"))
	require(t, m.Apps.Equal(apps))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"rows":[
			{"level":"app","uuid":"new","name":"hobby","free":true,"cells":{"lr1":{"set":"off","automatic":true}}},
			{"level":"app","uuid":"auto","name":"auto","free":true,"cells":{"lr1":{"set":"off","automatic":true}}},
			{"level":"app","uuid":"own","name":"mine","free":true,"cells":{"lr1":{"set":"off","automatic":false}}}],
			"pagination":{"page":1,"limit":500,"total":3}}`)
	}))
	defer server.Close()
	r := &logReceiverResource{base{client: lyngbak.New("x", lyngbak.WithBaseURL(server.URL))}}
	offs, others, diags := r.changedCells(context.Background(), "lr1",
		map[logTarget]string{{"app", "new"}: "on"},
		map[logTarget]string{{"app", "auto"}: "off", {"app", "own"}: "off", {"app", "gone"}: "on"})
	require(t, len(offs) == 0 && len(others) == 0 && !diags.HasError() && diags.WarningsCount() == 2)
	var details []string
	for _, d := range diags {
		details = append(details, d.Detail())
	}
	all := strings.Join(details, "\n")
	require(t, strings.Contains(all, "hobby (app new)") && strings.Contains(all, "after an upgrade") && strings.Contains(all, "mine (app own)"))
}

func TestLogStorageFreeTierWarning(t *testing.T) {
	ctx := context.Background()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"rows":[{"level":"app","uuid":"a","name":"hobby","free":true,"cells":{"log_storage":{"set":"off"}}}],"pagination":{"page":1,"limit":500,"total":1}}`)
	}))
	defer server.Close()
	r := &logStorageResource{base{client: lyngbak.New("x", lyngbak.WithBaseURL(server.URL))}}
	s := logStorageSchema()
	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
	if diags := state.Set(ctx, &logStorageModel{ID: types.StringValue("app/a"), Scope: types.StringValue("app"), ScopeID: types.StringValue("a"), Value: types.StringValue("off")}); diags.HasError() {
		t.Fatal(diags)
	}
	resp := resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, &resp)
	require(t, !resp.Diagnostics.HasError() && resp.Diagnostics.WarningsCount() == 1 && strings.Contains(resp.Diagnostics[0].Detail(), "hobby (app a)"))
	require(t, !resp.State.Raw.IsNull())
}

func TestDiscardLogReceiverAfterCancel(t *testing.T) {
	deleted := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		deleted = r.Method == http.MethodDelete && r.URL.Path == "/api/v1/log_receivers/lr1"
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	r := &logReceiverResource{base{client: lyngbak.New("x", lyngbak.WithBaseURL(server.URL))}}
	s := logReceiverSchema()
	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(context.Background()), nil)}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	require(t, !r.discard(ctx, "lr1", &state).HasError() && deleted)
}
