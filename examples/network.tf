resource "sylve_network_object" "bridge_mac" {
  name   = "tf-bridge-mac"
  type   = "Mac"
  values = ["02:7a:11:00:00:02"]
}

# A private switch has no uplink, so it cannot disturb host connectivity.
resource "sylve_network_switch" "private" {
  name                 = "tfswitch"
  private              = true
  bridge_mac_mode      = "object"
  bridge_mac_object_id = sylve_network_object.bridge_mac.id
}
