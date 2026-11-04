resource "lyngbak_vpc" "main" {
  name        = "main"
  region_code = "eu-east-1"
  cidr_v4     = "10.224.0.0/16"
}

resource "lyngbak_vpc_subnet" "private" {
  vpc_id  = lyngbak_vpc.main.id
  name    = "private"
  cidr_v4 = "10.224.16.0/24"
  public  = false
}
