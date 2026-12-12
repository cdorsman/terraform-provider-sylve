resource "sylve_zfs_dataset" "data" {
  parent = "zroot/sylve"
  name   = "tf-data"

  properties = {
    compression = "lz4"
  }
}
