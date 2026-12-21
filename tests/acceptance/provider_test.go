package acceptance

import (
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
	for _, name := range []string{"SYLVE_HOST", "SYLVE_TOKEN"} {
		if os.Getenv(name) == "" {
			t.Fatalf("%s must be set for acceptance tests", name)
		}
	}
}

func testAccClient() *client.Client {
	return client.NewClient(os.Getenv("SYLVE_HOST"), os.Getenv("SYLVE_TOKEN"))
}
