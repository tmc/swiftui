// Command checkpayload checks pure-module release archives for native payloads and SwiftPM manifests.
package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: checkpayload archive ...")
		os.Exit(2)
	}
	for _, name := range os.Args[1:] {
		data, err := os.ReadFile(name)
		if err == nil {
			err = check(name, data, 0)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("%s: no native payloads or SwiftPM manifests\n", name)
	}
}

const maxDepth = 16

func check(name string, data []byte, depth int) error {
	lower := strings.ToLower(name)
	switch {
	case swiftManifest(lower):
		return fmt.Errorf("%s: SwiftPM manifest", name)
	case nativePath(lower) || nativeHeader(data):
		return fmt.Errorf("%s: native payload", name)
	case depth > maxDepth:
		return fmt.Errorf("%s: archive nesting exceeds %d levels", name, maxDepth)
	case strings.HasSuffix(lower, ".zip"):
		return checkZip(name, data, depth)
	case strings.HasSuffix(lower, ".tgz") || strings.HasSuffix(lower, ".gz") ||
		bytes.HasPrefix(data, []byte{0x1f, 0x8b}):
		r, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return fmt.Errorf("%s: open gzip: %w", name, err)
		}
		defer r.Close()
		body, err := io.ReadAll(r)
		if err != nil {
			return fmt.Errorf("%s: read gzip: %w", name, err)
		}
		path := name + "!/gzip"
		if strings.HasSuffix(lower, ".tgz") || strings.HasSuffix(lower, ".tar.gz") {
			return checkTar(path, body, depth+1)
		}
		return check(path, body, depth+1)
	case strings.HasSuffix(lower, ".tar") || tarHeader(data):
		return checkTar(name, data, depth)
	case zipHeader(data):
		return checkZip(name, data, depth)
	case strings.HasSuffix(lower, ".xz"), strings.HasSuffix(lower, ".bz2"),
		strings.HasSuffix(lower, ".7z"), depth == 0:
		return fmt.Errorf("%s: expected a ZIP, tar, or gzip archive", name)
	default:
		return nil
	}
}

func zipHeader(data []byte) bool {
	// A ZIP may have a preamble before the first local file header. Search
	// the same suffix as archive/zip for its end of central directory.
	tail := data[max(0, len(data)-65*1024):]
	if bytes.HasPrefix(data, []byte("PK\x03\x04")) || bytes.HasPrefix(data, []byte("PK\x05\x06")) {
		return true
	}
	if !bytes.Contains(tail, []byte("PK\x05\x06")) {
		return false
	}
	archive, _ := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	return archive != nil
}

func tarHeader(data []byte) bool {
	if len(data) < 512 {
		return false
	}
	if string(data[257:262]) == "ustar" {
		return true
	}
	// V7 tar predates the ustar marker. archive/tar validates the header
	// checksum before recognizing this format.
	_, err := tar.NewReader(bytes.NewReader(data)).Next()
	return err == nil
}

func checkZip(name string, data []byte, depth int) error {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("%s: open zip: %w", name, err)
	}
	for _, entry := range archive.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		path := name + "!/" + entry.Name
		r, err := entry.Open()
		if err != nil {
			return fmt.Errorf("%s: open entry: %w", path, err)
		}
		body, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			return fmt.Errorf("%s: read entry: %w", path, err)
		}
		if entry.Mode()&os.ModeSymlink != 0 {
			if err := checkLink(path, string(body)); err != nil {
				return err
			}
		}
		if err := check(path, body, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func checkTar(name string, data []byte, depth int) error {
	if depth > maxDepth {
		return fmt.Errorf("%s: archive nesting exceeds %d levels", name, maxDepth)
	}
	if len(data) < 512 {
		return fmt.Errorf("%s: read tar: %w", name, io.ErrUnexpectedEOF)
	}
	r := tar.NewReader(bytes.NewReader(data))
	for {
		entry, err := r.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%s: read tar: %w", name, err)
		}
		path := name + "!/" + entry.Name
		if entry.Typeflag == tar.TypeSymlink || entry.Typeflag == tar.TypeLink {
			if err := checkLink(path, entry.Linkname); err != nil {
				return err
			}
			continue
		}
		if entry.Typeflag != tar.TypeReg {
			continue
		}
		body, err := io.ReadAll(r)
		if err != nil {
			return fmt.Errorf("%s: read entry: %w", path, err)
		}
		if err := check(path, body, depth+1); err != nil {
			return err
		}
	}
}

func checkLink(path, target string) error {
	name, target := strings.ToLower(path), strings.ToLower(target)
	switch {
	case swiftManifest(name) || swiftManifest(target):
		return fmt.Errorf("%s: SwiftPM manifest link", path)
	case nativePath(name) || nativePath(target):
		return fmt.Errorf("%s: native payload link", path)
	}
	return nil
}

func swiftManifest(name string) bool {
	base := name[strings.LastIndexByte(name, '/')+1:]
	return base == "package.swift" ||
		strings.HasPrefix(base, "package@swift-") && strings.HasSuffix(base, ".swift")
}

func nativePath(name string) bool {
	for _, suffix := range []string{".dylib", ".o", ".a", ".so", ".dll", ".bundle"} {
		if strings.HasSuffix(name, suffix) {
			return true
		}
	}
	base := name[strings.LastIndexByte(name, '/')+1:]
	return strings.Contains(base, ".so.") || strings.Contains(name, ".xcframework/")
}

func nativeHeader(data []byte) bool {
	if bytes.HasPrefix(data, []byte("!<arch>\n")) || bytes.HasPrefix(data, []byte("!<thin>\n")) ||
		bytes.HasPrefix(data, []byte("\x7fELF")) {
		return true
	}
	if len(data) >= 64 && bytes.HasPrefix(data, []byte("MZ")) {
		offset := uint64(binary.LittleEndian.Uint32(data[60:64]))
		if offset >= 64 && offset <= uint64(len(data)-4) && string(data[offset:offset+4]) == "PE\x00\x00" {
			return true
		}
	}
	if len(data) < 4 {
		return false
	}
	switch binary.BigEndian.Uint32(data) {
	case 0xfeedface, 0xfeedfacf, 0xcefaedfe, 0xcffaedfe, 0xcafebabf, 0xbfbafeca, 0xbebafeca:
		return true
	case 0xcafebabe:
		// Java class files share this signature. The next word in a
		// universal Mach-O is a small architecture count.
		if len(data) >= 8 {
			count := binary.BigEndian.Uint32(data[4:])
			return count >= 1 && count <= 64
		}
	}
	return false
}
