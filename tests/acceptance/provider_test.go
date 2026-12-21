package acceptance

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	"terraform-provider-sylve/internal/client"
	"terraform-provider-sylve/internal/provider"
)

// These tests run against a real Sylve node. resource.Test skips them unless TF_ACC is set.
var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"sylve": providerserver.NewProtocol6WithError(provider.New("test")()),
}

func testAccPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("SYLVE_HOST") == "" {
		t.Fatal("SYLVE_HOST must be set for acceptance tests")
	}
	if os.Getenv("SYLVE_TOKEN") == "" && (os.Getenv("SYLVE_USERNAME") == "" || os.Getenv("SYLVE_PASSWORD") == "") {
		t.Fatal("set SYLVE_TOKEN, or SYLVE_USERNAME and SYLVE_PASSWORD, for acceptance tests")
	}
}

func testAccClient() (*client.Client, error) {
	host := os.Getenv("SYLVE_HOST")
	token := os.Getenv("SYLVE_TOKEN")
	if token == "" {
		tok, err := client.NewClient(host, "").Login(os.Getenv("SYLVE_USERNAME"), os.Getenv("SYLVE_PASSWORD"))
		if err != nil {
			return nil, fmt.Errorf("logging in to Sylve: %w", err)
		}
		token = tok
	}
	return client.NewClient(host, token), nil
}
