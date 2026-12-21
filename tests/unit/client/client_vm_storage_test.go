package client_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	. "terraform-provider-sylve/internal/client"
	"testing"
)

func TestVMStorageOperations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/vm/101/storage":
			var request VMStorageAttachRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode storage attach request: %v", err)
			}
			if request.AttachType != "new" ||
				request.Name != "data" ||
				request.Pool == nil || *request.Pool != "zroot" ||
				request.StorageType != "zvol" ||
				request.Size == nil || *request.Size != 1073741824 ||
				request.Emulation != "virtio-blk" ||
				request.BootOrder == nil || *request.BootOrder != 2 {
				t.Errorf("unexpected storage attach request: %+v", request)
			}
			fmt.Fprintln(w, `{"status":"success","data":{"id":7,"type":"zvol","name":"data","pool":"zroot","size":1073741824,"emulation":"virtio-blk","bootOrder":2}}`)
		case r.Method == http.MethodPatch && r.URL.Path == "/api/vm/101/storage/7":
			var request VMStorageUpdateRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode storage update request: %v", err)
			}
			if request.Name == nil || *request.Name != "data-renamed" ||
				request.Size == nil || *request.Size != 2147483648 {
				t.Errorf("unexpected storage update request: %+v", request)
			}
			fmt.Fprintln(w, `{"status":"success","data":{"id":7,"type":"zvol","name":"data-renamed","pool":"zroot","size":2147483648,"emulation":"virtio-blk","bootOrder":2}}`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/vm/101":
			fmt.Fprintln(w, `{"status":"success","data":{"rid":101,"storages":[{"id":7,"type":"zvol","name":"data-renamed","pool":"zroot","size":2147483648,"emulation":"virtio-blk","bootOrder":2}]}}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/vm/101/storage/7":
			if r.URL.Query().Get("deleteBacking") != "true" {
				t.Errorf("deleteBacking query = %q, want true", r.URL.Query().Get("deleteBacking"))
			}
			fmt.Fprintln(w, `{"status":"success","data":null}`)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	c := NewClient(server.URL, "test-token")
	pool := "zroot"
	size := int64(1073741824)
	bootOrder := 2
	storage, err := c.AttachVMStorage(101, &VMStorageAttachRequest{
		AttachType:  "new",
		Name:        "data",
		Pool:        &pool,
		StorageType: "zvol",
		Size:        &size,
		Emulation:   "virtio-blk",
		BootOrder:   &bootOrder,
	})
	if err != nil {
		t.Fatalf("AttachVMStorage() error = %v", err)
	}
	if storage.ID != 7 || storage.Type != "zvol" {
		t.Fatalf("AttachVMStorage() = %+v", storage)
	}

	newName := "data-renamed"
	newSize := int64(2147483648)
	updated, err := c.UpdateVMStorage(101, storage.ID, &VMStorageUpdateRequest{
		Name: &newName,
		Size: &newSize,
	})
	if err != nil {
		t.Fatalf("UpdateVMStorage() error = %v", err)
	}
	if updated.Name != newName || updated.Size != newSize {
		t.Fatalf("UpdateVMStorage() = %+v", updated)
	}

	vm, err := c.GetVM(101)
	if err != nil {
		t.Fatalf("GetVM() error = %v", err)
	}
	if len(vm.Storages) != 1 || vm.Storages[0].ID != storage.ID || vm.Storages[0].Size != newSize {
		t.Fatalf("GetVM() storages = %+v", vm.Storages)
	}

	if err := c.DetachVMStorage(101, storage.ID, true); err != nil {
		t.Fatalf("DetachVMStorage() error = %v", err)
	}
}
