package service

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"buildbook/internal/db"
	"buildbook/internal/model"
)

type mockWebDAVServer struct {
	mu       sync.RWMutex
	user     string
	pass     string
	dirs     map[string]bool
	files    map[string][]byte
	server   *httptest.Server
}

func newMockWebDAVServer(user, pass string) *mockWebDAVServer {
	m := &mockWebDAVServer{
		user:  user,
		pass:  pass,
		dirs:  map[string]bool{"/dav": true},
		files: make(map[string][]byte),
	}
	m.server = httptest.NewServer(http.HandlerFunc(m.handle))
	return m
}

func (m *mockWebDAVServer) close() {
	m.server.Close()
}

func (m *mockWebDAVServer) endpoint() string {
	return m.server.URL + "/dav"
}

func (m *mockWebDAVServer) handle(w http.ResponseWriter, r *http.Request) {
	u, p, ok := r.BasicAuth()
	if !ok || u != m.user || p != m.pass {
		w.Header().Set("WWW-Authenticate", `Basic realm="WebDAV"`)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	reqPath := strings.TrimRight(r.URL.Path, "/")
	if reqPath == "" {
		reqPath = "/"
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	switch r.Method {
	case "PROPFIND":
		if m.dirs[reqPath] {
			w.WriteHeader(http.StatusMultiStatus)
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="utf-8"?><D:multistatus xmlns:D="DAV:"></D:multistatus>`))
			return
		}
		http.NotFound(w, r)
	case "MKCOL":
		if m.dirs[reqPath] {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		m.dirs[reqPath] = true
		w.WriteHeader(http.StatusCreated)
	case http.MethodPut:
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		m.files[reqPath] = body
		w.WriteHeader(http.StatusCreated)
	case http.MethodGet:
		data, exists := m.files[reqPath]
		if !exists {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	case http.MethodHead:
		if _, exists := m.files[reqPath]; !exists {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func TestWebDAVUploadConflictDownloadAndAutoBackup(t *testing.T) {
	srv := newMockWebDAVServer("tester", "app-pass-123")
	defer srv.close()

	// Device A setup.
	dirA := t.TempDir()
	storeA, err := db.Open(filepath.Join(dirA, "buildbook.db"))
	if err != nil {
		t.Fatalf("open storeA: %v", err)
	}
	defer storeA.Close()

	ordersA := NewOrderService(storeA)
	davA := NewWebDAVService(storeA)

	if _, err := ordersA.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-01",
		Salesperson: "高陈龙",
		Customer:    "甲客户",
		MachineQty:  2,
		UnitAmount:  50,
		HardwareItems: []model.HardwareItemInput{
			{Category: "GPU", ModelName: "4090", Quantity: 2},
		},
	}); err != nil {
		t.Fatalf("create order on A: %v", err)
	}

	// Verify 401 error on wrong password.
	if _, err := davA.TestConnection(model.WebDAVConfigDTO{
		Endpoint:  srv.endpoint(),
		Username:  "tester",
		Password:  "wrong-pass",
		RemoteDir: "BuildBook",
	}); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("expected 401 error on bad password, got: %v", err)
	}

	// Valid connection test before upload.
	status, err := davA.TestConnection(model.WebDAVConfigDTO{
		Endpoint:  srv.endpoint(),
		Username:  "tester",
		Password:  "app-pass-123",
		RemoteDir: "Apps/BuildBook",
	})
	if err != nil {
		t.Fatalf("TestConnection failed: %v", err)
	}
	if !status.Connected || status.RemoteExists || status.LocalOrderCount != 1 {
		t.Fatalf("unexpected initial status: %+v", status)
	}

	// Save config and upload from Device A.
	if _, err := davA.SaveConfig(model.WebDAVConfigDTO{
		Enabled:   true,
		Endpoint:  srv.endpoint(),
		Username:  "tester",
		Password:  "app-pass-123",
		RemoteDir: "Apps/BuildBook",
		AutoSync:  true,
	}); err != nil {
		t.Fatalf("SaveConfig A: %v", err)
	}

	upRes, err := davA.Upload(false)
	if err != nil {
		t.Fatalf("Upload A failed: %v", err)
	}
	if !upRes.Success || upRes.Conflict || upRes.RemoteMeta == nil || upRes.RemoteMeta.OrderCount != 1 {
		t.Fatalf("unexpected Upload A result: %+v", upRes)
	}

	// Device B with different local order triggers conflict on Upload(false).
	dirB := t.TempDir()
	storeB, err := db.Open(filepath.Join(dirB, "buildbook.db"))
	if err != nil {
		t.Fatalf("open storeB: %v", err)
	}
	defer storeB.Close()

	ordersB := NewOrderService(storeB)
	davB := NewWebDAVService(storeB)
	if _, err := ordersB.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-02",
		Salesperson: "黄文潮",
		Customer:    "乙客户",
		MachineQty:  3,
		UnitAmount:  40,
	}); err != nil {
		t.Fatalf("create order on B: %v", err)
	}
	if _, err := davB.SaveConfig(model.WebDAVConfigDTO{
		Enabled:   true,
		Endpoint:  srv.endpoint(),
		Username:  "tester",
		Password:  "app-pass-123",
		RemoteDir: "Apps/BuildBook",
	}); err != nil {
		t.Fatalf("SaveConfig B: %v", err)
	}

	conflictRes, err := davB.Upload(false)
	if err != nil {
		t.Fatalf("Upload B conflict check failed: %v", err)
	}
	if !conflictRes.Conflict || conflictRes.Success || conflictRes.RemoteMeta == nil {
		t.Fatalf("expected conflict on Device B first upload, got: %+v", conflictRes)
	}

	// Device B downloads Device A's snapshot, creating a pre-pull auto-backup first.
	dlRes, err := davB.Download()
	if err != nil {
		t.Fatalf("Download on B failed: %v", err)
	}
	if !dlRes.Success {
		t.Fatalf("expected download success, got: %+v", dlRes)
	}

	activeB, err := ordersB.ListActiveOrders(model.OrderFilter{})
	if err != nil {
		t.Fatalf("ListActiveOrders on B: %v", err)
	}
	if len(activeB.Orders) != 1 || activeB.Orders[0].Salesperson != "高陈龙" {
		t.Fatalf("expected Device A order restored onto Device B, got: %+v", activeB.Orders)
	}

	// Confirm before-webdav-pull auto-backup was created and webdav.json stayed intact.
	backupsB, err := storeB.ListAutoBackups()
	if err != nil || len(backupsB) != 1 || !strings.Contains(backupsB[0].Name, "before-webdav-pull") {
		t.Fatalf("expected before-webdav-pull auto-backup, got: %+v (err=%v)", backupsB, err)
	}
	cfgB, err := davB.GetConfig()
	if err != nil || !cfgB.Enabled || cfgB.LastSyncAction != "download" {
		t.Fatalf("expected webdav config preserved after download, got: %+v (err=%v)", cfgB, err)
	}

	// Force upload from Device B after adding a second order.
	if _, err := ordersB.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-03",
		Salesperson: "张泽松",
		Customer:    "丙客户",
		MachineQty:  4,
		UnitAmount:  30,
	}); err != nil {
		t.Fatalf("create second order on B: %v", err)
	}
	forceRes, err := davB.Upload(true)
	if err != nil || !forceRes.Success || forceRes.RemoteMeta.OrderCount != 2 {
		t.Fatalf("expected force upload success with 2 orders, got: %+v (err=%v)", forceRes, err)
	}

	// Tamper remote sync-meta.json SHA-256 and confirm Download rejects corrupt transfer.
	srv.mu.Lock()
	metaRaw := srv.files["/dav/Apps/BuildBook/sync-meta.json"]
	var meta model.WebDAVRemoteMeta
	_ = json.Unmarshal(metaRaw, &meta)
	meta.SHA256 = "0000000000000000000000000000000000000000000000000000000000000000"
	tampered, _ := json.Marshal(meta)
	srv.files["/dav/Apps/BuildBook/sync-meta.json"] = tampered
	srv.mu.Unlock()

	if _, err := davA.Download(); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("expected SHA-256 mismatch error on tampered remote metadata, got: %v", err)
	}
}
