package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/lyngbak-cloud/terraform-provider-lyngbak/internal/acctest"
)

var fakeSizes = map[string][2]float64{"hobby-1c-2g": {1, 2048}, "hobby-2c-4g": {2, 4096}}

type placementFake struct {
	mu       sync.Mutex
	billing  string
	size     string
	post     map[string]any
	puts     []map[string]any
	deleted  bool
	server   *httptest.Server
	itemPath string
	item     func(f *placementFake) map[string]any
}

func newPlacementFake(collection, id string, item func(f *placementFake) map[string]any) *placementFake {
	f := &placementFake{billing: "pay_per_use", itemPath: collection + "/" + id, item: item}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == collection && r.Method == http.MethodPost:
			json.NewDecoder(r.Body).Decode(&f.post)
			f.size, _ = f.post["size"].(string)
		case r.URL.Path == f.itemPath && r.Method == http.MethodGet && !f.deleted:
		case r.URL.Path == f.itemPath && r.Method == http.MethodPut:
			var in map[string]any
			json.NewDecoder(r.Body).Decode(&in)
			f.puts = append(f.puts, in)
			if s, ok := in["size"].(string); ok {
				f.size = s
			}
		case r.URL.Path == f.itemPath && r.Method == http.MethodDelete:
			f.deleted = true
			w.WriteHeader(http.StatusNoContent)
			return
		default:
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"error":"not found"}`)
			return
		}
		out := f.item(f)
		out["billing"], out["resource_id"] = f.billing, nil
		json.NewEncoder(w).Encode(out)
	}))
	return f
}

func (f *placementFake) cpuRAM() (float64, float64) {
	s := fakeSizes[f.size]
	return s[0], s[1]
}

func (f *placementFake) config(body string) string {
	return fmt.Sprintf(`
provider "lyngbak" {
  api_url      = "%s/api/v1"
  api_token    = "x"
  workspace_id = "w"
}
%s`, f.server.URL, body)
}

func (f *placementFake) set(billing string) func() {
	return func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.billing = billing
	}
}

func (f *placementFake) check(fn func() error) resource.TestCheckFunc {
	return func(*terraform.State) error {
		f.mu.Lock()
		defer f.mu.Unlock()
		return fn()
	}
}

func (f *placementFake) sent(want map[string]any, absent ...string) resource.TestCheckFunc {
	return f.check(func() error {
		for k, v := range want {
			if f.post[k] != v {
				return fmt.Errorf("create sent %s = %v, want %v (body %v)", k, f.post[k], v, f.post)
			}
		}
		for _, k := range absent {
			if _, ok := f.post[k]; ok {
				return fmt.Errorf("create sent %s (body %v)", k, f.post)
			}
		}
		return nil
	})
}

func (f *placementFake) resized(to string) resource.TestCheckFunc {
	return f.check(func() error {
		if len(f.puts) != 1 || f.puts[0]["size"] != to {
			return fmt.Errorf("updates = %v, want one with size %s", f.puts, to)
		}
		return nil
	})
}

func (f *placementFake) checkDeleted(*terraform.State) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.deleted {
		return fmt.Errorf("%s was not deleted", f.itemPath)
	}
	return nil
}

func placementSteps(f *placementFake, address, config string, sized bool) []resource.TestStep {
	checks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(address, "billing", "pay_per_use"),
		resource.TestCheckNoResourceAttr(address, "resource_id"),
		resource.TestCheckResourceAttr(address, "region_code", "eu"),
		f.sent(map[string]any{"billing": "pay_per_use", "region_code": "eu"}, "resource_id", "cpu_size", "ram_size"),
	}
	if sized {
		checks = append(checks,
			resource.TestCheckResourceAttr(address, "cpu_size", "1"),
			resource.TestCheckResourceAttr(address, "ram_size", "2048"),
			f.sent(map[string]any{"size": "hobby-1c-2g"}),
		)
	}
	steps := []resource.TestStep{
		{Config: f.config(config), Check: resource.ComposeAggregateTestCheckFunc(checks...)},
		{PreConfig: f.set("workspace_pool"), Config: f.config(config), PlanOnly: true},
	}
	if sized {
		steps = append(steps, resource.TestStep{
			Config: f.config(strings.Replace(config, "hobby-1c-2g", "hobby-2c-4g", 1)),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(address, "billing", "pay_per_use"),
				resource.TestCheckResourceAttr(address, "cpu_size", "2"),
				resource.TestCheckResourceAttr(address, "ram_size", "4096"),
				resource.TestCheckResourceAttr(address, "size", "hobby-2c-4g"),
				f.resized("hobby-2c-4g"),
			),
		})
	}
	return steps
}

func TestUnitApp_withoutResource(t *testing.T) {
	f := newPlacementFake("/api/v1/apps", "a1", func(f *placementFake) map[string]any {
		cpu, ram := f.cpuRAM()
		return map[string]any{
			"uuid": "a1", "name": "web-ab12c", "service_name": "web", "label": "Web", "state": "assigned",
			"project_id": "p1", "builder": "auto", "ram_size": ram, "cpu_size": cpu, "region": map[string]any{"code": "eu-east-1"},
		}
	})
	defer f.server.Close()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProviderFactories,
		CheckDestroy:             f.checkDeleted,
		Steps: placementSteps(f, "lyngbak_app.t", `
resource "lyngbak_app" "t" {
  service_name = "web"
  label        = "Web"
  project_id   = "p1"
  billing      = "pay_per_use"
  region_code  = "eu"
  size         = "hobby-1c-2g"
}
`, true),
	})
}

func TestUnitService_withoutResource(t *testing.T) {
	f := newPlacementFake("/api/v1/services", "s1", func(f *placementFake) map[string]any {
		cpu, ram := f.cpuRAM()
		return map[string]any{
			"uuid": "s1", "name": "db-ab12c", "label": "DB", "service_type": "postgres", "state": "running", "project_id": "p1",
			"ram_size": ram, "cpu_size": cpu, "disk_size": 1, "postgres_version": "16", "instances": 1, "public_access": false,
			"backup_enabled": true, "scheduled_backup": "0 0 3 * * *", "connection_details": map[string]any{},
		}
	})
	defer f.server.Close()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProviderFactories,
		CheckDestroy:             f.checkDeleted,
		Steps: placementSteps(f, "lyngbak_service.t", `
resource "lyngbak_service" "t" {
  service_type     = "postgres"
  label            = "DB"
  project_id       = "p1"
  postgres_version = "16"
  billing          = "pay_per_use"
  region_code      = "eu"
  size             = "hobby-1c-2g"
}
`, true),
	})
}

func TestUnitBucket_withoutResource(t *testing.T) {
	f := newPlacementFake("/api/v1/buckets", "b1", func(*placementFake) map[string]any {
		return map[string]any{
			"uuid": "b1", "name": "assets-ab12c", "label": "assets", "state": "active", "visibility": "private_access",
			"s3_endpoint": "https://s3.example", "region_code": "eu", "quota_bytes": 107374182,
		}
	})
	defer f.server.Close()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProviderFactories,
		CheckDestroy:             f.checkDeleted,
		Steps: placementSteps(f, "lyngbak_bucket.t", `
resource "lyngbak_bucket" "t" {
  label       = "assets"
  billing     = "pay_per_use"
  region_code = "eu"
}
`, false),
	})
}
