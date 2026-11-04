resource "lyngbak_vpc" "main" {
  name        = "main"
  region_code = "eu-east-1"
  cidr_v4     = "10.224.0.0/16"
}

resource "lyngbak_vpc_vpn_gateway" "wireguard" {
  vpc_id = lyngbak_vpc.main.id
  kind   = "wireguard"
}

resource "lyngbak_vpc_vpn_user" "laptop" {
  vpc_id = lyngbak_vpc_vpn_gateway.wireguard.vpc_id
  name   = "laptop"

  lifecycle {
    replace_triggered_by = [lyngbak_vpc_vpn_gateway.wireguard.id]
  }
}

output "laptop_wireguard_config" {
  value     = lyngbak_vpc_vpn_user.laptop.config
  sensitive = true
}
