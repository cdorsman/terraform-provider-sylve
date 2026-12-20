resource "sylve_vm" "demo_vm" {
  rid         = 101
  name        = "terraform-vm-demo"
  description = "Created by Terraform"
  cpu_sockets = 1
  cpu_cores   = 2
  cpu_threads = 1
  ram         = 2147483648 # 2 GiB, in bytes
  time_offset = "utc"

  storage_pool           = "zroot"
  storage_type           = "zvol"
  storage_size           = 10737418240 # 10 GiB, in bytes
  storage_emulation_type = "virtio-blk"
}

resource "sylve_vm_network_interface" "demo_nic" {
  vm_rid      = sylve_vm.demo_vm.rid
  switch_name = sylve_network_switch.private.name
  emulation   = "virtio"
}

resource "sylve_vm_disk" "demo_data" {
  vm_rid                    = sylve_vm.demo_vm.rid
  name                      = "terraform-vm-demo-data"
  pool                      = "zroot"
  storage_type              = "zvol"
  size                      = 1073741824 # 1 GiB, in bytes
  emulation                 = "virtio-blk"
  delete_backing_on_destroy = true

  depends_on = [sylve_vm_network_interface.demo_nic]
}

output "vm_rid" {
  value = sylve_vm.demo_vm.rid
}
