resource "lyngbak_log_storage" "workspace" {
  scope = "workspace"
  value = "off"
}

resource "lyngbak_log_storage" "web" {
  scope    = "app"
  scope_id = lyngbak_app.web.id
  value    = "on"
}
