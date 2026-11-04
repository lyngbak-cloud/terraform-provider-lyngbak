variable "tunnel_psk" {
  type      = string
  sensitive = true
}

resource "lyngbak_vpc" "main" {
  name        = "main"
  region_code = "eu-east-1"
  cidr_v4     = "10.224.0.0/16"
}

resource "lyngbak_vpc_site_connection" "aws" {
  vpc_id       = lyngbak_vpc.main.id
  name         = "aws-main"
  remote_cidrs = ["10.0.0.0/16"]
  peer_asn     = 65000

  tunnels = [{
    remote_gateway = "203.0.113.10"
    psk            = var.tunnel_psk
  }]
}

output "customer_gateway_ip" {
  value = lyngbak_vpc_site_connection.aws.public_ip
}
