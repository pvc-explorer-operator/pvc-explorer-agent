// Package embedui provides an embedded Vue UI handler with overlay support.
package embedui

import (
	"embed"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
)

//go:embed ui
var uiFS embed.FS

// Handler returns an HTTP handler that serves the embedded Vue UI.
// If overlayDir is set, files from that directory take precedence.
func Handler(overlayDir string) http.Handler {
	sub, err := fs.Sub(uiFS, "ui")
	if err != nil {
		panic("embedui: " + err.Error())
	}
	fsHandler := http.FileServer(http.FS(sub))
	overlayHandler := http.FileServer(http.Dir(overlayDir))

	// os.Root confines overlay lookups to overlayDir, preventing path
	// traversal via ".." or symlinks pointing outside the overlay.
	var overlayRoot *os.Root
	if overlayDir != "" {
		if root, err := os.OpenRoot(overlayDir); err == nil {
			overlayRoot = root
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if overlayRoot != nil {
			if name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/"); name != "" {
				if info, err := overlayRoot.Stat(name); err == nil && !info.IsDir() {
					overlayHandler.ServeHTTP(w, r)
					return
				}
			}
		}
		fsHandler.ServeHTTP(w, r)
	})
}
