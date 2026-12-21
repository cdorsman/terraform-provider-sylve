package client

import (
	"fmt"
)

// DHCPConfig is the single DHCP server configuration of the host.
type DHCPConfig struct {
	ID               uint            `json:"id"`
	StandardSwitches []DHCPSwitchRef `json:"standardSwitches"`
	ManualSwitches   []DHCPSwitchRef `json:"manualSwitches"`
	DNSServers       []string        `json:"dnsServers"`
	Domain           string          `json:"domain"`
	ExpandHosts      bool            `json:"expandHosts"`
}

// DHCPSwitchRef identifies a switch that is served by the DHCP server.
type DHCPSwitchRef struct {
	ID uint `json:"id"`
}

// DHCPConfigRequest replaces the DHCP configuration. Sylve treats every list
// as the complete set, so callers must send all switches they want enabled.
type DHCPConfigRequest struct {
	StandardSwitches []uint   `json:"standardSwitches"`
	ManualSwitches   []uint   `json:"manualSwitches"`
	DNSServers       []string `json:"dnsServers"`
	Domain           string   `json:"domain"`
	ExpandHosts      bool     `json:"expandHosts"`
}

// DHCPRange is an address pool served by the DHCP server.
type DHCPRange struct {
	ID               uint   `json:"id"`
	Type             string `json:"type"`
	StartIP          string `json:"startIp"`
	EndIP            string `json:"endIp"`
	StandardSwitchID *uint  `json:"standardSwitchId"`
	ManualSwitchID   *uint  `json:"manualSwitchId"`
	Expiry           uint   `json:"expiry"`
}

// DHCPRangeRequest creates or replaces a DHCP range. Expiry 0 means infinite.
type DHCPRangeRequest struct {
	Type           string `json:"type"`
	StartIP        string `json:"startIp"`
	EndIP          string `json:"endIp"`
	StandardSwitch *uint  `json:"standardSwitch"`
	ManualSwitch   *uint  `json:"manualSwitch"`
	Expiry         uint   `json:"expiry"`
}

func (c *Client) GetDHCPConfig() (*DHCPConfig, error) {
	body, err := c.DoRequest("GET", "/network/dhcp/config", nil)
	if err != nil {
		return nil, err
	}

	config, err := decodeJSON[DHCPConfig](body, "DHCP config")
	if err != nil {
		return nil, err
	}

	return &config, nil
}

func (c *Client) ModifyDHCPConfig(req *DHCPConfigRequest) error {
	_, err := c.DoRequest("PUT", "/network/dhcp/config", req)
	return err
}

func (c *Client) ListDHCPRanges() ([]DHCPRange, error) {
	body, err := c.DoRequest("GET", "/network/dhcp/range", nil)
	if err != nil {
		return nil, err
	}

	ranges, err := decodeJSON[[]DHCPRange](body, "DHCP ranges")
	if err != nil {
		return nil, err
	}

	return ranges, nil
}

// GetDHCPRange returns nil when no range with the given id exists.
func (c *Client) GetDHCPRange(id uint) (*DHCPRange, error) {
	ranges, err := c.ListDHCPRanges()
	if err != nil {
		return nil, err
	}

	for i := range ranges {
		if ranges[i].ID == id {
			return &ranges[i], nil
		}
	}

	return nil, nil
}

func (c *Client) CreateDHCPRange(req *DHCPRangeRequest) (uint, error) {
	body, err := c.DoRequest("POST", "/network/dhcp/range", req)
	if err != nil {
		return 0, err
	}

	id, err := decodeJSON[uint](body, "DHCP range id")
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (c *Client) UpdateDHCPRange(id uint, req *DHCPRangeRequest) error {
	_, err := c.DoRequest("PUT", fmt.Sprintf("/network/dhcp/range/%d", id), req)
	return err
}

func (c *Client) DeleteDHCPRange(id uint) error {
	_, err := c.DoRequest("DELETE", fmt.Sprintf("/network/dhcp/range/%d", id), nil)
	return err
}
