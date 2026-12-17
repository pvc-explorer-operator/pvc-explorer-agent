// Package handler provides HTTP handlers for PVC file operations.
package handler

import (
	"encoding/json"
	"net/http"
	"os"
)

// ChownRequest is the JSON body for a chown operation.
type ChownRequest struct {
	UID int `json:"uid"`
	GID int `json:"gid"`
}

// ChownResponse is the JSON response for a chown operation.
type ChownResponse struct {
	Changed string `json:"changed"`
	UID     int    `json:"uid"`
	GID     int    `json:"gid"`
}

// ChownHandler returns an HTTP handler that changes file or directory
// ownership in the PVC.
func ChownHandler(root string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer recover500(w)
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodPost {
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		p := r.URL.Query().Get("path")
		abs, err := safeJoin(root, p)
		if err != nil {
			http.Error(w, `{"error":"bad path"}`, http.StatusBadRequest)
			return
		}
		var req ChownRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
			return
		}
		if err := os.Chown(abs, req.UID, req.GID); err != nil {
			if os.IsNotExist(err) {
				http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
				return
			}
			if os.IsPermission(err) {
				http.Error(w, `{"error":"permission denied"}`, http.StatusForbidden)
				return
			}
			http.Error(w, `{"error":"chown failed"}`, http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(ChownResponse{Changed: p, UID: req.UID, GID: req.GID})
	})
}
