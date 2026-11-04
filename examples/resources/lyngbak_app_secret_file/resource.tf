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


resource "lyngbak_app_secret_file" "config" {
  app_id   = lyngbak_app.web.id
  filename = "config.json"
  text     = jsonencode({ feature = true })
}
