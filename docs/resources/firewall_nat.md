# sylve_firewall_nat Resource

Manages network address translation (NAT) rules in Sylve firewall.

## Example Usage

```hcl
resource "sylve_firewall_nat" "web_redirect" {
  name           = "web-redirect"
  description    = "Redirect external web traffic to internal server"
  protocol       = "tcp"
  dest_port      = "80"
  redirect_ip    = "192.168.1.50"
  redirect_port  = "8080"
  enabled        = true
}
```

## Example: Port Forwarding

```hcl
resource "sylve_firewall_nat" "ssh_access" {
  name           = "ssh-access"
  description    = "SSH access from external network"
  protocol       = "tcp"
  dest_port      = "2222"
  redirect_ip    = "192.168.1.100"
  redirect_port  = "22"
}
```

## Argument Reference

* `name` - (Required) Name of the NAT rule.
* `description` - (Optional) Description of the NAT rule.
* `enabled` - (Optional) Whether the rule is enabled (default: true).
* `protocol` - (Required) Protocol: `tcp`, `udp`, or `any`.
* `source_ip` - (Optional) Source IP address or network (default: any).
* `dest_ip` - (Optional) Destination IP address or network.
* `source_port` - (Optional) Source port or port range.
* `dest_port` - (Optional) Destination port or port range.
* `redirect_ip` - (Required) IP address to redirect traffic to.
* `redirect_port` - (Optional) Port to redirect traffic to.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - The unique identifier for the NAT rule.

## Example: Multiple Ports

```hcl
resource "sylve_firewall_nat" "http" {
  name          = "http-redirect"
  protocol      = "tcp"
  dest_port     = "80"
  redirect_ip   = "192.168.1.80"
  redirect_port = "80"
}

resource "sylve_firewall_nat" "https" {
  name          = "https-redirect"
  protocol      = "tcp"
  dest_port     = "443"
  redirect_ip   = "192.168.1.80"
  redirect_port = "443"
}
```

## Notes

- Multiple NAT rules can be defined for different ports or protocols.
- Rules are evaluated in order, so placement may matter.
- Changes to NAT rules are typically applied immediately.
