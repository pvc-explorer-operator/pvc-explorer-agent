package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestChmodHandler(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "foo.txt")
	if err := os.WriteFile(filePath, []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}
	h := ChmodHandler(dir)
	r := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/chmod?path=foo.txt", bytes.NewBufferString(`{"mode":"0755"}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp ChmodResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if resp.Changed != "foo.txt" || resp.Mode != "0755" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	info, err := os.Stat(filePath)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0755 {
		t.Fatalf("expected mode 0755, got %04o", perm)
	}

	// chmod on a directory
	r = httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/chmod?path=sub", bytes.NewBufferString(`{"mode":"0700"}`))
	w = httptest.NewRecorder()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0755); err != nil {
		t.Fatal(err)
	}
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	info, err = os.Stat(filepath.Join(dir, "sub"))
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0700 {
		t.Fatalf("expected mode 0700, got %04o", perm)
	}
}

func TestChmodHandler_Errors(t *testing.T) {
	dir := t.TempDir()
	h := ChmodHandler(dir)

	cases := []struct {
		name   string
		method string
		target string
		body   string
		code   int
	}{
		{"method not allowed", http.MethodGet, "/api/chmod?path=foo.txt", `{"mode":"0755"}`, http.StatusMethodNotAllowed},
		{"invalid json", http.MethodPost, "/api/chmod?path=foo.txt", `not json`, http.StatusBadRequest},
		{"empty mode", http.MethodPost, "/api/chmod?path=foo.txt", `{"mode":""}`, http.StatusBadRequest},
		{"non-octal mode", http.MethodPost, "/api/chmod?path=foo.txt", `{"mode":"999"}`, http.StatusBadRequest},
		{"non-numeric mode", http.MethodPost, "/api/chmod?path=foo.txt", `{"mode":"rwx"}`, http.StatusBadRequest},
		{"mode out of range", http.MethodPost, "/api/chmod?path=foo.txt", `{"mode":"1777"}`, http.StatusBadRequest},
		{"not found", http.MethodPost, "/api/chmod?path=missing.txt", `{"mode":"0755"}`, http.StatusNotFound},
		{"traversal stays inside root", http.MethodPost, "/api/chmod?path=../../etc/passwd", `{"mode":"0755"}`, http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequestWithContext(context.Background(), tc.method, tc.target, bytes.NewBufferString(tc.body))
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
}
