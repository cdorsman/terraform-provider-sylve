terraform {
  required_providers {
    sylve = {
      source = "alchemilla.io/sylve/sylve"
    }
  }
}

provider "sylve" {
  host  = "https://192.168.30.40:8181"
  token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3OTcyMDEyMzEsImp0aSI6IjU2NTQ4OWMxLTEyYTAtNDBmZC1hZjI5LTExZWM1MDA4MTA1MyIsImN1c3RvbV9jbGFpbXMiOnsidXNlcklkIjoyLCJ1c2VybmFtZSI6ImFkbWluIiwiYXV0aFR5cGUiOiJzeWx2ZSJ9fQ.npnFjVBeMLAWlDWeJAK_msguOg52e3GmW1x5JEvIbto"
}

resource "sylve_vm" "test" {
  name         = "terraform-test-vm"
  description  = "VM created via Terraform"
  disk_id      = 1
  cpu_sockets  = 1
  cpu_cores    = 1
  cpu_threads  = 1
  ram          = 536870912
  time_offset  = "0"
}
