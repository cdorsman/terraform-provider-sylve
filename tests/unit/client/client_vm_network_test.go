package client_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	. "terraform-provider-sylve/internal/client"
	"testing"
)

func TestVMNetworkOperations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/vm/101/networks":
			var request VMNetworkCreateRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode attach request: %v", err)
			}
			if request.Emulation != "virtio" || request.SwitchName != "private" || request.MacID != 12 {
				t.Errorf("unexpected attach request: %+v", request)
			}
			fmt.Fprintln(w, `{"status":"success","data":{"id":7,"emulation":"virtio","enable":true,"macId":12,"attachment":{"switchName":"private"}}}`)
		case r.Method == http.MethodPatch && r.URL.Path == "/api/vm/101/networks/7":
			var request map[string]json.RawMessage
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode update request: %v", err)
			}
			if string(request["enable"]) != "false" {
				t.Errorf("expected enable=false, got %s", request["enable"])
			}
			fmt.Fprintln(w, `{"status":"success","data":{"id":7,"emulation":"virtio","enable":false,"macId":12,"attachment":{"switchName":"private"}}}`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/vm/101":
			fmt.Fprintln(w, `{"status":"success","data":{"rid":101,"networks":[{"id":7,"emulation":"virtio","enable":false,"macId":12,"attachment":{"switchName":"private"}}]}}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/vm/101/networks/7":
			fmt.Fprintln(w, `{"status":"success","data":null}`)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	c := NewClient(server.URL, "test-token")

	attached, err := c.AttachVMNetwork(101, &VMNetworkCreateRequest{
		Emulation:  "virtio",
		SwitchName: "private",
		MacID:      12,
	})
	if err != nil {
		t.Fatalf("AttachVMNetwork() error = %v", err)
	}
	if attached.ID != 7 || attached.Attachment.SwitchName != "private" {
		t.Fatalf("AttachVMNetwork() = %+v", attached)
	}

	enabled := false
	updated, err := c.UpdateVMNetwork(101, attached.ID, &VMNetworkUpdateRequest{Enabled: &enabled})
	if err != nil {
		t.Fatalf("UpdateVMNetwork() error = %v", err)
	}
	if updated.Enabled {
		t.Fatal("UpdateVMNetwork() returned enabled=true, want false")
	}

	vm, err := c.GetVM(101)
	if err != nil {
		t.Fatalf("GetVM() error = %v", err)
	}
	if len(vm.Networks) != 1 || vm.Networks[0].ID != attached.ID || vm.Networks[0].Attachment.SwitchName != "private" {
		t.Fatalf("GetVM() networks = %+v", vm.Networks)
	}

	if err := c.DetachVMNetwork(101, attached.ID); err != nil {
		t.Fatalf("DetachVMNetwork() error = %v", err)
	}
}
