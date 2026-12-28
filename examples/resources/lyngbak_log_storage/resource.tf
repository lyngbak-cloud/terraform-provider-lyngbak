resource "lyngbak_log_storage" "workspace" {
  scope = "workspace"
  value = "off"

  depends_on = [
    lyngbak_log_receiver.search,
    lyngbak_log_storage.web,
  ]
}

resource "lyngbak_log_storage" "web" {
  scope    = "app"
  scope_id = lyngbak_app.web.id
  value    = "on"
}
