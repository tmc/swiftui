//go:build darwin

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenDocument(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Préview test.txt")
	if err := os.WriteFile(path, []byte("local Quick Look preview"), 0o600); err != nil {
		t.Fatal(err)
	}
	doc, cleanup, err := openDocument([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	cleanup()
	if doc.path != path || doc.name != filepath.Base(path) || doc.kind != ".txt" || doc.size == "" || doc.modified == "" {
		t.Fatalf("unexpected explicit document metadata: %+v", doc)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("cleanup removed explicit document: %v", err)
	}
	if _, _, err := openDocument([]string{path, path}); err == nil {
		t.Fatal("accepted two file paths")
	}
	if _, _, err := openDocument([]string{path + ".missing"}); err == nil {
		t.Fatal("accepted missing file")
	}
}

func TestSampleCleanup(t *testing.T) {
	doc, cleanup, err := openDocument(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if data, err := os.ReadFile(doc.path); err != nil || len(data) == 0 {
		t.Fatalf("could not read generated sample, bytes=%d err=%v", len(data), err)
	}
	cleanup()
	if _, err := os.Stat(filepath.Dir(doc.path)); !os.IsNotExist(err) {
		t.Fatalf("temporary session directory remains: %v", err)
	}
}
