package client_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	. "terraform-provider-sylve/internal/client"
	"testing"
)

func TestCreateVMIncludesISOAndVNCResolution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/vm" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}

		var request VMCreateRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode VM create request: %v", err)
		}
		if request.ISO != "netinstall-uuid" {
			t.Errorf("VM create ISO = %q, want netinstall-uuid", request.ISO)
		}
		if request.VNCResolution != "640x480" {
			t.Errorf("VM create VNC resolution = %q, want 640x480", request.VNCResolution)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":null}`))
	}))
	defer server.Close()

	c := NewClient(server.URL, "test-token")
	if err := c.CreateVM(&VMCreateRequest{
		RID:           102,
		Name:          "debian",
		CPUSockets:    1,
		CPUCores:      2,
		CPUThreads:    1,
		RAM:           2147483648,
		TimeOffset:    "utc",
		ISO:           "netinstall-uuid",
		VNCResolution: "640x480",
	}); err != nil {
		t.Fatalf("CreateVM() error = %v", err)
	}
}
