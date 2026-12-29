resource "lyngbak_project" "main" {
  name = "shop"
}

resource "lyngbak_resource" "main" {
  plan_code_name = "hobby-1c-1g"
  region_code    = "eu"
}

resource "lyngbak_service" "db" {
  label        = "db"
  service_type = "postgres"
  project_id   = lyngbak_project.main.id
  resource_id  = lyngbak_resource.main.id
}

# Without a resource, on Usage Billing. On an enterprise contract, use
# billing = "workspace_pool" to draw from the contract's pool instead.
resource "lyngbak_service" "cache_db" {
  label            = "cache-db"
  service_type     = "postgres"
  postgres_version = "16"
  project_id       = lyngbak_project.main.id
  billing          = "pay_per_use"
  region_code      = "eu"
  size             = "hobby-1c-2g"
}
