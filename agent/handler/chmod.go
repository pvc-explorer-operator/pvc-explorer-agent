// Package handler provides HTTP handlers for PVC file operations.
package handler

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
)

// ChmodRequest is the JSON body for a chmod operation.
type ChmodRequest struct {
	Mode string `json:"mode"`
}

// ChmodResponse is the JSON response for a chmod operation.
type ChmodResponse struct {
	Changed string `json:"changed"`
	Mode    string `json:"mode"`
}

// ChmodHandler returns an HTTP handler that changes file or directory
// permissions in the PVC.
func ChmodHandler(root string) http.Handler {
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
		var req ChmodRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
			return
		}
		mode, err := strconv.ParseUint(req.Mode, 8, 32)
		if err != nil || mode > 0777 {
			http.Error(w, `{"error":"invalid mode"}`, http.StatusBadRequest)
			return
		}
		if err := os.Chmod(abs, os.FileMode(mode)); err != nil {
			if os.IsNotExist(err) {
				http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
				return
			}
			if os.IsPermission(err) {
				http.Error(w, `{"error":"permission denied"}`, http.StatusForbidden)
				return
			}
			http.Error(w, `{"error":"chmod failed"}`, http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(ChmodResponse{Changed: p, Mode: req.Mode})
	})
}
