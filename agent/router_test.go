package agent

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterRoutes_ChownGuard(t *testing.T) {
	dir := t.TempDir()
	body := `{"uid":0,"gid":0}`

	readonly := http.NewServeMux()
	RegisterRoutes(readonly, dir, func(*http.Request) bool { return true })
	r := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/chown?path=foo.txt", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	readonly.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 in read-only mode, got %d: %s", w.Code, w.Body.String())
	}

	writable := http.NewServeMux()
	RegisterRoutes(writable, dir, func(*http.Request) bool { return false })
	r = httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/chown?path=missing.txt", bytes.NewBufferString(body))
	w = httptest.NewRecorder()
	writable.ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing file, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRegisterRoutes_ChmodGuard(t *testing.T) {
	dir := t.TempDir()
	body := `{"mode":"0755"}`

	readonly := http.NewServeMux()
	RegisterRoutes(readonly, dir, func(*http.Request) bool { return true })
	r := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/chmod?path=foo.txt", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	readonly.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 in read-only mode, got %d: %s", w.Code, w.Body.String())
	}

	writable := http.NewServeMux()
	RegisterRoutes(writable, dir, func(*http.Request) bool { return false })
	r = httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/chmod?path=missing.txt", bytes.NewBufferString(body))
	w = httptest.NewRecorder()
	writable.ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing file, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRegisterRoutes_MkdirGuard(t *testing.T) {
	dir := t.TempDir()

	readonly := http.NewServeMux()
	RegisterRoutes(readonly, dir, func(*http.Request) bool { return true })
	r := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/mkdir?path=newdir", nil)
	w := httptest.NewRecorder()
	readonly.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 in read-only mode, got %d: %s", w.Code, w.Body.String())
	}

	writable := http.NewServeMux()
	RegisterRoutes(writable, dir, func(*http.Request) bool { return false })
	r = httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/mkdir?path=newdir", nil)
	w = httptest.NewRecorder()
	writable.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 when writable, got %d: %s", w.Code, w.Body.String())
	}
}
