package client

import (
	"encoding/json"
	"fmt"
)

type FirewallNATRule struct {
	ID                int64    `json:"id,omitempty"`
	Name              string   `json:"name"`
	Description       string   `json:"description"`
	Enabled           bool     `json:"enabled"`
	Log               bool     `json:"log"`
	Priority          int64    `json:"priority,omitempty"`
	NATType           string   `json:"natType"`
	Family            string   `json:"family"`
	Protocol          string   `json:"protocol"`
	IngressInterfaces []string `json:"ingressInterfaces"`
	EgressInterfaces  []string `json:"egressInterfaces"`
	SourceRaw         string   `json:"sourceRaw"`
	DestRaw           string   `json:"destRaw"`
	DstPortsRaw       string   `json:"dstPortsRaw"`
	TranslateMode     string   `json:"translateMode,omitempty"`
	TranslateToRaw    string   `json:"translateToRaw"`
	DNATTargetRaw     string   `json:"dnatTargetRaw"`
	RedirectPortsRaw  string   `json:"redirectPortsRaw"`
}

func (c *Client) CreateFirewallNATRule(rule *FirewallNATRule) (int64, error) {
	body, err := c.doRequest("POST", "/network/firewall/nat", rule)
	if err != nil {
		return 0, err
	}

	var id int64
	if err := json.Unmarshal(body, &id); err != nil {
		return 0, fmt.Errorf("error unmarshaling NAT rule id: %w", err)
	}

	return id, nil
}

// GetFirewallNATRule returns nil when no rule with the given id exists.
func (c *Client) GetFirewallNATRule(id int64) (*FirewallNATRule, error) {
	body, err := c.doRequest("GET", "/network/firewall/nat", nil)
	if err != nil {
		return nil, err
	}

	var rules []FirewallNATRule
	if err := json.Unmarshal(body, &rules); err != nil {
		return nil, fmt.Errorf("error unmarshaling NAT rules: %w", err)
	}

	for i := range rules {
		if rules[i].ID == id {
			return &rules[i], nil
		}
	}

	return nil, nil
}

func (c *Client) UpdateFirewallNATRule(id int64, rule *FirewallNATRule) error {
	_, err := c.doRequest("PUT", fmt.Sprintf("/network/firewall/nat/%d", id), rule)
	return err
}

func (c *Client) DeleteFirewallNATRule(id int64) error {
	_, err := c.doRequest("DELETE", fmt.Sprintf("/network/firewall/nat/%d", id), nil)
	return err
}
