package client_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	. "terraform-provider-sylve/internal/client"
	"testing"
)

func TestDoRequestIncludesAPIErrorCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"status":"error","message":"failed_to_update_switch","error":"standard_switch_port_has_host_ip"}`))
	}))
	defer server.Close()

	c := NewClient(server.URL, "test-token")
	_, err := c.DoRequest(http.MethodGet, "/network/switch", nil)
	if err == nil {
		t.Fatal("doRequest() error = nil, want API conflict")
	}
	if !strings.Contains(err.Error(), "standard_switch_port_has_host_ip") {
		t.Fatalf("doRequest() error = %q, want API error code", err)
	}
}
