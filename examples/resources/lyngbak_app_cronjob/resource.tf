resource "lyngbak_project" "main" {
  name = "shop"
}

resource "lyngbak_resource" "main" {
  plan_code_name = "hobby-1c-1g"
  region_code    = "eu-east-1"
}

resource "lyngbak_app" "web" {
  label        = "web"
  service_name = "web"
  project_id   = lyngbak_project.main.id
  resource_id  = lyngbak_resource.main.id
}


resource "lyngbak_app_cronjob" "cleanup" {
  app_id   = lyngbak_app.web.id
  label    = "cleanup"
  schedule = "0 3 * * *"
  command  = "bin/cleanup"
}
