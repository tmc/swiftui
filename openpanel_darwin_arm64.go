//go:build darwin && arm64

package swiftui

import (
	"strings"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// OpenPanelOptions configures OpenPanel. When neither CanChoose field is
// set, the panel selects files.
type OpenPanelOptions struct {
	Title                string
	Message              string
	Prompt               string
	Directory            string
	AllowsMultiple       bool
	CanChooseFiles       bool
	CanChooseDirectories bool
}

// SavePanelOptions configures SavePanel.
type SavePanelOptions struct {
	Title     string
	Message   string
	Prompt    string
	Directory string
	Name      string
}

// OpenPanel presents a modal file picker and returns the selected paths.
// Call it on the macOS main thread or while Run or RunWindow is running.
// On user cancellation it returns nil, false, nil.
func OpenPanel(opts OpenPanelOptions) ([]string, bool, error) {
	var paths []string
	err := runFilePanel(func() {
		panel := newOpenPanel(opts)
		if panel != 0 && panelAccepted(panel) {
			paths = panelPaths(objc.Send[objc.ID](panel, objc.RegisterName("URLs")))
		}
	})
	if err != nil {
		return nil, false, err
	}
	return paths, len(paths) != 0, nil
}

// SavePanel presents a modal save-location picker and returns the selected
// path. Call it on the macOS main thread or while Run or RunWindow is running.
// On user cancellation it returns "", false, nil.
func SavePanel(opts SavePanelOptions) (string, bool, error) {
	var path string
	err := runFilePanel(func() {
		panel := newSavePanel(opts)
		if panel != 0 && panelAccepted(panel) {
			path = panelURLPath(objc.Send[objc.ID](panel, objc.RegisterName("URL")))
		}
	})
	if err != nil {
		return "", false, err
	}
	return path, path != "", nil
}

// Keep the system image available for AppKit classes and callbacks for the
// process lifetime. Opening it is lazy so importing pure does not load AppKit.
var loadPanelAppKit = sync.OnceValue(func() error {
	_, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	return err
})

func runFilePanel(run func()) error {
	if err := loadPanelAppKit(); err != nil {
		return err
	}
	return runOnAppMain(func() {
		pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
		defer pool.Send(objc.RegisterName("drain"))
		if sharedApplication() != 0 {
			run()
		}
	})
}

func newOpenPanel(opts OpenPanelOptions) objc.ID {
	panel := objc.ID(objc.GetClass("NSOpenPanel")).Send(objc.RegisterName("openPanel"))
	setPanelOptions(panel, opts.Title, opts.Message, opts.Prompt, opts.Directory)
	panel.Send(objc.RegisterName("setAllowsMultipleSelection:"), opts.AllowsMultiple)
	panel.Send(objc.RegisterName("setCanChooseFiles:"), opts.CanChooseFiles || !opts.CanChooseDirectories)
	panel.Send(objc.RegisterName("setCanChooseDirectories:"), opts.CanChooseDirectories)
	return panel
}

func newSavePanel(opts SavePanelOptions) objc.ID {
	panel := objc.ID(objc.GetClass("NSSavePanel")).Send(objc.RegisterName("savePanel"))
	setPanelOptions(panel, opts.Title, opts.Message, opts.Prompt, opts.Directory)
	setPanelString(panel, "setNameFieldStringValue:", opts.Name)
	return panel
}

func setPanelOptions(panel objc.ID, title, message, prompt, directory string) {
	setPanelString(panel, "setTitle:", title)
	setPanelString(panel, "setMessage:", message)
	setPanelString(panel, "setPrompt:", prompt)
	if directory != "" && strings.IndexByte(directory, 0) < 0 {
		url := objc.ID(objc.GetClass("NSURL")).Send(objc.RegisterName("fileURLWithPath:isDirectory:"), panelString(directory), true)
		panel.Send(objc.RegisterName("setDirectoryURL:"), url)
	}
}

func setPanelString(panel objc.ID, selector, value string) {
	if value != "" && strings.IndexByte(value, 0) < 0 {
		panel.Send(objc.RegisterName(selector), panelString(value))
	}
}

func panelString(value string) objc.ID {
	return objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), value)
}

func panelAccepted(panel objc.ID) bool {
	const modalResponseOK = 1
	return objc.Send[int](panel, objc.RegisterName("runModal")) == modalResponseOK
}

func panelPaths(urls objc.ID) []string {
	n := objc.Send[uint](urls, objc.RegisterName("count"))
	var paths []string
	for i := range n {
		if path := panelURLPath(objc.Send[objc.ID](urls, objc.RegisterName("objectAtIndex:"), i)); path != "" {
			paths = append(paths, path)
		}
	}
	return paths
}

func panelURLPath(url objc.ID) string {
	if url == 0 || !objc.Send[bool](url, objc.RegisterName("isFileURL")) {
		return ""
	}
	path := objc.Send[objc.ID](url, objc.RegisterName("path"))
	return objc.Send[string](path, objc.RegisterName("UTF8String"))
}
