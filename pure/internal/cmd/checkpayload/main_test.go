package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"strings"
	"testing"
)

func TestNestedPayload(t *testing.T) {
	for _, test := range []struct {
		name string
		body []byte
		want string
	}{
		{"source", []byte("package demo\n"), ""},
		{"Mach-O", []byte{0xcf, 0xfa, 0xed, 0xfe}, "module.zip!/nested!/gzip!/asset: native payload"},
		{"Java", []byte{0xca, 0xfe, 0xba, 0xbe, 0, 0, 0, 65}, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			var compressed bytes.Buffer
			gz := gzip.NewWriter(&compressed)
			tarball := tar.NewWriter(gz)
			if err := tarball.WriteHeader(&tar.Header{Name: "asset", Mode: 0644, Size: int64(len(test.body))}); err != nil {
				t.Fatal(err)
			}
			if _, err := tarball.Write(test.body); err != nil {
				t.Fatal(err)
			}
			if err := tarball.Close(); err != nil {
				t.Fatal(err)
			}
			if err := gz.Close(); err != nil {
				t.Fatal(err)
			}

			var zipped bytes.Buffer
			z := zip.NewWriter(&zipped)
			w, err := z.Create("nested")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write(compressed.Bytes()); err != nil {
				t.Fatal(err)
			}
			if err := z.Close(); err != nil {
				t.Fatal(err)
			}

			err = check("module.zip", zipped.Bytes(), 0)
			if test.want == "" && err != nil ||
				test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)) {
				t.Fatalf("check returned %v, want %q", err, test.want)
			}
		})
	}
}
