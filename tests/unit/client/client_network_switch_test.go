package client_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	. "terraform-provider-sylve/internal/client"
	"testing"
)

func TestStandardSwitchVLANConfiguration(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request StandardSwitchRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode switch request: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if request.VLANFiltering != true || request.DefaultAccessVLAN == nil || *request.DefaultAccessVLAN != 30 {
			t.Errorf("VLAN switch configuration = filtering:%t default:%v, want filtering:true default:30", request.VLANFiltering, request.DefaultAccessVLAN)
		}
		policy, ok := request.PortPolicies["re0"]
		if !ok || policy.Mode != "trunk" || len(policy.TaggedVLANs) != 1 || policy.TaggedVLANs[0] != 30 {
			t.Errorf("re0 VLAN policy = %+v, want trunk tagged VLAN 30", policy)
		}

		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			_, _ = w.Write([]byte(`{"status":"success","data":21}`))
			return
		}
		if r.Method == http.MethodPut && r.URL.Path == "/api/network/switch/standard/21" {
			_, _ = w.Write([]byte(`{"status":"success","data":null}`))
			return
		}
		t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		http.NotFound(w, r)
	}))
	defer server.Close()

	thirty := int64(30)
	request := &StandardSwitchRequest{
		Name:              "debian-external",
		Private:           false,
		Ports:             []string{"re0"},
		VLANFiltering:     true,
		DefaultAccessVLAN: &thirty,
		PortPolicies: map[string]StandardSwitchPortVLANPolicy{
			"re0": {Mode: "trunk", TaggedVLANs: []int64{30}},
		},
		BridgeMac: StandardSwitchBridgeMac{Mode: "port", Port: "re0"},
	}

	c := NewClient(server.URL, "test-token")
	id, err := c.CreateStandardSwitch(request)
	if err != nil {
		t.Fatalf("CreateStandardSwitch() error = %v", err)
	}
	if id != 21 {
		t.Fatalf("CreateStandardSwitch() ID = %d, want 21", id)
	}
	if err := c.UpdateStandardSwitch(id, request); err != nil {
		t.Fatalf("UpdateStandardSwitch() error = %v", err)
	}
}

func TestCreateStandardSwitchIncludesLegacyVLAN(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request StandardSwitchRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode switch request: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if request.VLAN != 30 || request.VLANFiltering || !request.ConfirmRCConflicts {
			t.Errorf("switch VLAN configuration = vlan:%d filtering:%t confirm_rc:%t, want vlan:30 filtering:false confirm_rc:true", request.VLAN, request.VLANFiltering, request.ConfirmRCConflicts)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":21}`))
	}))
	defer server.Close()

	c := NewClient(server.URL, "test-token")
	_, err := c.CreateStandardSwitch(&StandardSwitchRequest{
		Name:               "debian-vlan30",
		Private:            false,
		Ports:              []string{"re0"},
		VLAN:               30,
		ConfirmRCConflicts: true,
		BridgeMac:          StandardSwitchBridgeMac{Mode: "port", Port: "re0"},
	})
	if err != nil {
		t.Fatalf("CreateStandardSwitch() error = %v", err)
	}
}
