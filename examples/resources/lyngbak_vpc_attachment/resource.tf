resource "lyngbak_vpc" "main" {
  name        = "main"
  region_code = "eu-east-1"
  cidr_v4     = "10.224.0.0/16"
}

resource "lyngbak_vpc_attachment" "api" {
  vpc_id          = lyngbak_vpc.main.id
  subnet_id       = lyngbak_vpc.main.default_subnet_id
  attachable_type = "App"
  attachable_id   = lyngbak_app.api.id
}

resource "lyngbak_vpc_attachment" "db" {
  vpc_id          = lyngbak_vpc.main.id
  subnet_id       = lyngbak_vpc.main.default_subnet_id
  attachable_type = "Addon"
  attachable_id   = lyngbak_app_addon.db.uuid
}

resource "lyngbak_vpc_attachment" "gateway" {
  vpc_id          = lyngbak_vpc.main.id
  subnet_id       = lyngbak_vpc.main.default_subnet_id
  attachable_type = "App"
  attachable_id   = lyngbak_app.gateway.id
  static_ip       = true
}
