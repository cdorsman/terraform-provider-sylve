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
	RID           uint        `json:"rid"`
	Name          string      `json:"name"`
	Description   string      `json:"description"`
	RAM           int64       `json:"ram"`
	CPUSockets    int64       `json:"cpuSockets"`
	CPUCores      int64       `json:"cpuCores"`
	CPUThreads    int64       `json:"cpuThreads"`
	TimeOffset    string      `json:"timeOffset"`
	VNCResolution string      `json:"vncResolution"`
	State         int64       `json:"state"`
	Networks      []VMNetwork `json:"networks"`
	Storages      []VMStorage `json:"storages"`

	CloudInitData          string `json:"cloudInitData"`
	CloudInitMetaData      string `json:"cloudInitMetaData"`
	CloudInitNetworkConfig string `json:"cloudInitNetworkConfig"`
}

type VMNetwork struct {
	ID             int64               `json:"id"`
	Emulation      string              `json:"emulation"`
	Enabled        bool                `json:"enable"`
	MacID          *int64              `json:"macId"`
	SwitchName     string              `json:"switchName"`
	StandardSwitch *StandardSwitch     `json:"standardSwitch"`
	Attachment     VMNetworkAttachment `json:"attachment"`
}

type VMNetworkAttachment struct {
	SwitchName string `json:"switchName"`
}

func (n VMNetwork) EffectiveSwitchName() string {
	if n.Attachment.SwitchName != "" {
		return n.Attachment.SwitchName
	}
	if n.SwitchName != "" {
		return n.SwitchName
	}
	if n.StandardSwitch != nil {
		return n.StandardSwitch.Name
	}
	return ""
}

type VMNetworkCreateRequest struct {
	Emulation  string `json:"emulation"`
	SwitchName string `json:"switchName"`
	MacID      int64  `json:"macId,omitempty"`
}

type VMNetworkUpdateRequest struct {
	Emulation  string `json:"emulation,omitempty"`
	SwitchName string `json:"switchName,omitempty"`
	Enabled    *bool  `json:"enable,omitempty"`
	MacID      *int64 `json:"macId,omitempty"`
}

type VMCreateRequest struct {
	RID                  uint   `json:"rid"`
	Name                 string `json:"name"`
	Description          string `json:"description,omitempty"`
	CPUSockets           int64  `json:"cpuSockets"`
	CPUCores             int64  `json:"cpuCores"`
	CPUThreads           int64  `json:"cpuThreads"`
	RAM                  int64  `json:"ram"`
	TimeOffset           string `json:"timeOffset"`
	ISO                  string `json:"iso,omitempty"`
	StoragePool          string `json:"storagePool,omitempty"`
	StorageSize          int64  `json:"storageSize,omitempty"`
	StorageType          string `json:"storageType,omitempty"`
	StorageEmulationType string `json:"storageEmulationType,omitempty"`
	SwitchEmulationType  string `json:"switchEmulationType,omitempty"`
	SwitchName           string `json:"switchName,omitempty"`
	VNCEnabled           bool   `json:"vncEnabled"`
	VNCPort              int64  `json:"vncPort,omitempty"`
	VNCResolution        string `json:"vncResolution,omitempty"`
}

type VMSnapshot struct {
	CreatedAt        string   `json:"createdAt"`
	Description      string   `json:"description"`
	ID               uint     `json:"id"`
	Name             string   `json:"name"`
	ParentSnapshotID uint     `json:"parentSnapshotId"`
	RID              uint     `json:"rid"`
	RootDatasets     []string `json:"rootDatasets"`
	SnapshotName     string   `json:"snapshotName"`
	UpdatedAt        string   `json:"updatedAt"`
	VMID             uint     `json:"vmId"`
}

type VMSnapshotCreateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// Jail Types
type Jail struct {
	CTID           uint   `json:"ctId"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	Hostname       string `json:"hostname"`
	Cores          int64  `json:"cores"`
	Memory         int64  `json:"memory"`
	Type           string `json:"type"`
	ResourceLimits bool   `json:"resourceLimits"`
	StartAtBoot    bool   `json:"startAtBoot"`
}

type JailCreateRequest struct {
	CTID           uint   `json:"ctId"`
	Name           string `json:"name"`
	Pool           string `json:"pool"`
	Type           string `json:"type"`
	BootstrapName  string `json:"bootstrapName,omitempty"`
	SwitchName     string `json:"switchName,omitempty"`
	DHCP           bool   `json:"dhcp"`
	Description    string `json:"description,omitempty"`
	Hostname       string `json:"hostname,omitempty"`
	ResourceLimits bool   `json:"resourceLimits"`
	Cores          int64  `json:"cores,omitempty"`
	Memory         int64  `json:"memory,omitempty"`
	StartAtBoot    bool   `json:"startAtBoot"`
}

// Network Types
type NetworkInterface struct {
	Name      string `json:"name"`
	IPAddress string `json:"ip_address,omitempty"`
	Netmask   string `json:"netmask,omitempty"`
	Gateway   string `json:"gateway,omitempty"`
	MTU       int32  `json:"mtu,omitempty"`
	Status    string `json:"status,omitempty"`
	Type      string `json:"type,omitempty"`
}

type NetworkInterfaceUpdateRequest struct {
	IPAddress string `json:"ip_address,omitempty"`
	Netmask   string `json:"netmask,omitempty"`
	Gateway   string `json:"gateway,omitempty"`
	MTU       int32  `json:"mtu,omitempty"`
}

// System Types
type SystemSettings struct {
	Pools    []string `json:"pools"`
	Services []string `json:"services"`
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
		message := apiResp.Message
		if apiResp.Error != "" && apiResp.Error != apiResp.Message {
			message = fmt.Sprintf("%s (%s)", message, apiResp.Error)
		}
		return nil, fmt.Errorf("API error (%d): %s", resp.StatusCode, message)
	}

	var apiResp APIResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("error unmarshaling API response: %w", err)
	}

	return apiResp.Data, nil
}

// VM Operations
func (c *Client) CreateVM(vm *VMCreateRequest) error {
	_, err := c.doRequest("POST", "/vm", vm)
	return err
}

func (c *Client) StartVM(rid uint) error {
	_, err := c.doRequest("POST", fmt.Sprintf("/vm/%d/actions/start", rid), nil)
	return err
}

func (c *Client) GetVM(rid uint) (*VM, error) {
	respBody, err := c.doRequest("GET", fmt.Sprintf("/vm/%d", rid), nil)
	if err != nil {
		return nil, err
	}

	var vm VM
	if err := json.Unmarshal(respBody, &vm); err != nil {
		return nil, fmt.Errorf("error unmarshaling VM response: %w", err)
	}

	return &vm, nil
}

func (c *Client) UpdateVMName(rid uint, name string) error {
	_, err := c.doRequest("PATCH", fmt.Sprintf("/vm/%d/name", rid), map[string]string{"name": name})
	return err
}

func (c *Client) UpdateVMDescription(rid uint, description string) error {
	_, err := c.doRequest("PATCH", fmt.Sprintf("/vm/%d/description", rid), map[string]string{"description": description})
	return err
}

// UpdateVMCPU requires the VM to be shut off.
func (c *Client) UpdateVMCPU(rid uint, sockets, cores, threads int64) error {
	_, err := c.doRequest("PUT", fmt.Sprintf("/vm/%d/hardware/cpu", rid), map[string]int64{
		"cpuSockets": sockets,
		"cpuCores":   cores,
		"cpuThreads": threads,
	})
	return err
}

// UpdateVMRAM requires the VM to be shut off.
func (c *Client) UpdateVMRAM(rid uint, ram int64) error {
	_, err := c.doRequest("PUT", fmt.Sprintf("/vm/%d/hardware/ram", rid), map[string]int64{"ram": ram})
	return err
}

// UpdateVMCloudInit replaces the cloud-init user data, metadata and network config.
// Sylve requires the VM to be shut off and rejects data without metadata.
func (c *Client) UpdateVMCloudInit(rid uint, data, metadata, networkConfig string) error {
	_, err := c.doRequest("PUT", fmt.Sprintf("/vm/%d/options/cloud-init", rid), map[string]string{
		"data":          data,
		"metadata":      metadata,
		"networkConfig": networkConfig,
	})
	return err
}

func (c *Client) AttachVMNetwork(rid uint, network *VMNetworkCreateRequest) (*VMNetwork, error) {
	body, err := c.doRequest("POST", fmt.Sprintf("/vm/%d/networks", rid), network)
	if err != nil {
		return nil, err
	}

	var attached VMNetwork
	if err := json.Unmarshal(body, &attached); err != nil {
		return nil, fmt.Errorf("error unmarshaling VM network response: %w", err)
	}

	return &attached, nil
}

func (c *Client) UpdateVMNetwork(rid uint, networkID int64, updates *VMNetworkUpdateRequest) (*VMNetwork, error) {
	body, err := c.doRequest("PATCH", fmt.Sprintf("/vm/%d/networks/%d", rid, networkID), updates)
	if err != nil {
		return nil, err
	}

	var updated VMNetwork
	if err := json.Unmarshal(body, &updated); err != nil {
		return nil, fmt.Errorf("error unmarshaling VM network response: %w", err)
	}

	return &updated, nil
}

func (c *Client) DetachVMNetwork(rid uint, networkID int64) error {
	_, err := c.doRequest("DELETE", fmt.Sprintf("/vm/%d/networks/%d", rid, networkID), nil)
	return err
}

func (c *Client) DeleteVM(rid uint) error {
	_, err := c.doRequest("DELETE", fmt.Sprintf("/vm/%d?deletemacs=true&deleterawdisks=true&deletevolumes=true", rid), nil)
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

func (c *Client) CreateVMSnapshot(rid uint, snapshot *VMSnapshotCreateRequest) (*VMSnapshot, error) {
	respBody, err := c.doRequest("POST", fmt.Sprintf("/vm/%d/snapshots", rid), snapshot)
	if err != nil {
		return nil, err
	}

	var result VMSnapshot
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("error unmarshaling VM snapshot response: %w", err)
	}

	return &result, nil
}

func (c *Client) ListVMSnapshots(rid uint) ([]VMSnapshot, error) {
	respBody, err := c.doRequest("GET", fmt.Sprintf("/vm/%d/snapshots", rid), nil)
	if err != nil {
		return nil, err
	}

	var snapshots []VMSnapshot
	if err := json.Unmarshal(respBody, &snapshots); err != nil {
		return nil, fmt.Errorf("error unmarshaling VM snapshots response: %w", err)
	}

	return snapshots, nil
}

func (c *Client) DeleteVMSnapshot(rid, snapshotID uint) error {
	_, err := c.doRequest("DELETE", fmt.Sprintf("/vm/%d/snapshots/%d", rid, snapshotID), nil)
	return err
}

func (c *Client) RestoreVMSnapshot(rid, snapshotID uint) error {
	_, err := c.doRequest("POST", fmt.Sprintf("/vm/%d/snapshots/%d/rollback", rid, snapshotID), nil)
	return err
}

// Jail Operations
func (c *Client) CreateJail(jail *JailCreateRequest) error {
	_, err := c.doRequest("POST", "/jail", jail)
	return err
}

func (c *Client) StartJail(ctid uint) error {
	_, err := c.doRequest("POST", fmt.Sprintf("/jail/%d/actions/start", ctid), nil)
	return err
}

func (c *Client) GetJail(ctid uint) (*Jail, error) {
	respBody, err := c.doRequest("GET", fmt.Sprintf("/jail/%d", ctid), nil)
	if err != nil {
		return nil, err
	}

	var jail Jail
	if err := json.Unmarshal(respBody, &jail); err != nil {
		return nil, fmt.Errorf("error unmarshaling Jail response: %w", err)
	}

	return &jail, nil
}

func (c *Client) UpdateJailName(ctid uint, name string) error {
	_, err := c.doRequest("PATCH", fmt.Sprintf("/jail/%d/name", ctid), map[string]string{"name": name})
	return err
}

func (c *Client) UpdateJailDescription(ctid uint, description string) error {
	_, err := c.doRequest("PATCH", fmt.Sprintf("/jail/%d/description", ctid), map[string]string{"description": description})
	return err
}

func (c *Client) UpdateJailCores(ctid uint, cores int64) error {
	_, err := c.doRequest("PUT", fmt.Sprintf("/jail/%d/hardware/cpu", ctid), map[string]int64{"cores": cores})
	return err
}

func (c *Client) UpdateJailMemory(ctid uint, memory int64) error {
	_, err := c.doRequest("PUT", fmt.Sprintf("/jail/%d/hardware/ram", ctid), map[string]int64{"memory": memory})
	return err
}

func (c *Client) DeleteJail(ctid uint) error {
	_, err := c.doRequest("DELETE", fmt.Sprintf("/jail/%d?deletemacs=true&deleterootfs=true", ctid), nil)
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
	respBody, err := c.doRequest("GET", "/system/basic-settings", nil)
	if err != nil {
		return nil, err
	}

	var settings SystemSettings
	if err := json.Unmarshal(respBody, &settings); err != nil {
		return nil, fmt.Errorf("error unmarshaling SystemSettings response: %w", err)
	}

	return &settings, nil
}

// SetUsablePools replaces the complete set of ZFS pools Sylve may use.
func (c *Client) SetUsablePools(pools []string) error {
	_, err := c.doRequest("PUT", "/system/basic-settings/pools", pools)
	return err
}

func (c *Client) SetServiceEnabled(service string, enabled bool) error {
	_, err := c.doRequest("PATCH", fmt.Sprintf("/system/basic-settings/services/%s", service), map[string]bool{"enabled": enabled})
	return err
}
