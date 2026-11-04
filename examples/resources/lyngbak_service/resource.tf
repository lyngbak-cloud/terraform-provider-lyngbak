resource "lyngbak_project" "main" {
  name = "shop"
}

resource "lyngbak_resource" "main" {
  plan_code_name = "hobby-1c-1g"
  region_code    = "eu-east-1"
}

resource "lyngbak_service" "db" {
  label        = "db"
  service_type = "postgres"
  project_id   = lyngbak_project.main.id
  resource_id  = lyngbak_resource.main.id
}
