# Terraform Provider for Sylve

Manage a [Sylve](https://sylve.io) node (Bhyve VMs, jails, ZFS and networking on FreeBSD) with Terraform.

| Resource | Manages |
|----------|---------|
| `sylve_vm` | Virtual machines |
| `sylve_vm_snapshot` | VM snapshots |
| `sylve_vm_snapshot_restore` | Restoring VM snapshots |
| `sylve_jail` | Jails |
| `sylve_network_switch` | Standard switches |
| `sylve_network_object` | Network objects (MAC, host, network, port, ...) |
| `sylve_firewall_nat` | Firewall NAT rules |
| `sylve_system_settings` | Usable ZFS pools and enabled services |
| `sylve_zfs_dataset` | ZFS filesystems |

Data sources: `sylve_vms`, `sylve_jails`. Full argument lists are in each resource's schema; see [examples/](examples) for working configurations.

## Install

The provider is not published to a registry, so build it and point Terraform at it with a development override. You need Go and Terraform.

```bash
git clone <this repository> && cd terraform-provider-sylve
go build -o terraform-provider-sylve .
```

Add this to `~/.terraformrc`, using the absolute path of the directory that contains the binary:

```hcl
provider_installation {
  dev_overrides {
    "alchemilla.io/sylve/sylve" = "/path/to/terraform-provider-sylve"
  }
  direct {}
}
```

With a dev override, skip `terraform init` for the provider and run `terraform plan` / `apply` directly.

## Use

```hcl
terraform {
  required_providers {
    sylve = { source = "alchemilla.io/sylve/sylve" }
  }
}

provider "sylve" {
  host     = "https://sylve.example.com:8181"
  username = "admin"
  password = var.sylve_password
}

resource "sylve_vm" "web" {
  rid         = 101
  name        = "web"
  cpu_sockets = 1
  cpu_cores   = 2
  cpu_threads = 1
  ram         = 2147483648 # bytes

  storage_pool = "zroot"
  storage_type = "zvol"
  storage_size = 10737418240 # bytes
}
```

Create and remove a VM snapshot with Terraform:

```hcl
resource "sylve_vm_snapshot" "before_upgrade" {
  vm_rid     = sylve_vm.web.rid
  name       = "before-upgrade"
  description = "Snapshot before the application upgrade"
}
```

Restore a snapshot by creating an action resource. Change `restore_trigger` to run
the restore again. Sylve stops the VM if needed and restores its previous running
state after the rollback.

```hcl
resource "sylve_vm_snapshot_restore" "before_upgrade" {
  vm_rid         = sylve_vm.web.rid
  snapshot_id    = sylve_vm_snapshot.before_upgrade.id
  restore_trigger = "application-upgrade-2026-12-12"
}
```

```bash
export TF_VAR_sylve_password=...
terraform apply
```

Authentication: use `username` and `password` (the provider logs in itself), or pass an existing `token`. Each can also come from `SYLVE_HOST`, `SYLVE_USERNAME`, `SYLVE_PASSWORD` or `SYLVE_TOKEN`.

## Good to know

- **Pools:** VMs and jails can only use ZFS pools that Sylve is allowed to use. Register your pool with `sylve_system_settings` (`pools = ["zroot"]`). The resource never resets pools or services on destroy.
- **Jails** need an existing bootstrap (download one in Sylve first) and a standard switch.
- **Switches:** bridging physical `ports` can cut connectivity to the host. Use `private = true` for isolated guest networks.
- **Destroy** deletes the guest's disks, so `terraform destroy` on a VM or jail removes its data.
- **TLS certificates are not verified**, so self-signed certificates work.
- **Lifecycle:** set `start_on_create = true` on `sylve_vm` or `sylve_jail` to start the guest after creation. Stopping guests and other lifecycle actions are not currently managed.
- **Snapshots:** restoring a snapshot destroys newer snapshots according to Sylve's rollback semantics. The restore action is therefore exposed separately from `sylve_vm_snapshot`.

## Development

```bash
make build   # compile
```

The API reference is at <https://sylve.io/api-reference/>. All requests go to `<host>/api`.
