resource "lyngbak_resource" "main" {
  plan_code_name = "hobby-1c-1g"
  region_code    = "eu-east-1"
}

resource "lyngbak_bucket" "assets" {
  label       = "assets"
  resource_id = lyngbak_resource.main.id
  visibility  = "private_access"
}
