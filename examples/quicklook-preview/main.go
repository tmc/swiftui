//go:build darwin && arm64

// Command quicklook-preview displays file metadata and presents a native
// Quick Look preview using the quicklook overlay package. Without a file
// argument it uses a temporary local text sample.
//
// Usage:
//
//	CGO_ENABLED=0 go run ./examples/quicklook-preview [file]
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/quicklook"
)

const (
	windowWidth  = 780
	windowHeight = 460
)

type document struct {
	path, name, kind, size, modified string
}

func main() {
	ui.Main(func() {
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

	previewPath := ui.NewState("")
	return ui.Run(ui.App{
		StandardMenus: true,
		Windows: []ui.WindowConfig{{
			ID:     "quicklook-preview",
			Title:  "QuickLook Preview",
			Width:  windowWidth,
			Height: windowHeight,
			Render: func() ui.Viewable {
				return buildPreviewView(doc, previewPath)
			},
		}},
	})
}

func openDocument(args []string) (document, func(), error) {
	if len(args) > 1 {
		return document{}, nil, fmt.Errorf("usage: quicklook-preview [file]")
	}
	cleanup := func() {}
	var path string
	if len(args) == 1 {
		path = args[0]
	} else {
		dir, err := os.MkdirTemp("", "quicklook-preview-")
		if err != nil {
			return document{}, nil, err
		}
		path = filepath.Join(dir, "Quick Look sample.txt")
		cleanup = func() {
			_ = os.Remove(path)
			_ = os.Remove(dir)
		}
		const sample = "Quick Look Preview\n\nThis local sample opens in the system Quick Look panel.\nPass a file path to preview your own document.\n"
		if err := os.WriteFile(path, []byte(sample), 0o600); err != nil {
			cleanup()
			return document{}, nil, err
		}
	}
	path, err := filepath.Abs(path)
	if err != nil {
		cleanup()
		return document{}, nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		cleanup()
		return document{}, nil, err
	}
	kind := filepath.Ext(path)
	if kind == "" {
		kind = "File"
		if info.IsDir() {
			kind = "Folder"
		}
	}
	return document{
		path: path, name: info.Name(), kind: kind, size: fmtBytes(info.Size()),
		modified: info.ModTime().Format("2006-01-02 15:04"),
	}, cleanup, nil
}

func fmtBytes(n int64) string {
	if n < 1024 {
		return "1 KB"
	}
	size := float64(n) / 1024
	for _, unit := range []string{"KB", "MB"} {
		if size < 1024 {
			return strconv.FormatFloat(size, 'f', 1, 64) + " " + unit
		}
		size /= 1024
	}
	return strconv.FormatFloat(size, 'f', 1, 64) + " GB"
}

func metadataRow(label, value string) ui.View {
	return ui.HStack(
		ui.Text(label).
			Font(ui.FontSubheadline).
			ForegroundStyleNamed("secondary").
			Frame(ui.FrameOptions{Width: 84, Alignment: ui.AlignLeading}),
		ui.Text(value).
			Font(ui.FontSubheadline).
			FontWeight(ui.WeightMedium).
			LineLimit(1),
		ui.Spacer(),
	).Spacing(10).View
}

func buildPreviewView(doc document, previewPath *ui.State[string]) ui.View {
	active := previewPath.Get() != ""
	statusText := "Panel closed"
	if active {
		statusText = "Previewing " + doc.name
	}

	details := ui.GroupBox("Selection",
		ui.VStack(
			metadataRow("Name", doc.name),
			metadataRow("Type", doc.kind),
			metadataRow("Size", doc.size),
			metadataRow("Modified", doc.modified),
		).Alignment(ui.HorizontalLeading).Spacing(10).Padding(8),
	)

	actions := ui.GroupBox("Preview",
		ui.VStack(
			ui.Text(doc.name).Font(ui.FontTitle2).FontWeight(ui.WeightBold).LineLimit(1),
			ui.Text(doc.path).Font(ui.FontCaption).ForegroundStyleNamed("secondary").LineLimit(2),
			ui.HStack(
				ui.Button("Open Quick Look", func() {
					previewPath.Set(doc.path)
				}),
				ui.Button("Dismiss Preview", func() {
					previewPath.Set("")
				}).Disabled(!active),
				ui.CopyButton("Copy Path", doc.path),
			).Spacing(10),
			ui.Text(statusText).Font(ui.FontCaption).ForegroundStyleNamed("secondary"),
		).Alignment(ui.HorizontalLeading).Spacing(12).Padding(8),
	)

	return ui.VStack(
		ui.Text("File Preview").Font(ui.FontTitle).FontWeight(ui.WeightBold),
		ui.HStack(
			details,
			actions,
		).Alignment(ui.VerticalTop).Spacing(16),
		ui.Spacer(),
	).Alignment(ui.HorizontalLeading).Spacing(18).Padding(24).
		Apply(quicklook.PreviewModifier(previewPath.Binding()))
}
