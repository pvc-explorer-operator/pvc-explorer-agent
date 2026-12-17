package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestMkdirHandler(t *testing.T) {
	dir := t.TempDir()
	h := MkdirHandler(dir)

	r := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/mkdir?path=empty", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp MkdirResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if resp.Created != "empty" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	info, err := os.Stat(filepath.Join(dir, "empty"))
	if err != nil {
		t.Fatalf("directory not created: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("expected directory")
	}
	if perm := info.Mode().Perm(); perm != 0750 {
		t.Fatalf("expected mode 0750, got %04o", perm)
	}

	// Nested path creates missing parent directories.
	r = httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/mkdir?path=a/b/c", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if info, err := os.Stat(filepath.Join(dir, "a", "b", "c")); err != nil || !info.IsDir() {
		t.Fatalf("nested directory not created: %v", err)
	}

	// Existing directory is a no-op success.
	r = httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/mkdir?path=empty", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for existing dir, got %d: %s", w.Code, w.Body.String())
	}
}

func TestMkdirHandler_Errors(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "afile"), []byte("abc"), 0644); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(filepath.Dir(dir), "mkdir-escape-test")
	h := MkdirHandler(dir)

	cases := []struct {
		name   string
		method string
		target string
		code   int
	}{
		{"method not allowed", http.MethodGet, "/api/mkdir?path=newdir", http.StatusMethodNotAllowed},
		{"empty path", http.MethodPost, "/api/mkdir?path=", http.StatusBadRequest},
		{"missing path", http.MethodPost, "/api/mkdir", http.StatusBadRequest},
		{"path exists as file", http.MethodPost, "/api/mkdir?path=afile", http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequestWithContext(context.Background(), tc.method, tc.target, nil)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.code {
				t.Fatalf("expected %d, got %d: %s", tc.code, w.Code, w.Body.String())
			}
			var resp map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("expected json error response, got %q: %v", w.Body.String(), err)
			}
			if resp["error"] == "" {
				t.Fatalf("expected error field in response, got %v", resp)
			}
		})
	}

	// Traversal attempts resolve inside root and never escape it.
	r := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/mkdir?path=../../outside-dir", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "outside-dir")); err != nil {
		t.Fatalf("expected dir created inside root: %v", err)
	}
	if _, err := os.Stat(outside); !os.IsNotExist(err) {
		t.Fatalf("directory escaped root: %s", outside)
	}
}
