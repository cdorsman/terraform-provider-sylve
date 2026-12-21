package client

import (
	"encoding/json"
	"fmt"
)

// DHCPStaticLease maps a MAC address or DUID to a fixed address inside a DHCP range.
type DHCPStaticLease struct {
	ID          uint   `json:"id"`
	Hostname    string `json:"hostname"`
	Comments    string `json:"comments"`
	IPRaw       string `json:"ipRaw"`
	MACRaw      string `json:"macRaw"`
	DUIDRaw     string `json:"duidRaw"`
	DHCPRangeID uint   `json:"dhcpRangeId"`
}

// DHCPStaticLeaseRequest creates or replaces a static lease. The address is sent
// either as a raw IP or as a Host network object (IPObjectID); Sylve rejects raw
// addresses on some builds, so the object form is required there.
type DHCPStaticLeaseRequest struct {
	Hostname    string `json:"hostname"`
	Comments    string `json:"comments"`
	IPObjectID  *uint  `json:"ipId,omitempty"`
	IPRaw       string `json:"ipRaw,omitempty"`
	MACObjectID *uint  `json:"macId,omitempty"`
	MACRaw      string `json:"macRaw,omitempty"`
	DUIDRaw     string `json:"duidRaw"`
	DHCPRangeID uint   `json:"dhcpRangeId"`
}

type dhcpLeaseList struct {
	DB []DHCPStaticLease `json:"db"`
}

// GetDHCPStaticLease returns nil when no static lease with the given id exists.
func (c *Client) GetDHCPStaticLease(id uint) (*DHCPStaticLease, error) {
	body, err := c.DoRequest("GET", "/network/dhcp/lease", nil)
	if err != nil {
		return nil, err
	}

	var leases dhcpLeaseList
	if err := json.Unmarshal(body, &leases); err != nil {
		return nil, fmt.Errorf("error unmarshaling DHCP leases: %w", err)
	}

	for i := range leases.DB {
		if leases.DB[i].ID == id {
			return &leases.DB[i], nil
		}
	}

	return nil, nil
}

func (c *Client) CreateDHCPStaticLease(req *DHCPStaticLeaseRequest) (uint, error) {
	body, err := c.DoRequest("POST", "/network/dhcp/lease", req)
	if err != nil {
		return 0, err
	}

	var id uint
	if err := json.Unmarshal(body, &id); err != nil {
		return 0, fmt.Errorf("error unmarshaling DHCP lease id: %w", err)
	}

	return id, nil
}

func (c *Client) UpdateDHCPStaticLease(id uint, req *DHCPStaticLeaseRequest) error {
	_, err := c.DoRequest("PUT", fmt.Sprintf("/network/dhcp/lease/%d", id), req)
	return err
}

func (c *Client) DeleteDHCPStaticLease(id uint) error {
	_, err := c.DoRequest("DELETE", fmt.Sprintf("/network/dhcp/lease/%d", id), nil)
	return err
}
