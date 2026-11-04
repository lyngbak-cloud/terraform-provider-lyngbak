terraform {
  required_providers {
    lyngbak = {
      source = "lyngbak-cloud/lyngbak"
    }
  }
}

provider "lyngbak" {
  api_token    = var.miget_api_token
  workspace_id = var.miget_workspace_id
}

variable "miget_api_token" {
  type      = string
  sensitive = true
}

variable "miget_workspace_id" {
  type = string
}
