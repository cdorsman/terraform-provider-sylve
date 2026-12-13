# sylve_vm Resource

Manages a Sylve virtual machine powered by Bhyve.

## Example Usage

```hcl
resource "sylve_vm" "example" {
  name        = "my-vm"
  description = "Example virtual machine"
  cpus        = 4
  ram         = 4294967296  # 4GB in bytes
}
```

## Argument Reference

* `name` - (Required) The name of the virtual machine.
* `description` - (Optional) A description of the virtual machine.
* `cpus` - (Optional) Number of virtual CPUs to allocate.
* `ram` - (Optional) Amount of RAM in bytes to allocate.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `rid` - The unique resource identifier for the VM.
* `status` - The current status of the VM (e.g., running, stopped).

## Import

Virtual machines can be imported using the resource ID:

```bash
terraform import sylve_vm.example <vm-rid>
```

## Notes

- RAM should be specified in bytes. For example, 4GB = 4294967296 bytes.
- Changes to CPU and RAM may require the VM to be stopped/restarted.
