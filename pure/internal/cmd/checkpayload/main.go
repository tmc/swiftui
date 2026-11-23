// Command checkpayload checks pure-module release archives for native payloads.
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
		fmt.Printf("%s: no native payloads\n", name)
	}
}

func check(name string, data []byte, depth int) error {
	lower := strings.ToLower(name)
	switch {
	case nativePath(lower) || nativeHeader(data):
		return fmt.Errorf("%s: native payload", name)
	case depth > 16:
		return fmt.Errorf("%s: archive nesting exceeds 16 levels", name)
	case strings.HasSuffix(lower, ".zip") || bytes.HasPrefix(data, []byte("PK\x03\x04")) ||
		bytes.HasPrefix(data, []byte("PK\x05\x06")):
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
		return check(name+"!/gzip", body, depth+1)
	case strings.HasSuffix(lower, ".tar") || len(data) >= 262 && string(data[257:262]) == "ustar":
		return checkTar(name, data, depth)
	case strings.HasSuffix(lower, ".xz"), strings.HasSuffix(lower, ".bz2"),
		strings.HasSuffix(lower, ".7z"), depth == 0:
		return fmt.Errorf("%s: expected a ZIP, tar, or gzip archive", name)
	default:
		return nil
	}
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
		if entry.Mode()&os.ModeSymlink != 0 && nativePath(strings.ToLower(string(body))) {
			return fmt.Errorf("%s: native payload link", path)
		}
		if err := check(path, body, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func checkTar(name string, data []byte, depth int) error {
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
			if nativePath(strings.ToLower(path)) || nativePath(strings.ToLower(entry.Linkname)) {
				return fmt.Errorf("%s: native payload link", path)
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
	if bytes.HasPrefix(data, []byte("!<arch>\n")) || bytes.HasPrefix(data, []byte("\x7fELF")) {
		return true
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
