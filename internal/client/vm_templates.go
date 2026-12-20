package client

import (
	"encoding/json"
	"fmt"
	"strings"
)

type VMTemplateSummary struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	SourceVMName string `json:"sourceVmName"`
}

type VMTemplate struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	SourceVMName string `json:"sourceVmName"`
	SourceVMRID  uint   `json:"sourceVmRid"`
}

type VMTemplateCaptureRequest struct {
	Name string `json:"name"`
}

type VMTemplateCaptureResponse struct {
	TaskID    uint   `json:"taskId"`
	SourceRID uint   `json:"sourceRid"`
	Action    string `json:"action"`
	Outcome   string `json:"outcome"`
}

type LifecycleTask struct {
	ID      uint   `json:"id"`
	Status  string `json:"status"`
	Message string `json:"message"`
	Error   string `json:"error"`
}

func (c *Client) ListVMTemplates() ([]VMTemplateSummary, error) {
	body, err := c.doRequest("GET", "/vm/templates", nil)
	if err != nil {
		return nil, err
	}

	var templates []VMTemplateSummary
	if err := json.Unmarshal(body, &templates); err != nil {
		return nil, fmt.Errorf("error unmarshaling VM templates: %w", err)
	}

	return templates, nil
}

func (c *Client) GetVMTemplate(id uint) (*VMTemplate, error) {
	body, err := c.doRequest("GET", fmt.Sprintf("/vm/templates/%d", id), nil)
	if err != nil {
		if strings.Contains(err.Error(), "(404)") {
			return nil, nil
		}
		return nil, err
	}

	var template VMTemplate
	if err := json.Unmarshal(body, &template); err != nil {
		return nil, fmt.Errorf("error unmarshaling VM template: %w", err)
	}

	return &template, nil
}

func (c *Client) CaptureVMTemplate(sourceRID uint, req *VMTemplateCaptureRequest) (*VMTemplateCaptureResponse, error) {
	body, err := c.doRequest("POST", fmt.Sprintf("/vm/%d/templates", sourceRID), req)
	if err != nil {
		return nil, err
	}

	var task VMTemplateCaptureResponse
	if err := json.Unmarshal(body, &task); err != nil {
		return nil, fmt.Errorf("error unmarshaling VM template capture response: %w", err)
	}

	return &task, nil
}

func (c *Client) GetLifecycleTask(id uint) (*LifecycleTask, error) {
	body, err := c.doRequest("GET", fmt.Sprintf("/tasks/lifecycle/%d", id), nil)
	if err != nil {
		return nil, err
	}

	var task LifecycleTask
	if err := json.Unmarshal(body, &task); err != nil {
		return nil, fmt.Errorf("error unmarshaling lifecycle task: %w", err)
	}

	return &task, nil
}

func (c *Client) DeleteVMTemplate(id uint) error {
	_, err := c.doRequest("DELETE", fmt.Sprintf("/vm/templates/%d", id), nil)
	return err
}
