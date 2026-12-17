// Package handler provides HTTP handlers for PVC file operations.
package handler

import (
	"encoding/json"
	"net/http"
	"os"
)

// MkdirResponse is the JSON response for a mkdir operation.
type MkdirResponse struct {
	Created string `json:"created"`
}

// MkdirHandler returns an HTTP handler that creates directories in the PVC,
// including any missing parent directories.
func MkdirHandler(root string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer recover500(w)
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodPost {
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		p := r.URL.Query().Get("path")
		if p == "" {
			http.Error(w, `{"error":"bad path"}`, http.StatusBadRequest)
			return
		}
		abs, err := safeJoin(root, p)
		if err != nil {
			http.Error(w, `{"error":"bad path"}`, http.StatusBadRequest)
			return
		}
		if err := os.MkdirAll(abs, 0750); err != nil {
			if os.IsPermission(err) {
				http.Error(w, `{"error":"permission denied"}`, http.StatusForbidden)
				return
			}
			http.Error(w, `{"error":"mkdir failed"}`, http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(MkdirResponse{Created: p})
	})
}
