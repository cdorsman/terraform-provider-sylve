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

output "vm_rid" {
  value = sylve_vm.demo_vm.rid
}
