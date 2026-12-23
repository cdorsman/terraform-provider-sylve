package client

import (
	"encoding/json"
	"fmt"
)

type NetworkObject struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Entries []struct {
		Value string `json:"value"`
	} `json:"entries"`
}

func (o *NetworkObject) Values() []string {
	values := make([]string, 0, len(o.Entries))
	for _, e := range o.Entries {
		values = append(values, e.Value)
	}
	return values
}

type NetworkObjectRequest struct {
	Name   string   `json:"name"`
	Type   string   `json:"type"`
	Values []string `json:"values"`
}

func (c *Client) CreateNetworkObject(req *NetworkObjectRequest) (int64, error) {
	body, err := c.DoRequest("POST", "/network/object", req)
	if err != nil {
		return 0, err
	}

	id, err := decodeJSON[int64](body, "network object id")
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (c *Client) ListNetworkObjects() ([]NetworkObject, error) {
	body, err := c.DoRequest("GET", "/network/object", nil)
	if err != nil {
		return nil, err
	}

	objects, err := decodeJSON[[]NetworkObject](body, "network objects")
	if err != nil {
		return nil, err
	}

	return objects, nil
}

// GetNetworkObject returns nil when no object with the given id exists.
func (c *Client) GetNetworkObject(id int64) (*NetworkObject, error) {
	objects, err := c.ListNetworkObjects()
	if err != nil {
		return nil, err
	}

	for i := range objects {
		if objects[i].ID == id {
			return &objects[i], nil
		}
	}

	return nil, nil
}

func (c *Client) UpdateNetworkObject(id int64, req *NetworkObjectRequest) error {
	_, err := c.DoRequest("PUT", fmt.Sprintf("/network/object/%d", id), req)
	return err
}

func (c *Client) DeleteNetworkObject(id int64) error {
	_, err := c.DoRequest("DELETE", fmt.Sprintf("/network/object/%d", id), nil)
	return err
}

type StandardSwitch struct {
	ID                  int64  `json:"id"`
	Name                string `json:"name"`
	MTU                 int64  `json:"mtu"`
	Private             bool   `json:"private"`
	VLAN                int64  `json:"vlan"`
	VLANFiltering       bool   `json:"vlanFiltering"`
	DefaultAccessVLAN   *int64 `json:"defaultAccessVlan"`
	HostVLAN            *int64 `json:"hostVlan"`
	BridgeMacMode       string `json:"bridgeMacMode"`
	BridgeMacObjectID   *int64 `json:"bridgeMacObjectId"`
	BridgeMacSourcePort string `json:"bridgeMacSourcePort"`
	Ports               []struct {
		Name       string                       `json:"name"`
		VLANPolicy StandardSwitchPortVLANPolicy `json:"vlanPolicy"`
	} `json:"ports"`
}

type StandardSwitchPortVLANPolicy struct {
	Mode         string  `json:"mode"`
	UntaggedVLAN *int64  `json:"untaggedVlan,omitempty"`
	TaggedVLANs  []int64 `json:"taggedVlans"`
}

type StandardSwitchBridgeMac struct {
	Mode        string `json:"mode"`
	MacObjectID int64  `json:"macObjectId,omitempty"`
	Port        string `json:"port,omitempty"`
}

type StandardSwitchRequest struct {
	Name               string                                  `json:"name"`
	Private            bool                                    `json:"private"`
	MTU                int64                                   `json:"mtu,omitempty"`
	Ports              []string                                `json:"ports,omitempty"`
	BridgeMac          StandardSwitchBridgeMac                 `json:"bridgeMac"`
	VLAN               int64                                   `json:"vlan,omitempty"`
	VLANFiltering      bool                                    `json:"vlanFiltering"`
	DefaultAccessVLAN  *int64                                  `json:"defaultAccessVlan,omitempty"`
	HostVLAN           *int64                                  `json:"hostVlan,omitempty"`
	PortPolicies       map[string]StandardSwitchPortVLANPolicy `json:"portPolicies,omitempty"`
	ConfirmRCConflicts bool                                    `json:"confirmRCConflicts,omitempty"`
	Network4Manual     string                                  `json:"network4Manual,omitempty"`
	Gateway4Manual     string                                  `json:"gateway4Manual,omitempty"`
	DefaultRoute       bool                                    `json:"defaultRoute"`
	// ConfirmHostLayer3Removal must be true when Sylve removes host IP configuration from a physical interface.
	ConfirmHostLayer3Removal bool `json:"confirmHostLayer3Removal,omitempty"`
}

func (c *Client) CreateStandardSwitch(req *StandardSwitchRequest) (int64, error) {
	body, err := c.DoRequest("POST", "/network/switch/standard", req)
	if err != nil {
		return 0, err
	}

	id, err := decodeJSON[int64](body, "switch id")
	if err != nil {
		return 0, err
	}

	return id, nil
}

// ListStandardSwitches returns every standard switch on the host.
func (c *Client) ListStandardSwitches() ([]StandardSwitch, error) {
	body, err := c.DoRequest("GET", "/network/switch", nil)
	if err != nil {
		return nil, err
	}

	var switches struct {
		Standard []StandardSwitch `json:"standard"`
	}
	if err := json.Unmarshal(body, &switches); err != nil {
		return nil, fmt.Errorf("error unmarshaling switches: %w", err)
	}

	return switches.Standard, nil
}

// GetStandardSwitch returns nil when no standard switch with the given id exists.
func (c *Client) GetStandardSwitch(id int64) (*StandardSwitch, error) {
	body, err := c.DoRequest("GET", "/network/switch", nil)
	if err != nil {
		return nil, err
	}

	var switches struct {
		Standard []StandardSwitch `json:"standard"`
	}
	if err := json.Unmarshal(body, &switches); err != nil {
		return nil, fmt.Errorf("error unmarshaling switches: %w", err)
	}

	for i := range switches.Standard {
		if switches.Standard[i].ID == id {
			return &switches.Standard[i], nil
		}
	}

	return nil, nil
}

func (c *Client) UpdateStandardSwitch(id int64, req *StandardSwitchRequest) error {
	_, err := c.DoRequest("PUT", fmt.Sprintf("/network/switch/standard/%d", id), req)
	return err
}

func (c *Client) DeleteStandardSwitch(id int64) error {
	_, err := c.DoRequest("DELETE", fmt.Sprintf("/network/switch/standard/%d", id), nil)
	return err
}
