package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

// updateVMCloudInit writes cloud-init settings to a shut-off VM. Values that are
// null or unknown keep the VM's current setting, because Sylve replaces all three
// fields at once.
func updateVMCloudInit(c *client.Client, rid uint, userData, metaData, networkConfig types.String) error {
	vm, err := c.GetVM(rid)
	if err != nil {
		return err
	}

	data := vm.CloudInitData
	if isKnownString(userData) {
		data = userData.ValueString()
	}
	metadata := vm.CloudInitMetaData
	if isKnownString(metaData) {
		metadata = metaData.ValueString()
	}
	network := vm.CloudInitNetworkConfig
	if isKnownString(networkConfig) {
		network = networkConfig.ValueString()
	}

	return c.UpdateVMCloudInit(rid, data, metadata, network)
}

func isKnownString(value types.String) bool {
	return !value.IsNull() && !value.IsUnknown()
}
