# Needs a downloaded bootstrap, e.g. POST /api/jail/bootstraps {"major":15,"minor":0,"pool":"zroot","type":"minimal"}
resource "sylve_jail" "demo_jail" {
  ctid           = 201
  name           = "terraform-jail-demo"
  hostname       = "tfjail"
  pool           = "zroot"
  type           = "freebsd"
  bootstrap_name = "15-0-Minimal"
  switch_name    = sylve_network_switch.private.name

  cores  = 1
  memory = 536870912 # 512 MiB, in bytes
}
