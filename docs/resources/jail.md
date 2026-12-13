# sylve_jail Resource

Manages a Sylve Jail (FreeBSD container).

## Example Usage

```hcl
resource "sylve_jail" "example" {
  name        = "my-jail"
  description = "Example jail"
  hostname    = "my-jail.local"
  cpus        = 2
  ram         = 2147483648  # 2GB in bytes
}
```

## Argument Reference

* `name` - (Required) The name of the jail.
* `description` - (Optional) A description of the jail.
* `hostname` - (Optional) The hostname for the jail.
* `cpus` - (Optional) Number of virtual CPUs to allocate.
* `ram` - (Optional) Amount of RAM in bytes to allocate.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `ctid` - The unique container ID for the jail.
* `status` - The current status of the jail (e.g., running, stopped).

## Import

Jails can be imported using the container ID:

```bash
terraform import sylve_jail.example <jail-ctid>
```

## Notes

- RAM should be specified in bytes. For example, 2GB = 2147483648 bytes.
- Jails are lighter weight than VMs and share the FreeBSD kernel.
