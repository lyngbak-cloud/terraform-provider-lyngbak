resource "lyngbak_project" "main" {
  name = "shop"
}

resource "lyngbak_project_env_var" "log_level" {
  project_id = lyngbak_project.main.id
  key        = "LOG_LEVEL"
  value      = "info"
}
