resource "lyngbak_project_restriction" "developers" {
  project_id = lyngbak_project.main.id
  role_name  = "developers"
}

resource "lyngbak_project_restriction" "alice" {
  project_id = lyngbak_project.main.id
  user_email = "alice@example.com"
}
