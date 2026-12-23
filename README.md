# Terraform Provider for Sylve

Manage a [Sylve](https://sylve.io) node (Bhyve VMs, jails, ZFS and networking on FreeBSD) with Terraform.

| Resource | Manages |
|----------|---------|
| `sylve_vm` | Virtual machines |
| `sylve_vm_disk` | Additional raw-file or ZVOL disks attached to VMs |
| `sylve_vm_template` | Capturing a VM as a reusable template |
| `sylve_utility_download` | Downloads managed by Sylve's Utilities API |
| `sylve_vm_snapshot` | VM snapshots |
| `sylve_vm_snapshot_restore` | Restoring VM snapshots |
| `sylve_jail` | Jails |
| `sylve_network_switch` | Standard switches |
| `sylve_network_object` | Network objects (MAC, host, network, port, ...) |
| `sylve_dhcp_config` | DHCP service: which switches are served by DHCP (singleton) |
| `sylve_dhcp_range` | DHCP address ranges per switch |
| `sylve_dhcp_static_lease` | Static DHCP leases (fixed IP per MAC or DUID) |
| `sylve_firewall_nat` | Firewall NAT rules |
| `sylve_system_settings` | Usable ZFS pools and enabled services |
| `sylve_zfs_dataset` | ZFS filesystems |

Data sources: `sylve_vms` (per VM: `hostname`, `ipv4`, `netmask`, `gateway`. For a running VM, `ipv4` and `netmask` come from the QEMU Guest Agent when it responds, so DHCP addresses work; otherwise they come from the static cloud-init settings. See [Guest agent](#guest-agent-for-vm-ip-addresses).) `sylve_jails`. Full argument lists are in each resource's schema; see [examples/](examples) for working configurations.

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
    "registry.terraform.io/cdorsman/sylve" = "/path/to/terraform-provider-sylve"
  }
  direct {}
}
```

With a dev override, skip `terraform init` for the provider and run `terraform plan` / `apply` directly.

## Use

```hcl
terraform {
  required_providers {
    sylve = { source = "cdorsman/sylve" }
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

resource "sylve_vm_network_interface" "web" {
  vm_rid      = sylve_vm.web.rid
  switch_name = "private-switch"
  emulation   = "virtio"
}

resource "sylve_vm_disk" "data" {
  vm_rid                  = sylve_vm.web.rid
  name                    = "web-data"
  pool                    = "zroot"
  storage_type            = "zvol"
  size                    = 10737418240 # 10 GiB
  emulation               = "virtio-blk"
  delete_backing_on_destroy = true

  depends_on = [sylve_vm_network_interface.web]
}
```

`sylve_vm_network_interface` manages VM interfaces independently. The VM must be shut off to attach, update, or detach an interface. Existing interfaces can be imported with `terraform import sylve_vm_network_interface.web <vm_rid>/<network_id>`.
`sylve_vm_disk` adds another raw-file or ZVOL disk. Set `source_download_uuid` to a raw utility download (for example a cloud image) to create the disk as a writable copy of that image. The VM must be shut off for disk topology changes; size increases are supported but shrinking is not. By default, destroying the resource detaches the disk and preserves its data. Set `delete_backing_on_destroy = true` to also delete the managed disk.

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

Capture a stopped VM as a reusable template. Terraform waits up to one hour for
Sylve's asynchronous capture task. If a template with the same name already
exists, it is reused only when it has the same source VM RID; a different source
is an error.

```hcl
resource "sylve_vm_template" "web_base" {
  source_vm_rid = sylve_vm.web.rid
  name          = "web-base"
}
```

Optional `cloud_init_user_data`, `cloud_init_meta_data` and
`cloud_init_network_config` are written to the source VM before capture, so the
template and its clones inherit them. Changing them replaces the template. The
guest needs cloud-init installed for these to take effect.

`sylve_vm_from_template` accepts `rewrite_cloud_init_identity` (sets a unique
`local-hostname` and `instance-id` per clone, using `cloud_init_prefix` or the VM
name). The first interface of every clone uses DHCP:

- `switch_name` on `sylve_vm` and `sylve_vm_from_template` selects the switch for
  the first interface. When omitted, the non-private switch with the lowest ID is
  used, so the VM is reachable on the LAN (for example from Ansible). Set a
  host-only (private) switch to isolate the VM. Clones get their first interface
  moved to this switch.
- The provider writes a netplan config with `dhcp4: true` for `interface_name`
  (default `enp0s3`) to each clone. `ipv4_address`, `ipv4_gateway` and
  `dns_servers` were removed, so a static address on the first interface is no
  longer possible.
- `cloud_init_network_config` takes a raw netplan YAML string instead. It must
  set `dhcp4: true` for `interface_name`. The network config is written to the
  clone after it is created, so the VM must be shut off for that step.

Sylve also supports downloading files from a URL onto the node through its
Utilities API. The resource tracks the queued download and its status; it does
not download VM-template datasets to the Terraform machine.

### SSH keys for clones

`sylve_vm_from_template` accepts `ssh_public_keys` (a list of public keys). They
are added to the clone's cloud-init `ssh_authorized_keys` for the guest's default
user, and the template's user data is kept. The provider rejects private keys. The
keys apply on the clone's first boot, so keep `rewrite_cloud_init_identity` on, or
give each clone a new instance-id. The provider writes the user data while the
clone is shut off.

### Serial console

`sylve_vm` and `sylve_vm_from_template` enable the VM's serial console when they
create the VM. This is always on and cannot be turned off through the provider.
Sylve only allows the change while the VM is shut off, so the provider does it
before the VM starts. Existing VMs are not changed. Open the console on the Sylve
node with `sylve vms access serial --rid <RID>`.

### Guest agent for VM IP addresses

The `sylve_vms` data source reads a running VM's live addresses through the
QEMU Guest Agent (`GET /api/vm/{rid}/guest-agent`). The agent is not installed
by Sylve, so add it to the guest through cloud-init in the template:

```yaml
#cloud-config
packages:
  - qemu-guest-agent
runcmd:
  - systemctl enable --now qemu-guest-agent
```

Also enable the agent on each VM while it is powered off, with
`doas sylve vms qga ...` (see Sylve's guest-agent guide) or
`PUT /api/vm/{rid}/options/qemu-guest-agent`. The provider does not change this
setting itself. If the agent does not answer, the data source falls back to the
static cloud-init address, and `ipv4` is null for DHCP VMs without a static
configuration.

```hcl
resource "sylve_utility_download" "vm_image" {
  url          = var.vm_image_url
  filename     = "vm-image.raw"
  download_type = "uncategorized"
  storage_pool = "zroot"
}
```

```bash
export TF_VAR_sylve_password=...
terraform apply
```

Authentication: use `username` and `password` (the provider logs in itself), or pass an existing `token`. Each can also come from `SYLVE_HOST`, `SYLVE_USERNAME`, `SYLVE_PASSWORD` or `SYLVE_TOKEN`.

To boot a VM from an ISO already managed by Sylve Utilities, set `iso` on
`sylve_vm` to the download's UUID, for example
`iso = sylve_utility_download.debian.uuid`. The VM must be started and the
installer completed through its console.

DHCP for a switch needs three steps, in this order: `sylve_dhcp_config` lists the switch in `standard_switch_ids` (or `manual_switch_ids`), `sylve_dhcp_range` defines the pool on that switch, and `sylve_dhcp_static_lease` pins an address. `sylve_dhcp_range` fails if its switch is not in the DHCP config yet, so use `depends_on` or the references between resources. `sylve_dhcp_static_lease` requires `dhcp_range_id`, plus either `ip` or `ip_object_id` (a `Host` `sylve_network_object`), and either `mac`, `mac_object_id` (a `Mac` `sylve_network_object`) or `duid`. Some Sylve builds reject raw addresses and MACs for IPv4 leases, so use the object IDs there. The `sylve_dhcp_config` resource does not remove the DHCP config on destroy; it only manages the lists while it exists.

## Good to know

- **Pools:** VMs and jails can only use ZFS pools that Sylve is allowed to use. Register your pool with `sylve_system_settings` (`pools = ["zroot"]`). The resource never resets pools or services on destroy.
- **Networking:** attach VMs and jails to a standard switch with `switch_name`. VMs and jails need an existing switch with that name.
- **VLANs:** standard switches support VLAN filtering, default guest access VLANs, and per-port access/trunk policies. Confirm that the physical uplink carries the VLAN; changing filtering mode requires guest interfaces to be detached. The legacy `vlan` option bridges a tagged physical subinterface and can remove its host IP configuration. Set `confirm_rc_conflicts` only after reviewing Sylve's reported conflicts; `host_vlan` changes host networking.
- **VNC:** Sylve requires `vnc_resolution` when VNC is enabled; it defaults to `640x480`.
- **VM disks:** additional `sylve_vm_disk` resources manage raw files or ZVOLs. Destroying a disk detaches it but preserves its backing data by default; set `delete_backing_on_destroy = true` to permanently delete that data.
- **Jails** need an existing bootstrap (download one in Sylve first).
- **Switches:** bridging physical `ports` can cut connectivity to the host. Use `private = true` for isolated guest networks.
- **Switch host address:** `network4_manual` is the host address with prefix, for example `10.10.10.1/24`, not a network address such as `10.10.10.0/24`. The API rejects the network address with `invalid_standard_switch_network4_manual`.
- **Host default route:** if Sylve owns the default route (`default_route = true`), remove `defaultrouter` from `/etc/rc.conf`. Otherwise Sylve fails with `default route already exists`.
- **Ports vs. bridge membership:** a physical interface listed in `ports` must not be added to the bridge by hand. Changing it outside Sylve makes Sylve's update fail (`Interface is not a bridge member`).
- **Guest internet via NAT:** a switch without `ports` has no physical uplink, so guests reach the outside only through the host. For internet access, the host needs `gateway_enable="YES"` and `pf_enable="YES"` in `/etc/rc.conf`, and this rule in `/etc/pf.conf`: `nat on <uplink> inet from <guest subnet> to any -> (<uplink>)`. Guests must use the switch's address as their gateway. Run `sysctl net.inet.ip.forwarding` to confirm forwarding is on.
- **Destroy** deletes the guest's disks, so `terraform destroy` on a VM or jail removes its data.
- **VM templates:** the source VM must be shut off and have cloneable storage; Sylve also needs enough free pool space. Destroying `sylve_vm_template` deletes its template and backing datasets.
- **Utility downloads:** an existing download for the same URL is reused only when its options match. Destroying the resource asks Sylve to delete the downloaded file; Sylve refuses when the file is in use or unsafe to remove.
- **TLS certificates are not verified**, so self-signed certificates work.
- **Lifecycle:** set `start_on_create = true` on `sylve_vm` or `sylve_jail` to start the guest after creation. Stopping guests and other lifecycle actions are not currently managed.
- **Snapshots:** restoring a snapshot destroys newer snapshots according to Sylve's rollback semantics. The restore action is therefore exposed separately from `sylve_vm_snapshot`.

## Development

```bash
make build   # compile
```

The API reference is at <https://sylve.io/api-reference/>. All requests go to `<host>/api`.
