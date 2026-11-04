resource "lyngbak_project" "main" {
  name = "docs"
}

resource "lyngbak_static_site" "docs" {
  name       = "acme-docs"
  label      = "Docs"
  project_id = lyngbak_project.main.id

  deployment = {
    source_type = "github"
    repository  = "acme/docs"
    branch      = "main"
    generator   = "auto"
    spa_mode    = false
  }

  build_env = {
    SITE_URL = "https://docs.example.com"
  }
}

resource "lyngbak_static_site" "uploads" {
  name       = "acme-assets"
  label      = "Assets"
  project_id = lyngbak_project.main.id

  deployment = {
    source_type = "sftp"
  }
}
