resource "sylve_firewall_nat" "web_forward" {
  name     = "tf-web-forward"
  enabled  = false
  nat_type = "dnat"
  family   = "inet"
  protocol = "tcp"

  ingress_interfaces = ["re0.30"]
  destination        = "192.168.30.40"
  destination_ports  = "8080"
  dnat_target        = "10.99.0.5"
  redirect_ports     = "80"
}
