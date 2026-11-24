package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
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

			err := check("module.zip", zipEntry(t, "nested", compressed.Bytes()), 0)
			if test.want == "" && err != nil ||
				test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)) {
				t.Fatalf("check returned %v, want %q", err, test.want)
			}
		})
	}
}

func TestArchiveIdentification(t *testing.T) {
	macho := []byte{0xcf, 0xfa, 0xed, 0xfe}
	var tarball bytes.Buffer
	w := tar.NewWriter(&tarball)
	if err := w.WriteHeader(&tar.Header{Name: "asset", Mode: 0644, Size: int64(len(macho))}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(macho); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	v7 := tarball.Bytes()
	clear(v7[257:512])
	copy(v7[148:156], "        ")
	var checksum int
	for _, b := range v7[:512] {
		checksum += int(b)
	}
	copy(v7[148:156], fmt.Sprintf("%06o\x00 ", checksum))
	if entry, err := tar.NewReader(bytes.NewReader(v7)).Next(); err != nil || entry.Format != tar.FormatUnknown {
		t.Fatalf("V7 header: %v, %v", entry, err)
	}

	prefixed := append([]byte("ZIP preamble\n"), zipEntry(t, "asset", macho)...)
	if _, err := zip.NewReader(bytes.NewReader(prefixed), int64(len(prefixed))); err != nil {
		t.Fatalf("prefixed ZIP fixture: %v", err)
	}
	var compressed bytes.Buffer
	gzipWriter := gzip.NewWriter(&compressed)
	if _, err := gzipWriter.Write([]byte("not a tar archive")); err != nil {
		t.Fatal(err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	pe := make([]byte, 88)
	copy(pe, "MZ")
	pe[60] = 64
	copy(pe[64:], "PE\x00\x00")

	for _, test := range []struct {
		name string
		body []byte
		want string
	}{
		{"v7", v7, "v7!/asset: native payload"},
		{"prefixed", prefixed, "prefixed!/asset: native payload"},
		{"invalid.tar.gz", compressed.Bytes(), "invalid.tar.gz!/gzip: read tar"},
		{"invalid.tgz", compressed.Bytes(), "invalid.tgz!/gzip: read tar"},
		{"thin", []byte("!<thin>\n"), "thin: native payload"},
		{"pe", pe, "pe: native payload"},
		{"mz-text", []byte("MZ text"), ""},
		{"zip-marker-only", []byte("ordinary data PK\x05\x06"), ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := check("module.zip", zipEntry(t, test.name, test.body), 0)
			if test.want == "" && err != nil ||
				test.want != "" && (err == nil || !strings.Contains(err.Error(), "module.zip!/"+test.want)) {
				t.Fatalf("check returned %v, want %q", err, test.want)
			}
		})
	}
}

func TestSwiftPMManifest(t *testing.T) {
	var archive bytes.Buffer
	z := zip.NewWriter(&archive)
	entry := &zip.FileHeader{Name: "source"}
	entry.SetMode(os.ModeSymlink | 0777)
	w, err := z.CreateHeader(entry)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprint(w, "../bridge/Package.swift"); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name string
		body []byte
		want string
	}{
		{"manifest", zipEntry(t, "bridge/Package.swift", nil), "bridge/Package.swift: SwiftPM manifest"},
		{"versioned", zipEntry(t, "bridge/Package@swift-6.0.swift", nil), "bridge/Package@swift-6.0.swift: SwiftPM manifest"},
		{"nested", zipEntry(t, "nested.zip", zipEntry(t, "Package.swift", nil)), "nested.zip!/Package.swift: SwiftPM manifest"},
		{"link", archive.Bytes(), "source: SwiftPM manifest link"},
		{"probe", zipEntry(t, "probe.swift.txt", nil), ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := check("module.zip", test.body, 0)
			if test.want == "" && err != nil ||
				test.want != "" && (err == nil || err.Error() != "module.zip!/"+test.want) {
				t.Fatalf("check returned %v, want %q", err, test.want)
			}
		})
	}
}

func zipEntry(t *testing.T, name string, body []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	w, err := z.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
