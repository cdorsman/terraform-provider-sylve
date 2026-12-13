# sylve_system_settings Resource

Manages basic system settings on Sylve.

## Example Usage

```hcl
resource "sylve_system_settings" "main" {
  hostname    = "freebsd-host"
  timezone    = "UTC"
  dns_servers = ["8.8.8.8", "8.8.4.4"]
}
```

## Argument Reference

* `hostname` - (Optional) The hostname of the system.
* `timezone` - (Optional) The timezone for the system (e.g., UTC, America/New_York, Europe/London).
* `dns_servers` - (Optional) List of DNS server IP addresses.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* All configured settings

## Examples

### UTC Timezone

```hcl
resource "sylve_system_settings" "main" {
  hostname    = "my-server"
  timezone    = "UTC"
  dns_servers = ["1.1.1.1", "1.0.0.1"]
}
```

### US Eastern Timezone

```hcl
resource "sylve_system_settings" "us_east" {
  hostname    = "my-server"
  timezone    = "America/New_York"
  dns_servers = ["208.67.222.222", "208.67.220.220"]  # OpenDNS
}
```

### Europe/London Timezone

```hcl
resource "sylve_system_settings" "europe" {
  hostname    = "my-server"
  timezone    = "Europe/London"
  dns_servers = ["8.8.8.8", "8.8.4.4"]  # Google DNS
}
```

## Common Timezones

* UTC
* America/New_York
* America/Chicago
* America/Denver
* America/Los_Angeles
* Europe/London
* Europe/Paris
* Europe/Berlin
* Asia/Tokyo
* Australia/Sydney

## DNS Server Examples

* Google: 8.8.8.8, 8.8.4.4
* Cloudflare: 1.1.1.1, 1.0.0.1
* OpenDNS: 208.67.222.222, 208.67.220.220
* Quad9: 9.9.9.9, 149.112.112.112

## Notes

- System settings resource can't be destroyed but will be removed from Terraform state.
- Hostname and timezone changes may require a system reboot to fully take effect.
- Multiple DNS servers can be specified for redundancy.
