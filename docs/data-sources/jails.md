# sylve_jails Data Source

Retrieves a list of all jails in Sylve.

## Example Usage

```hcl
data "sylve_jails" "all" {}

output "jail_names" {
  value = [for jail in data.sylve_jails.all.jails : jail.name]
}
```

## Example: Find Specific Jail

```hcl
data "sylve_jails" "all" {}

locals {
  api_jail = [for jail in data.sylve_jails.all.jails : jail if jail.name == "api-server"][0]
}

output "api_jail_id" {
  value = local.api_jail.ctid
}
```

## Example: Group Jails by Status

```hcl
data "sylve_jails" "all" {}

locals {
  running_jails = [for jail in data.sylve_jails.all.jails : jail if jail.status == "running"]
  stopped_jails = [for jail in data.sylve_jails.all.jails : jail if jail.status == "stopped"]
}

output "running_count" {
  value = length(local.running_jails)
}
```

## Argument Reference

This data source does not accept any arguments.

## Attribute Reference

The following attributes are exported:

* `id` - Placeholder identifier.
* `jails` - List of jails with the following attributes:
  * `ctid` - Container ID of the jail
  * `name` - Name of the jail
  * `description` - Description of the jail
  * `hostname` - Hostname of the jail
  * `cpus` - Number of CPUs
  * `ram` - RAM in bytes
  * `status` - Current status (e.g., running, stopped)

## Example: Create Resources Based on Jails

```hcl
data "sylve_jails" "all" {}

locals {
  jail_map = { for jail in data.sylve_jails.all.jails : jail.name => jail }
}

# Use in another resource
output "db_jail_hostname" {
  value = try(local.jail_map["db-jail"].hostname, "not found")
}
```

## Example: Total Resource Usage

```hcl
data "sylve_jails" "all" {}

locals {
  total_cpus = sum([for jail in data.sylve_jails.all.jails : jail.cpus])
  total_ram_gb = sum([for jail in data.sylve_jails.all.jails : jail.ram]) / 1024 / 1024 / 1024
}

output "resources" {
  value = {
    total_cpus = local.total_cpus
    total_ram_gb = local.total_ram_gb
  }
}
```

## Notes

- This data source returns all jails in the Sylve instance.
- Status values depend on the Sylve API (typically: running, stopped, error).
- Use for discovering existing infrastructure or cross-referencing resources.
