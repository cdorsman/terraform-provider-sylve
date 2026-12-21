package client

import (
	"encoding/json"
	"fmt"
)

type VMStorage struct {
	ID               uint   `json:"id"`
	Type             string `json:"type"`
	Name             string `json:"name"`
	DownloadUUID     string `json:"uuid"`
	Pool             string `json:"pool"`
	Enable           bool   `json:"enable"`
	Size             int64  `json:"size"`
	Emulation        string `json:"emulation"`
	FilesystemTarget string `json:"filesystemTarget"`
	ReadOnly         bool   `json:"readOnly"`
	RecordSize       int    `json:"recordSize"`
	VolBlockSize     int    `json:"volBlockSize"`
	BootOrder        int    `json:"bootOrder"`
}

type VMStorageAttachRequest struct {
	AttachType  string  `json:"attachType"`
	Name        string  `json:"name"`
	Pool        *string `json:"pool,omitempty"`
	StorageType string  `json:"storageType"`
	Size        *int64  `json:"size,omitempty"`
	Emulation   string  `json:"emulation"`
	BootOrder   *int    `json:"bootOrder,omitempty"`
}

type VMStorageUpdateRequest struct {
	Name      *string `json:"name,omitempty"`
	Size      *int64  `json:"size,omitempty"`
	Emulation *string `json:"emulation,omitempty"`
	BootOrder *int    `json:"bootOrder,omitempty"`
}

// VMStorageFromImageRequest creates a writable raw or ZVOL disk seeded from a Sylve download.
type VMStorageFromImageRequest struct {
	DownloadUUID string `json:"downloadUUID"`
	Name         string `json:"name"`
	Pool         string `json:"pool"`
	StorageType  string `json:"storageType"`
	Size         *int64 `json:"size,omitempty"`
	Emulation    string `json:"emulation"`
	BootOrder    *int   `json:"bootOrder,omitempty"`
}

func (c *Client) CreateVMStorageFromImage(rid uint, req *VMStorageFromImageRequest) (*VMStorage, error) {
	body, err := c.DoRequest("POST", fmt.Sprintf("/vm/%d/storage/from-image", rid), req)
	if err != nil {
		return nil, err
	}

	var storage VMStorage
	if err := json.Unmarshal(body, &storage); err != nil {
		return nil, fmt.Errorf("error unmarshaling VM storage response: %w", err)
	}

	return &storage, nil
}

func (c *Client) AttachVMStorage(rid uint, req *VMStorageAttachRequest) (*VMStorage, error) {
	body, err := c.DoRequest("POST", fmt.Sprintf("/vm/%d/storage", rid), req)
	if err != nil {
		return nil, err
	}

	var storage VMStorage
	if err := json.Unmarshal(body, &storage); err != nil {
		return nil, fmt.Errorf("error unmarshaling VM storage response: %w", err)
	}

	return &storage, nil
}

func (c *Client) UpdateVMStorage(rid, storageID uint, req *VMStorageUpdateRequest) (*VMStorage, error) {
	body, err := c.DoRequest("PATCH", fmt.Sprintf("/vm/%d/storage/%d", rid, storageID), req)
	if err != nil {
		return nil, err
	}

	var storage VMStorage
	if err := json.Unmarshal(body, &storage); err != nil {
		return nil, fmt.Errorf("error unmarshaling VM storage response: %w", err)
	}

	return &storage, nil
}

func (c *Client) DetachVMStorage(rid, storageID uint, deleteBacking bool) error {
	endpoint := fmt.Sprintf("/vm/%d/storage/%d", rid, storageID)
	if deleteBacking {
		endpoint += "?deleteBacking=true"
	}
	_, err := c.DoRequest("DELETE", endpoint, nil)
	return err
}
