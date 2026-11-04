resource "lyngbak_project" "main" {
  name = "shop"
}

resource "lyngbak_project_secret_file" "config" {
  project_id = lyngbak_project.main.id
  filename   = "config.json"
  text       = jsonencode({ feature = true })
}
