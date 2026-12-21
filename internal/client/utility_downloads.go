package client

import (
	"encoding/json"
	"fmt"
	"strings"
)

type UtilityDownload struct {
	ID                     int64  `json:"id"`
	Name                   string `json:"name"`
	URL                    string `json:"url"`
	Status                 string `json:"status"`
	Type                   string `json:"type"`
	IsUpload               bool   `json:"isUpload"`
	DownloadType           string `json:"uType"`
	StoragePool            string `json:"storagePool"`
	IgnoreTLS              bool   `json:"ignoreTLS"`
	AutomaticExtraction    bool   `json:"automaticExtraction"`
	AutomaticRawConversion bool   `json:"automaticRawConversion"`
	Path                   string `json:"path"`
	UUID                   string `json:"uuid"`
	Error                  string `json:"error"`
	ExtractedPath          string `json:"extractedPath"`
}

type UtilityDownloadRequest struct {
	URL                    string `json:"url"`
	Filename               string `json:"filename,omitempty"`
	DownloadType           string `json:"downloadType,omitempty"`
	StoragePool            string `json:"storagePool,omitempty"`
	IgnoreTLS              bool   `json:"ignoreTLS"`
	AutomaticExtraction    bool   `json:"automaticExtraction"`
	AutomaticRawConversion bool   `json:"automaticRawConversion"`
}

func (c *Client) ListUtilityDownloads() ([]UtilityDownload, error) {
	body, err := c.DoRequest("GET", "/utilities/downloads", nil)
	if err != nil {
		return nil, err
	}

	var downloads []UtilityDownload
	if err := json.Unmarshal(body, &downloads); err != nil {
		return nil, fmt.Errorf("error unmarshaling utility downloads: %w", err)
	}

	return downloads, nil
}

func (c *Client) CreateUtilityDownload(req *UtilityDownloadRequest) (*UtilityDownload, error) {
	body, err := c.DoRequest("POST", "/utilities/downloads", req)
	if err != nil {
		return nil, err
	}

	var download UtilityDownload
	if err := json.Unmarshal(body, &download); err != nil {
		return nil, fmt.Errorf("error unmarshaling utility download response: %w", err)
	}
	if download.ID < 1 {
		return nil, fmt.Errorf("Sylve returned an invalid utility download ID")
	}

	return &download, nil
}

func (c *Client) DeleteUtilityDownload(id int64) error {
	body, err := c.DoRequest("DELETE", fmt.Sprintf("/utilities/downloads/%d", id), nil)
	if err != nil {
		if strings.Contains(err.Error(), "(404)") {
			return nil
		}
		return err
	}

	var result struct {
		Deleted []struct {
			ID int64 `json:"id"`
		} `json:"deleted"`
		Failed []struct {
			ID            int64    `json:"id"`
			Code          string   `json:"code"`
			RetainedPaths []string `json:"retainedPaths"`
		} `json:"failed"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("error unmarshaling utility download deletion response: %w", err)
	}

	for _, failed := range result.Failed {
		if failed.ID == id {
			return fmt.Errorf("Sylve failed to delete utility download %d: %s (retained paths: %s)", id, failed.Code, strings.Join(failed.RetainedPaths, ", "))
		}
	}
	for _, deleted := range result.Deleted {
		if deleted.ID == id {
			return nil
		}
	}

	return fmt.Errorf("Sylve did not confirm deletion of utility download %d", id)
}
