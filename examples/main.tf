terraform {
  required_providers {
    sylve = {
      source = "alchemilla.io/sylve/sylve"
    }
  }
}

provider "sylve" {
  host     = "https://192.168.30.40:8181"
  username = var.sylve_username
  password = var.sylve_password
}

variable "sylve_username" {
  type    = string
  default = "admin"
}

variable "sylve_password" {
  type      = string
  sensitive = true
}
