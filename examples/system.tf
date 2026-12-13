# VMs and jails can only be created on pools listed here.
resource "sylve_system_settings" "this" {
  pools    = ["zroot"]
  services = ["jails", "virtualization"]
}
