variable "cloudflare_client_secret" {
  type      = string
  sensitive = true
}

resource "lyngbak_vpc" "main" {
  name        = "main"
  region_code = "eu-east-1"
  cidr_v4     = "10.224.0.0/16"
}

resource "lyngbak_vpc_vpn_gateway" "wireguard" {
  vpc_id = lyngbak_vpc.main.id
  kind   = "wireguard"
}

resource "lyngbak_vpc_vpn_gateway" "warp" {
  vpc_id        = lyngbak_vpc.main.id
  kind          = "cloudflare"
  organization  = "example-team"
  client_id     = "0123456789abcdef.access"
  client_secret = var.cloudflare_client_secret
}
