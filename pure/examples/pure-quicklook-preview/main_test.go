//go:build darwin && arm64

package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBundledSample(t *testing.T) {
	doc, cleanup, err := openDocument(nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	got, err := os.ReadFile(doc.path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, sample) || doc.name != "Quick Look sample.txt" || doc.kind != ".txt" {
		t.Fatalf("bundled document = %+v, contents match = %v", doc, bytes.Equal(got, sample))
	}
	if doc.size == "" || doc.modified == "" {
		t.Fatalf("missing metadata: %+v", doc)
	}
	cleanup()
	if _, err := os.Stat(filepath.Dir(doc.path)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("temp directory after cleanup: %v", err)
	}
}

func TestCustomDocument(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mode résumé.txt")
	data := []byte("document with a Unicode filename")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	modified := time.Date(2026, 1, 12, 10, 25, 0, 0, time.Local)
	if err := os.Chtimes(path, modified, modified); err != nil {
		t.Fatal(err)
	}
	doc, cleanup, err := openDocument([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	cleanup()
	if doc.path != path || doc.name != filepath.Base(path) || doc.kind != ".txt" ||
		doc.size != "32 B" || doc.modified != "2026-01-12 10:25" {
		t.Fatalf("unexpected metadata: %+v", doc)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, data) {
		t.Fatalf("source after cleanup: contents %q, error %v", got, err)
	}
	if _, _, err := openDocument([]string{path + ".missing"}); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing document error: %v", err)
	}
}
