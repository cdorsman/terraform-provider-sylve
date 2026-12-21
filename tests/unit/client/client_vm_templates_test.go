package client_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	. "terraform-provider-sylve/internal/client"
	"testing"
)

func TestVMTemplateOperations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/vm/templates":
			fmt.Fprintln(w, `{"status":"success","data":[{"id":12,"name":"base","sourceVmName":"source-vm"}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/vm/templates/12":
			fmt.Fprintln(w, `{"status":"success","data":{"id":12,"name":"base","sourceVmName":"source-vm","sourceVmRid":101}}`)
		case r.Method == http.MethodPost && r.URL.Path == "/api/vm/101/templates":
			var request VMTemplateCaptureRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode capture request: %v", err)
			}
			if request.Name != "base" {
				t.Errorf("capture name = %q, want base", request.Name)
			}
			fmt.Fprintln(w, `{"status":"success","data":{"taskId":44,"sourceRid":101,"action":"convert","outcome":"queued"}}`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/tasks/lifecycle/recent" && r.URL.Query().Get("limit") == "200":
			fmt.Fprintln(w, `{"status":"success","data":[{"id":43,"status":"success","message":"other","error":""},{"id":44,"status":"success","message":"completed","error":""}]}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/vm/templates/12":
			fmt.Fprintln(w, `{"status":"success","data":null}`)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	c := NewClient(server.URL, "test-token")

	templates, err := c.ListVMTemplates()
	if err != nil {
		t.Fatalf("ListVMTemplates() error = %v", err)
	}
	if len(templates) != 1 || templates[0].Name != "base" || templates[0].SourceVMName != "source-vm" {
		t.Fatalf("ListVMTemplates() = %+v", templates)
	}

	template, err := c.GetVMTemplate(12)
	if err != nil {
		t.Fatalf("GetVMTemplate() error = %v", err)
	}
	if template == nil || template.SourceVMRID != 101 {
		t.Fatalf("GetVMTemplate() = %+v", template)
	}

	task, err := c.CaptureVMTemplate(101, &VMTemplateCaptureRequest{Name: "base"})
	if err != nil {
		t.Fatalf("CaptureVMTemplate() error = %v", err)
	}
	if task.TaskID != 44 {
		t.Fatalf("CaptureVMTemplate() task ID = %d, want 44", task.TaskID)
	}

	lifecycleTask, err := c.GetLifecycleTask(task.TaskID)
	if err != nil {
		t.Fatalf("GetLifecycleTask() error = %v", err)
	}
	if lifecycleTask.Status != "success" {
		t.Fatalf("GetLifecycleTask() status = %q, want success", lifecycleTask.Status)
	}

	if err := c.DeleteVMTemplate(12); err != nil {
		t.Fatalf("DeleteVMTemplate() error = %v", err)
	}
}

func TestCreateVMFromTemplateSendsSingleMode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodPost || r.URL.Path != "/api/vm/templates/12/vms" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}

		var request map[string]any
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode clone request: %v", err)
		}
		if request["mode"] != "single" || request["rid"] != float64(201) {
			t.Errorf("clone request = %+v, want mode single and rid 201", request)
		}
		if _, ok := request["name"]; ok {
			t.Errorf("clone request sent name although none was set: %+v", request)
		}

		fmt.Fprintln(w, `{"status":"success","data":{"taskId":57,"templateId":12,"action":"create","outcome":"queued"}}`)
	}))
	defer server.Close()

	c := NewClient(server.URL, "test-token")

	task, err := c.CreateVMFromTemplate(12, &VMFromTemplateRequest{Mode: "single", RID: 201})
	if err != nil {
		t.Fatalf("CreateVMFromTemplate() error = %v", err)
	}
	if task.TaskID != 57 {
		t.Fatalf("CreateVMFromTemplate() task ID = %d, want 57", task.TaskID)
	}
}

func TestUpdateVMCloudInitSendsAllFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodPut || r.URL.Path != "/api/vm/201/options/cloud-init" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}

		var request map[string]any
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode cloud-init request: %v", err)
		}
		if request["data"] != "#cloud-config" || request["metadata"] != "instance-id: x" || request["networkConfig"] != "" {
			t.Errorf("cloud-init request = %+v", request)
		}

		fmt.Fprintln(w, `{"status":"success","data":null}`)
	}))
	defer server.Close()

	c := NewClient(server.URL, "test-token")

	if err := c.UpdateVMCloudInit(201, "#cloud-config", "instance-id: x", ""); err != nil {
		t.Fatalf("UpdateVMCloudInit() error = %v", err)
	}
}

func TestCreateVMStorageFromImageSendsDownloadUUID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodPost || r.URL.Path != "/api/vm/211/storage/from-image" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}

		var request map[string]any
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode from-image request: %v", err)
		}
		if request["downloadUUID"] != "3a1ab275-c5f3-5bac-9d6d-aa0ce9a196e0" || request["storageType"] != "zvol" || request["emulation"] != "virtio-blk" {
			t.Errorf("from-image request = %+v", request)
		}

		fmt.Fprintln(w, `{"status":"success","data":{"id":15,"type":"zvol","name":"disk"}}`)
	}))
	defer server.Close()

	c := NewClient(server.URL, "test-token")

	storage, err := c.CreateVMStorageFromImage(211, &VMStorageFromImageRequest{
		DownloadUUID: "3a1ab275-c5f3-5bac-9d6d-aa0ce9a196e0",
		Name:         "disk",
		Pool:         "zroot",
		StorageType:  "zvol",
		Emulation:    "virtio-blk",
	})
	if err != nil {
		t.Fatalf("CreateVMStorageFromImage() error = %v", err)
	}
	if storage.ID != 15 {
		t.Fatalf("storage.ID = %d, want 15", storage.ID)
	}
}
