resource "lyngbak_resource" "main" {
  plan_code_name = "hobby-1c-1g"
  region_code    = "eu"
}

resource "lyngbak_bucket" "assets" {
  label       = "assets"
  resource_id = lyngbak_resource.main.id
  visibility  = "private_access"
}

# Without a resource, on Usage Billing: charged for the data it holds.
resource "lyngbak_bucket" "uploads" {
  label       = "uploads"
  billing     = "pay_per_use"
  region_code = "eu"
}
