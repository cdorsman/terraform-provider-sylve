package client

import (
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

// VMFromTemplateRequest creates VMs from a template. Mode is "single" (one RID) or
// "multiple" (StartRID, Count, NamePrefix); Sylve defaults an empty Mode to "single".
type VMFromTemplateRequest struct {
	Mode string `json:"mode"`
	RID  uint   `json:"rid"`
	Name string `json:"name,omitempty"`

	RewriteCloudInitIdentity bool   `json:"rewriteCloudInitIdentity"`
	CloudInitPrefix          string `json:"cloudInitPrefix"`
}

type VMFromTemplateResponse struct {
	TaskID     uint   `json:"taskId"`
	TemplateID uint   `json:"templateId"`
	Action     string `json:"action"`
	Outcome    string `json:"outcome"`
}

type LifecycleTask struct {
	ID      uint   `json:"id"`
	Status  string `json:"status"`
	Message string `json:"message"`
	Error   string `json:"error"`
}

func (c *Client) ListVMTemplates() ([]VMTemplateSummary, error) {
	body, err := c.DoRequest("GET", "/vm/templates", nil)
	if err != nil {
		return nil, err
	}

	templates, err := decodeJSON[[]VMTemplateSummary](body, "VM templates")
	if err != nil {
		return nil, err
	}

	return templates, nil
}

func (c *Client) GetVMTemplate(id uint) (*VMTemplate, error) {
	body, err := c.DoRequest("GET", fmt.Sprintf("/vm/templates/%d", id), nil)
	if err != nil {
		if strings.Contains(err.Error(), "(404)") {
			return nil, nil
		}
		return nil, err
	}

	template, err := decodeJSON[VMTemplate](body, "VM template")
	if err != nil {
		return nil, err
	}

	return &template, nil
}

func (c *Client) CaptureVMTemplate(sourceRID uint, req *VMTemplateCaptureRequest) (*VMTemplateCaptureResponse, error) {
	body, err := c.DoRequest("POST", fmt.Sprintf("/vm/%d/templates", sourceRID), req)
	if err != nil {
		return nil, err
	}

	task, err := decodeJSON[VMTemplateCaptureResponse](body, "VM template capture response")
	if err != nil {
		return nil, err
	}

	return &task, nil
}

// GetLifecycleTask looks the task up in the recent lifecycle task list. Sylve builds
// that do not serve GET /tasks/lifecycle/{id} answer it with the web UI HTML page.
func (c *Client) GetLifecycleTask(id uint) (*LifecycleTask, error) {
	body, err := c.DoRequest("GET", "/tasks/lifecycle/recent?limit=200", nil)
	if err != nil {
		return nil, err
	}

	tasks, err := decodeJSON[[]LifecycleTask](body, "lifecycle tasks")
	if err != nil {
		return nil, err
	}

	for i := range tasks {
		if tasks[i].ID == id {
			return &tasks[i], nil
		}
	}

	return nil, fmt.Errorf("lifecycle task %d not found in the 200 most recent tasks", id)
}

func (c *Client) CreateVMFromTemplate(templateID uint, req *VMFromTemplateRequest) (*VMFromTemplateResponse, error) {
	body, err := c.DoRequest("POST", fmt.Sprintf("/vm/templates/%d/vms", templateID), req)
	if err != nil {
		return nil, err
	}

	task, err := decodeJSON[VMFromTemplateResponse](body, "VM from template response")
	if err != nil {
		return nil, err
	}

	return &task, nil
}

func (c *Client) DeleteVMTemplate(id uint) error {
	_, err := c.DoRequest("DELETE", fmt.Sprintf("/vm/templates/%d", id), nil)
	return err
}
