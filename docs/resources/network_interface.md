# sylve_network_interface Resource

Manages network interface configuration on Sylve.

## Example Usage

```hcl
resource "sylve_network_interface" "eth0" {
  name       = "em0"
  ip_address = "192.168.1.10"
  netmask    = "255.255.255.0"
  gateway    = "192.168.1.1"
  mtu        = 1500
}
```

## Argument Reference

* `name` - (Required) The name of the network interface (e.g., em0, re0, igb0).
* `ip_address` - (Optional) The IPv4 address for the interface.
* `netmask` - (Optional) The netmask for the interface.
* `gateway` - (Optional) The default gateway for the interface.
* `mtu` - (Optional) The Maximum Transmission Unit size for the interface.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `status` - The current status of the interface (e.g., up, down).
* `type` - The type of interface (e.g., ethernet, loopback).

## Example with DHCP

```hcl
# Using DHCP (omit IP configuration)
resource "sylve_network_interface" "dynamic" {
  name = "em1"
  mtu  = 1500
}
```

## Example with Static IP

```hcl
resource "sylve_network_interface" "static" {
  name       = "em0"
  ip_address = "10.0.0.5"
  netmask    = "255.255.255.0"
  gateway    = "10.0.0.1"
  mtu        = 1500
}
```

## Notes

- Multiple interfaces can be configured independently.
- Destroying this resource will reset the interface configuration.
- Changes to network interfaces may require a system reboot to take effect.
