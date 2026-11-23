//go:build darwin

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/ebitengine/purego"
)

func TestMain(m *testing.M) {
	addr, err := purego.Dlsym(purego.RTLD_DEFAULT, "pthread_main_np")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var onMain func() int32
	purego.RegisterFunc(&onMain, addr)
	if onMain() == 0 {
		fmt.Fprintln(os.Stderr, "Quick Look startup is not on the AppKit main thread")
		os.Exit(1)
	}
	os.Exit(m.Run())
}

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
