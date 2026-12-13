package client

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

func NewClient(baseURL, token string) *Client {
	tlsConfig := &tls.Config{
		InsecureSkipVerify: true,
	}
	
	transport := &http.Transport{
		TLSClientConfig: tlsConfig,
	}
	
	return &Client{
		BaseURL:    strings.TrimSuffix(baseURL, "/"),
		Token:      token,
		HTTPClient: &http.Client{Transport: transport},
	}
}

// VM Types
type VM struct {
	Rid         string `json:"rid,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	CPUs        int32  `json:"cpus,omitempty"`
	RAM         int64  `json:"ram,omitempty"`
	Status      string `json:"status,omitempty"`
	CPUSockets  int32  `json:"CPUSockets,omitempty"`
	CPUCores    int32  `json:"CPUCores,omitempty"`
	CPUThreads  int32  `json:"CPUThreads,omitempty"`
	RID         uint   `json:"RID,omitempty"`
	TimeOffset  string `json:"TimeOffset,omitempty"`
}

type VMCreateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	RID         uint   `json:"RID"`
	CPUSockets  int32  `json:"CPUSockets"`
	CPUCores    int32  `json:"CPUCores"`
	CPUThreads  int32  `json:"CPUThreads"`
	RAM         int64  `json:"RAM"`
	TimeOffset  string `json:"TimeOffset"`
}

// Jail Types
type Jail struct {
	CTID        uint32 `json:"ctid,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Status      string `json:"status,omitempty"`
	Hostname    string `json:"hostname,omitempty"`
	CPUs        int32  `json:"cpus,omitempty"`
	RAM         int64  `json:"ram,omitempty"`
	Pool        string `json:"pool,omitempty"`
	Type        string `json:"type,omitempty"`
}

type JailCreateRequest struct {
	CTID        uint32 `json:"ctid"`
	Pool        string `json:"pool"`
	Type        string `json:"type"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Hostname    string `json:"hostname,omitempty"`
	CPUs        int32  `json:"cpus,omitempty"`
	RAM         int64  `json:"ram,omitempty"`
}

// Network Types
type NetworkInterface struct {
	Name       string `json:"name"`
	IPAddress  string `json:"ip_address,omitempty"`
	Netmask    string `json:"netmask,omitempty"`
	Gateway    string `json:"gateway,omitempty"`
	MTU        int32  `json:"mtu,omitempty"`
	Status     string `json:"status,omitempty"`
	Type       string `json:"type,omitempty"`
}

type NetworkInterfaceUpdateRequest struct {
	IPAddress string `json:"ip_address,omitempty"`
	Netmask   string `json:"netmask,omitempty"`
	Gateway   string `json:"gateway,omitempty"`
	MTU       int32  `json:"mtu,omitempty"`
}

// System Types
type SystemSettings struct {
	Hostname string `json:"hostname,omitempty"`
	Timezone string `json:"timezone,omitempty"`
	DNSServers []string `json:"dns_servers,omitempty"`
}

// API Response Wrapper
type APIResponse struct {
	Status  string          `json:"status"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	Error   string          `json:"error"`
}

// API Error Response
type APIError struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// doRequest performs HTTP requests to the Sylve API
func (c *Client) doRequest(method, endpoint string, body interface{}) ([]byte, error) {
	url := fmt.Sprintf("%s/api%s", c.BaseURL, endpoint)

	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("error marshaling request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.Token))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		var apiResp APIResponse
		if err := json.Unmarshal(respBody, &apiResp); err != nil {
			return nil, fmt.Errorf("error %d from API: %s", resp.StatusCode, string(respBody))
		}
		return nil, fmt.Errorf("API error (%d): %s", resp.StatusCode, apiResp.Message)
	}

	var apiResp APIResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("error unmarshaling API response: %w", err)
	}

	return apiResp.Data, nil
}

// VM Operations
func (c *Client) CreateVM(vm *VMCreateRequest) (*VM, error) {
	respBody, err := c.doRequest("POST", "/vm", vm)
	if err != nil {
		return nil, err
	}

	var result VM
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("error unmarshaling VM response: %w", err)
	}

	return &result, nil
}

func (c *Client) GetVM(rid string) (*VM, error) {
	respBody, err := c.doRequest("GET", fmt.Sprintf("/vm/%s", rid), nil)
	if err != nil {
		return nil, err
	}

	var vm VM
	if err := json.Unmarshal(respBody, &vm); err != nil {
		return nil, fmt.Errorf("error unmarshaling VM response: %w", err)
	}

	return &vm, nil
}

func (c *Client) UpdateVM(rid string, updates map[string]interface{}) (*VM, error) {
	endpoint := fmt.Sprintf("/vm/%s", rid)
	respBody, err := c.doRequest("PATCH", endpoint, updates)
	if err != nil {
		return nil, err
	}

	var vm VM
	if err := json.Unmarshal(respBody, &vm); err != nil {
		return nil, fmt.Errorf("error unmarshaling VM response: %w", err)
	}

	return &vm, nil
}

