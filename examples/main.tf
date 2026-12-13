terraform {
  required_providers {
    sylve = {
      source = "alchemilla.io/sylve/sylve"
    }
  }
}

provider "sylve" {
  host  = "https://sylve.example.com"
  token = var.sylve_api_token
}

variable "sylve_api_token" {
  type        = string
  sensitive   = true
  description = "API token for Sylve authentication"
}

# Virtual Machine Example
resource "sylve_vm" "web_server" {
  name        = "web-server-01"
  description = "Production web server"
  cpus        = 4
  ram         = 8589934592  # 8 GB
}

# Jail Example
resource "sylve_jail" "database" {
  name        = "db-jail"
  description = "Database container"
  hostname    = "db.internal"
  cpus        = 2
  ram         = 4294967296  # 4 GB
}

# Network Configuration
resource "sylve_network_interface" "eth0" {
  name       = "em0"
  ip_address = "192.168.1.10"
  netmask    = "255.255.255.0"
  gateway    = "192.168.1.1"
  mtu        = 1500
}

# System Settings
resource "sylve_system_settings" "main" {
  hostname    = "freebsd-host"
  timezone    = "UTC"
  dns_servers = ["8.8.8.8", "8.8.4.4"]
}
