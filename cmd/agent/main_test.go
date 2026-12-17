package main

import (
	"path/filepath"
	"testing"
)

func TestParseFlagsDefaultRoot(t *testing.T) {
	root, pvc, cluster, overlay := parseFlags(nil)
	if root != "/" {
		t.Fatalf("expected default root %q, got %q", "/", root)
	}
	if pvc != "" || cluster != "" || overlay != "/config" {
		t.Fatalf("unexpected defaults: pvc=%q cluster=%q overlay=%q", pvc, cluster, overlay)
	}
}

func TestParseFlagsExplicitRoot(t *testing.T) {
	root, _, _, _ := parseFlags([]string{"-root", "/data", "-pvc", "demo"})
	if root != "/data" {
		t.Fatalf("expected explicit root %q, got %q", "/data", root)
	}
}

func TestResolveRootReturnsAbsolutePath(t *testing.T) {
	root, err := resolveRoot("./testdata/demo")
	if err != nil {
		t.Fatalf("resolveRoot returned error: %v", err)
	}
	if !filepath.IsAbs(root) {
		t.Fatalf("expected absolute root, got %q", root)
	}
	if filepath.Base(root) != "demo" {
		t.Fatalf("expected root to end with demo, got %q", root)
	}
}