func (c *Client) DeleteVM(rid string) error {
	_, err := c.doRequest("DELETE", fmt.Sprintf("/vm/%s", rid), nil)
	return err
}

func (c *Client) ListVMs() ([]VM, error) {
	respBody, err := c.doRequest("GET", "/vm", nil)
	if err != nil {
		return nil, err
	}

	var vms []VM
	if err := json.Unmarshal(respBody, &vms); err != nil {
		return nil, fmt.Errorf("error unmarshaling VMs response: %w", err)
	}

	return vms, nil
}

// Jail Operations
func (c *Client) CreateJail(jail *JailCreateRequest) (*Jail, error) {
	respBody, err := c.doRequest("POST", "/jail", jail)
	if err != nil {
		return nil, err
	}

	var result Jail
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("error unmarshaling Jail response: %w", err)
	}

	return &result, nil
}

func (c *Client) GetJail(ctid string) (*Jail, error) {
	respBody, err := c.doRequest("GET", fmt.Sprintf("/jail/%s", ctid), nil)
	if err != nil {
		return nil, err
	}

	var jail Jail
	if err := json.Unmarshal(respBody, &jail); err != nil {
		return nil, fmt.Errorf("error unmarshaling Jail response: %w", err)
	}

	return &jail, nil
}

func (c *Client) UpdateJail(ctid string, updates map[string]interface{}) (*Jail, error) {
	// Jail updates are done via specific endpoints
	endpoint := fmt.Sprintf("/jail/%s", ctid)
	respBody, err := c.doRequest("PATCH", endpoint, updates)
	if err != nil {
		return nil, err
	}

	var jail Jail
	if err := json.Unmarshal(respBody, &jail); err != nil {
		return nil, fmt.Errorf("error unmarshaling Jail response: %w", err)
	}

	return &jail, nil
}

func (c *Client) DeleteJail(ctid string) error {
	_, err := c.doRequest("DELETE", fmt.Sprintf("/jail/%s", ctid), nil)
	return err
}

func (c *Client) ListJails() ([]Jail, error) {
	respBody, err := c.doRequest("GET", "/jail", nil)
	if err != nil {
		return nil, err
	}

	var jails []Jail
	if err := json.Unmarshal(respBody, &jails); err != nil {
		return nil, fmt.Errorf("error unmarshaling Jails response: %w", err)
	}

	return jails, nil
}

// Network Operations
func (c *Client) GetNetworkInterface(name string) (*NetworkInterface, error) {
	respBody, err := c.doRequest("GET", fmt.Sprintf("/network/interface/%s", name), nil)
	if err != nil {
		return nil, err
	}

	var iface NetworkInterface
	if err := json.Unmarshal(respBody, &iface); err != nil {
		return nil, fmt.Errorf("error unmarshaling NetworkInterface response: %w", err)
	}

	return &iface, nil
}

func (c *Client) UpdateNetworkInterface(name string, updates *NetworkInterfaceUpdateRequest) (*NetworkInterface, error) {
	respBody, err := c.doRequest("PUT", fmt.Sprintf("/network/interface/%s/l3", name), updates)
	if err != nil {
		return nil, err
	}

	var iface NetworkInterface
	if err := json.Unmarshal(respBody, &iface); err != nil {
		return nil, fmt.Errorf("error unmarshaling NetworkInterface response: %w", err)
	}

	return &iface, nil
}

func (c *Client) ListNetworkInterfaces() ([]NetworkInterface, error) {
	respBody, err := c.doRequest("GET", "/network/interface", nil)
	if err != nil {
		return nil, err
	}

	var ifaces []NetworkInterface
	if err := json.Unmarshal(respBody, &ifaces); err != nil {
		return nil, fmt.Errorf("error unmarshaling NetworkInterfaces response: %w", err)
	}

	return ifaces, nil
}

// System Operations
func (c *Client) GetSystemSettings() (*SystemSettings, error) {
	respBody, err := c.doRequest("GET", "/basic/settings", nil)
	if err != nil {
		return nil, err
	}

	var settings SystemSettings
	if err := json.Unmarshal(respBody, &settings); err != nil {
		return nil, fmt.Errorf("error unmarshaling SystemSettings response: %w", err)
	}

	return &settings, nil
}

func (c *Client) UpdateSystemSettings(settings *SystemSettings) (*SystemSettings, error) {
	respBody, err := c.doRequest("PUT", "/basic/settings", settings)
	if err != nil {
		return nil, err
	}

	var result SystemSettings
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("error unmarshaling SystemSettings response: %w", err)
	}

	return &result, nil
}
