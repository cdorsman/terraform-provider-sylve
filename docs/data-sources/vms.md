# sylve_vms Data Source

Retrieves a list of all virtual machines in Sylve.

## Example Usage

```hcl
data "sylve_vms" "all" {}

output "vm_names" {
  value = [for vm in data.sylve_vms.all.vms : vm.name]
}
```

## Example: Filter VMs by Status

```hcl
data "sylve_vms" "all" {}

locals {
  running_vms = [for vm in data.sylve_vms.all.vms : vm if vm.status == "running"]
}

resource "sylve_network_interface" "configure_vms" {
  for_each = { for vm in local.running_vms : vm.rid => vm }

  name = "em${each.value.cpus}"
  # ... configure interface
}
```

## Argument Reference

This data source does not accept any arguments.

## Attribute Reference

The following attributes are exported:

* `id` - Placeholder identifier.
* `vms` - List of virtual machines with the following attributes:
  * `rid` - Resource ID of the VM
  * `name` - Name of the VM
  * `description` - Description of the VM
  * `cpus` - Number of CPUs
  * `ram` - RAM in bytes
  * `status` - Current status (e.g., running, stopped)

## Example: Create Resources from Data Source

```hcl
data "sylve_vms" "existing" {}

locals {
  vm_map = { for vm in data.sylve_vms.existing.vms : vm.name => vm }
}

# Reference existing VM
output "web_server_rid" {
  value = local.vm_map["web-server"].rid
}
```

## Notes

- This data source returns all VMs in the Sylve instance.
- Filtering should be done using local values and Terraform functions.
- Status values depend on the Sylve API (typically: running, stopped, error).
