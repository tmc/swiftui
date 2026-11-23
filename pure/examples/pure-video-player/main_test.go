//go:build darwin && arm64

package main

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestParseSource(t *testing.T) {
	file := filepath.Join(t.TempDir(), "clip résumé.mp4")
	if err := os.WriteFile(file, []byte("source-path fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, arg := range []string{file, (&url.URL{Scheme: "file", Path: file}).String()} {
		src, err := parseSource([]string{arg})
		if err != nil || !src.local || src.name != filepath.Base(file) || src.address != file {
			t.Fatalf("parseSource(%q) = %+v, %v", arg, src, err)
		}
	}
	src, err := parseSource(nil)
	if err != nil || src.local || src.name != "master.m3u8" || src.address != defaultSource {
		t.Fatalf("default source = %+v, %v", src, err)
	}
	if _, err := parseSource([]string{file + ".missing"}); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing file error = %v", err)
	}
}
