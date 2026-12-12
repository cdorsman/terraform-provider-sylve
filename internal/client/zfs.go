package client

import (
	"encoding/json"
	"fmt"
)

type ZFSDataset struct {
	Name       string `json:"name"`
	GUID       string `json:"guid"`
	Type       string `json:"type"`
	Mountpoint string `json:"mountpoint"`
	Properties map[string]struct {
		Value string `json:"value"`
	} `json:"properties"`
}

type ZFSFilesystemRequest struct {
	Name       string            `json:"name,omitempty"`
	Parent     string            `json:"parent,omitempty"`
	Properties map[string]string `json:"properties,omitempty"`
}

func (c *Client) CreateZFSFilesystem(req *ZFSFilesystemRequest) error {
	_, err := c.doRequest("POST", "/zfs/datasets/filesystem", req)
	return err
}

// FindZFSDataset returns nil when no dataset with the given full name exists.
func (c *Client) FindZFSDataset(fullName string) (*ZFSDataset, error) {
	body, err := c.doRequest("GET", "/zfs/datasets", nil)
	if err != nil {
		return nil, err
	}

	var datasets []ZFSDataset
	if err := json.Unmarshal(body, &datasets); err != nil {
		return nil, fmt.Errorf("error unmarshaling datasets: %w", err)
	}

	for i := range datasets {
		if datasets[i].Name == fullName {
			return &datasets[i], nil
		}
	}

	return nil, nil
}

func (c *Client) UpdateZFSFilesystem(guid string, properties map[string]string) error {
	_, err := c.doRequest("PATCH", fmt.Sprintf("/zfs/datasets/filesystem/%s", guid), map[string]map[string]string{"properties": properties})
	return err
}

func (c *Client) DeleteZFSFilesystem(guid string) error {
	_, err := c.doRequest("DELETE", fmt.Sprintf("/zfs/datasets/filesystem/%s", guid), nil)
	return err
}
