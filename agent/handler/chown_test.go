package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestChownHandler(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "foo.txt"), []byte("abc"), 0644); err != nil {
		t.Fatal(err)
	}
	uid, gid := os.Getuid(), os.Getgid()
	h := ChownHandler(dir)
	body := bytes.NewBufferString(fmt.Sprintf(`{"uid":%d,"gid":%d}`, uid, gid))
	r := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/chown?path=foo.txt", body)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp ChownResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if resp.Changed != "foo.txt" || resp.UID != uid || resp.GID != gid {
		t.Fatalf("unexpected response: %+v", resp)
	}
	info, err := os.Stat(filepath.Join(dir, "foo.txt"))
	if err != nil {
		t.Fatal(err)
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		t.Fatal("expected *syscall.Stat_t")
	}
	if int(st.Uid) != uid || int(st.Gid) != gid {
		t.Fatalf("expected uid=%d gid=%d, got uid=%d gid=%d", uid, gid, st.Uid, st.Gid)
	}
}

func TestChownHandler_Errors(t *testing.T) {
	dir := t.TempDir()
	h := ChownHandler(dir)

	cases := []struct {
		name   string
		method string
		target string
		body   string
		code   int
	}{
		{"method not allowed", http.MethodGet, "/api/chown?path=foo.txt", `{"uid":0,"gid":0}`, http.StatusMethodNotAllowed},
		{"invalid json", http.MethodPost, "/api/chown?path=foo.txt", `not json`, http.StatusBadRequest},
		{"not found", http.MethodPost, "/api/chown?path=missing.txt", `{"uid":0,"gid":0}`, http.StatusNotFound},
		{"traversal stays inside root", http.MethodPost, "/api/chown?path=../../etc/passwd", `{"uid":0,"gid":0}`, http.StatusNotFound},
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
