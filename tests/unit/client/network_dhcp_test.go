package client_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	. "terraform-provider-sylve/internal/client"
	"testing"
)

func TestDHCPRangeAndConfigRequests(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPut && r.URL.Path == "/api/network/dhcp/config":
			var request DHCPConfigRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode DHCP config request: %v", err)
			}
			if len(request.StandardSwitches) != 1 || request.StandardSwitches[0] != 22 {
				t.Errorf("standardSwitches = %v, want [22]", request.StandardSwitches)
			}
			_, _ = w.Write([]byte(`{"status":"success","data":null}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/network/dhcp/range":
			var raw map[string]any
			if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
				t.Errorf("decode DHCP range request: %v", err)
			}
			if raw["standardSwitch"] != float64(22) || raw["manualSwitch"] != nil {
				t.Errorf("range switches = standard:%v manual:%v, want standard:22 manual:null", raw["standardSwitch"], raw["manualSwitch"])
			}
			_, _ = w.Write([]byte(`{"status":"success","data":5}`))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	c := NewClient(server.URL, "test-token")
	if err := c.ModifyDHCPConfig(&DHCPConfigRequest{StandardSwitches: []uint{22}, DNSServers: []string{"1.1.1.1"}, Domain: "lan"}); err != nil {
		t.Fatalf("ModifyDHCPConfig() error = %v", err)
	}

	standard := uint(22)
	id, err := c.CreateDHCPRange(&DHCPRangeRequest{Type: "ipv4", StartIP: "10.10.10.100", EndIP: "10.10.10.200", StandardSwitch: &standard, Expiry: 3600})
	if err != nil {
		t.Fatalf("CreateDHCPRange() error = %v", err)
	}
	if id != 5 {
		t.Fatalf("CreateDHCPRange() ID = %d, want 5", id)
	}
}
