package client_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	. "terraform-provider-sylve/internal/client"
	"testing"
)

func TestUtilityDownloadOperations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/utilities/downloads":
			fmt.Fprintln(w, `{"status":"success","data":[{"id":21,"uuid":"file-uuid","path":"/downloads/image.raw","name":"image.raw","type":"http","url":"https://example.invalid/image.raw","uType":"uncategorized","storagePool":"zroot","status":"pending","ignoreTLS":false,"automaticExtraction":false,"automaticRawConversion":true}]}`)
		case r.Method == http.MethodPost && r.URL.Path == "/api/utilities/downloads":
			var request UtilityDownloadRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode download request: %v", err)
			}
			if request.URL != "https://example.invalid/image.raw" ||
				request.Filename != "image.raw" ||
				request.DownloadType != "uncategorized" ||
				request.StoragePool != "zroot" ||
				!request.AutomaticRawConversion {
				t.Errorf("unexpected download request: %+v", request)
			}
			fmt.Fprintln(w, `{"status":"success","data":{"id":21,"status":"pending"}}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/utilities/downloads/21":
			fmt.Fprintln(w, `{"status":"success","data":{"deleted":[{"id":21,"uuid":"file-uuid","name":"image.raw","type":"http"}],"failed":[]}}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/utilities/downloads/22":
			fmt.Fprintln(w, `{"status":"success","data":{"deleted":[],"failed":[{"id":22,"code":"download_in_use","retainedPaths":["/vm/disk.raw"]}]}}`)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	c := NewClient(server.URL, "test-token")

	downloads, err := c.ListUtilityDownloads()
	if err != nil {
		t.Fatalf("ListUtilityDownloads() error = %v", err)
	}
	if len(downloads) != 1 || downloads[0].ID != 21 || downloads[0].AutomaticRawConversion != true {
		t.Fatalf("ListUtilityDownloads() = %+v", downloads)
	}

	download, err := c.CreateUtilityDownload(&UtilityDownloadRequest{
		URL:                    "https://example.invalid/image.raw",
		Filename:               "image.raw",
		DownloadType:           "uncategorized",
		StoragePool:            "zroot",
		AutomaticRawConversion: true,
	})
	if err != nil {
		t.Fatalf("CreateUtilityDownload() error = %v", err)
	}
	if download.ID != 21 || download.Status != "pending" {
		t.Fatalf("CreateUtilityDownload() = %+v", download)
	}

	if err := c.DeleteUtilityDownload(21); err != nil {
		t.Fatalf("DeleteUtilityDownload() error = %v", err)
	}
	if err := c.DeleteUtilityDownload(22); err == nil {
		t.Fatal("DeleteUtilityDownload() expected an error when Sylve reports a retained file")
	}
}
