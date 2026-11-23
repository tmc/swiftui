//go:build darwin && arm64

// Command pure-quicklook-preview presents a local file through SwiftUI Quick Look.
package main

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/tmc/swiftui/pure"
)

//go:embed sample.txt
var sample []byte

type document struct {
	path, name, kind, size, modified string
}

func main() {
	pure.Main(func() {
		if err := run(os.Args[1:]); err != nil {
			log.Fatal(err)
		}
	})
}

func run(args []string) error {
	doc, cleanup, err := openDocument(args)
	if err != nil {
		return err
	}
	defer cleanup()
	selection := pure.NewState(doc.path)
	return pure.RunWindow("Quick Look Preview", 800, 520, func() pure.Viewable {
		return previewCard(doc, selection)
	})
}

func previewCard(doc document, selection *pure.State[string]) pure.View {
	metadata := pure.VStack(
		pure.Text("File details").Font(pure.FontHeadline),
		infoRow("Name", doc.name),
		infoRow("Type", doc.kind),
		infoRow("Size", doc.size),
		infoRow("Modified", doc.modified),
	).Alignment(pure.HorizontalLeading).Spacing(10).Padding(20)

	preview := pure.VStack(
		pure.Label(doc.name, "doc.richtext.fill").Font(pure.FontTitle2),
		pure.Text(doc.path).Font(pure.FontCaption),
		pure.Button("Preview", func() { selection.Set(doc.path) }),
	).Spacing(14).Padding(20)
	return pure.HStack(metadata, pure.Divider(), preview).
		Spacing(16).Padding(20).QuickLookPreview(selection.Binding())
}

func infoRow(label, value string) pure.View {
	return pure.HStack(pure.Text(label), pure.Spacer(), pure.Text(value)).
		Spacing(12).View
}

func openDocument(args []string) (document, func(), error) {
	if len(args) > 1 {
		return document{}, nil, fmt.Errorf("usage: pure-quicklook-preview [file]")
	}
	cleanup := func() {}
	var path string
	if len(args) == 1 {
		path = args[0]
	} else {
		dir, err := os.MkdirTemp("", "pure-quicklook-")
		if err != nil {
			return document{}, nil, err
		}
		path = filepath.Join(dir, "Quick Look sample.txt")
		cleanup = func() {
			_ = os.Remove(path)
			_ = os.Remove(dir)
		}
		if err := os.WriteFile(path, sample, 0o600); err != nil {
			cleanup()
			return document{}, nil, err
		}
	}
	doc, err := inspectDocument(path)
	if err != nil {
		cleanup()
		return document{}, nil, err
	}
	return doc, cleanup, nil
}

func inspectDocument(path string) (document, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return document{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return document{}, err
	}
	if !info.Mode().IsRegular() {
		return document{}, fmt.Errorf("%s is not a regular file", path)
	}
	kind := filepath.Ext(path)
	if kind == "" {
		kind = "File"
	}
	return document{
		path: path, name: info.Name(), kind: kind, size: fileSize(info.Size()),
		modified: info.ModTime().Format("2006-01-02 15:04"),
	}, nil
}

func fileSize(n int64) string {
	switch {
	case n < 1<<10:
		return fmt.Sprintf("%d B", n)
	case n < 1<<20:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	case n < 1<<30:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	default:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	}
}
