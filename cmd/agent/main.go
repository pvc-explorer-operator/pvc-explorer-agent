package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	embedui "github.com/pvc-explorer-operator/pvc-explorer-agent"
	"github.com/pvc-explorer-operator/pvc-explorer-agent/agent"
	"github.com/pvc-explorer-operator/pvc-explorer-agent/agent/pvcwatch"
)

var buildVersion = ""

func version() string {
	if buildVersion != "" {
		return buildVersion
	}
	exe, err := os.Executable()
	if err != nil {
		return "unknown"
	}
	info, err := os.Stat(exe)
	if err != nil {
		return "unknown"
	}
	return fmt.Sprintf("%d", info.ModTime().Unix())
}

type modeState struct {
	mu      sync.RWMutex
	forceRW bool
	watcher *pvcwatch.Watcher
}

func (s *modeState) isReadonly(ctx context.Context) bool {
	s.mu.RLock()
	forced := s.forceRW
	s.mu.RUnlock()
	if forced {
		return false
	}
	if s.watcher == nil {
		return false
	}
	inUse, err := s.watcher.PVCInUse(ctx)
	if err != nil {
		log.Printf("pvcwatch: %v — defaulting to readonly", err)
		return true
	}
	return inUse
}

func (s *modeState) setForceRW(v bool) {
	s.mu.Lock()
	s.forceRW = v
	s.mu.Unlock()
}

func resolveRoot(root string) (string, error) {
	return filepath.Abs(root)
}

// parseFlags parses the agent command-line flags.
func parseFlags(args []string) (root, pvcName, clusterName, uiOverlay string) {
	fs := flag.NewFlagSet("agent", flag.ExitOnError)
	fs.StringVar(&root, "root", "/", "Root directory to serve")
	fs.StringVar(&pvcName, "pvc", "", "PVC claim name to watch for conflicts")
	fs.StringVar(&clusterName, "cluster", "", "Cluster name shown in UI")
	fs.StringVar(&uiOverlay, "ui-overlay", "/config", "Directory of UI files to serve instead of embedded defaults")
	_ = fs.Parse(args)
	return root, pvcName, clusterName, uiOverlay
}

func main() {
	root, pvcName, clusterName, uiOverlay := parseFlags(os.Args[1:])

	var err error
	root, err = resolveRoot(root)
	if err != nil {
		log.Fatalf("resolve root %q: %v", root, err)
	}

	namespace := os.Getenv("POD_NAMESPACE")
	podName := os.Getenv("POD_NAME")
	authToken := os.Getenv("AUTH_TOKEN")

	mode := &modeState{}
	if pvcName != "" {
		w, err := pvcwatch.New(pvcName)
		if err != nil {
			log.Printf("pvcwatch init failed (%v) — running without PVC conflict detection", err)
		} else {
			mode.watcher = w
			if podName == "" {
				podName = w.PodName()
			}
		}
	}

	mux := http.NewServeMux()
	agent.RegisterRoutes(mux, root, func(r *http.Request) bool {
		return mode.isReadonly(r.Context())
	})

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("/api/config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		ro := mode.isReadonly(r.Context())
		mode.mu.RLock()
		forceRW := mode.forceRW
		mode.mu.RUnlock()
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"readonly":  ro,
			"forceRW":   forceRW,
			"pvcWatch":  mode.watcher != nil,
			"cluster":   clusterName,
			"namespace": namespace,
			"pvc":       pvcName,
			"pod":       podName,
			"version":   version(),
		})
	})

	mux.HandleFunc("/api/mode", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			ForceRW bool `json:"forceRW"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
			return
		}
		mode.setForceRW(req.ForceRW)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]bool{"forceRW": req.ForceRW})
	})

	mux.Handle("/", embedui.Handler(uiOverlay))

	// Wrap the entire mux with optional token authentication.
	// When AUTH_TOKEN is set, every request must present a valid
	// Authorization: Bearer <token> header. Standalone (no token)
	// mode remains fully open.
	handler := agent.WithAuth(mux, authToken)

	srv := &http.Server{
		Addr:         ":8081",
		Handler:      handler,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}
	if authToken != "" {
		fmt.Printf("PVC Exporter Agent listening on %s with token authentication\n", srv.Addr)
	} else {
		fmt.Printf("PVC Exporter Agent listening on %s (no authentication)\n", srv.Addr)
	}
	fmt.Printf("  root: %s, pvc: %s, cluster: %s\n", root, pvcName, clusterName)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
