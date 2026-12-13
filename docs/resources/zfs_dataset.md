# sylve_zfs_dataset Resource

Manages ZFS datasets on Sylve.

## Example Usage

```hcl
resource "sylve_zfs_dataset" "storage" {
  name       = "tank/storage"
  pool       = "tank"
  type       = "filesystem"
  mountpoint = "/mnt/storage"
  compress   = "lz4"
  quota_gb   = 100
}
```

## Example: Encrypted Dataset

```hcl
resource "sylve_zfs_dataset" "secure" {
  name       = "tank/secure"
  pool       = "tank"
  mountpoint = "/mnt/secure"
  encrypt   = "on"
  compress   = "zstd"
}
```

## Example: Deduplication Enabled

```hcl
resource "sylve_zfs_dataset" "dedup" {
  name    = "tank/dedup-storage"
  pool    = "tank"
  dedup   = true
  compress = "lz4"
}
```

## Argument Reference

* `name` - (Required) Name of the ZFS dataset (e.g., pool/dataset).
* `pool` - (Required) Name of the ZFS pool containing the dataset.
* `type` - (Optional) Type of dataset: `filesystem`, `volume`, or `snapshot`.
* `mountpoint` - (Optional) Mount point for the dataset.
* `quota_gb` - (Optional) Quota in gigabytes for the dataset.
* `compress` - (Optional) Compression algorithm:
  - `off` - No compression
  - `lz4` - Fast compression (recommended)
  - `gzip` - Higher compression ratio
  - `zstd` - Modern compression
* `dedup` - (Optional) Enable deduplication (true/false).
* `encryption` - (Optional) Encryption:
  - `off` - No encryption
  - `on` - Enable encryption

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* All configured settings

## Examples

### High-Performance Dataset

```hcl
resource "sylve_zfs_dataset" "highperf" {
  name       = "tank/highperf"
  pool       = "tank"
  type       = "filesystem"
  mountpoint = "/mnt/fast"
  compress   = "off"  # No compression for speed
  dedup      = false  # Dedup has overhead
}
```

### Backup Dataset

```hcl
resource "sylve_zfs_dataset" "backup" {
  name       = "tank/backup"
  pool       = "tank"
  type       = "filesystem"
  mountpoint = "/mnt/backup"
  compress   = "gzip"
  dedup      = true
  quota_gb   = 500
}
```

### Media Storage

```hcl
resource "sylve_zfs_dataset" "media" {
  name       = "tank/media"
  pool       = "tank"
  type       = "filesystem"
  mountpoint = "/mnt/media"
  compress   = "lz4"
  quota_gb   = 1000
  encryption = "off"  # Compression efficiency is key
}
```

## Compression Algorithm Comparison

| Algorithm | Speed | Ratio | Use Case |
|-----------|-------|-------|----------|
| off | Fastest | None | High-performance workloads |
| lz4 | Very Fast | 1.5-3x | General purpose (recommended) |
| gzip | Slow | 2-5x | Archive/backup |
| zstd | Fast | 2-4x | Modern systems |

## Notes

- Dataset names must follow ZFS naming conventions.
- Mountpoints must not exist before creation.
- Quotas cannot be less than the current used space.
- Deduplication significantly increases memory usage.
- Encryption requires a passphrase (not shown in state).
