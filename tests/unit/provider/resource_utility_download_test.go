package provider_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	. "terraform-provider-sylve/internal/provider"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

func TestFindMatchingUtilityDownload(t *testing.T) {
	isUpload := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/utilities/downloads" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}

		fmt.Fprintf(w, `{"status":"success","data":[{"id":21,"name":"image.raw","url":"https://example.invalid/image.raw","uType":"uncategorized","storagePool":"zroot","status":"done","isUpload":%t,"ignoreTLS":false,"automaticExtraction":false,"automaticRawConversion":false}]}`, isUpload)
	}))
	defer server.Close()

	r := NewUtilityDownloadResource().(*UtilityDownloadResource)
	r.Configure(context.Background(), resource.ConfigureRequest{ProviderData: client.NewClient(server.URL, "test-token")}, &resource.ConfigureResponse{})
	data := UtilityDownloadResourceModel{
		URL:                    types.StringValue("https://example.invalid/image.raw"),
		Filename:               types.StringNull(),
		DownloadType:           types.StringValue("uncategorized"),
		StoragePool:            types.StringNull(),
		IgnoreTLS:              types.BoolValue(false),
		AutomaticExtraction:    types.BoolValue(false),
		AutomaticRawConversion: types.BoolValue(false),
	}

	download, err := r.FindMatchingDownload(data)
	if err != nil {
		t.Fatalf("findMatchingDownload() error = %v", err)
	}
	if download == nil || download.ID != 21 {
		t.Fatalf("findMatchingDownload() = %+v, want download ID 21", download)
	}

	data.AutomaticRawConversion = types.BoolValue(true)
	download, err = r.FindMatchingDownload(data)
	if err == nil || download != nil {
		t.Fatalf("findMatchingDownload() = (%+v, %v), want an options conflict", download, err)
	}

	isUpload = true
	data.AutomaticRawConversion = types.BoolValue(false)
	download, err = r.FindMatchingDownload(data)
	if err == nil || download != nil {
		t.Fatalf("findMatchingDownload() = (%+v, %v), want uploaded-file conflict", download, err)
	}
}
