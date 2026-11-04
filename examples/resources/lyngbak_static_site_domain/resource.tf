resource "lyngbak_project" "main" {
  name = "docs"
}

resource "lyngbak_static_site" "docs" {
  name       = "acme-docs"
  label      = "Docs"
  project_id = lyngbak_project.main.id

  deployment = {
    source_type = "zip"
  }
}

resource "lyngbak_static_site_domain" "apex" {
  static_site_id = lyngbak_static_site.docs.id
  name           = "example.com"
}

resource "lyngbak_static_site_domain" "www" {
  static_site_id = lyngbak_static_site.docs.id
  name           = "www.example.com"
}
