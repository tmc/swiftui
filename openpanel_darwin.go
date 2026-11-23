package swiftui

import (
	"fmt"
	"github.com/ebitengine/purego/objc"
)

func openFilePanel(opts OpenPanelOptions) (paths []string, accepted bool, err error) {
	err = runFilePanel(func() error {
		panel := newOpenPanel(opts)
		if panel == 0 {
			return fmt.Errorf("swiftui: create open panel")
		}
		ok, err := panelAccepted(panel)
		if err != nil || !ok {
			return err
		}
		paths = panelPaths(panel.Send(objc.RegisterName("URLs")))
		if len(paths) == 0 {
			return fmt.Errorf("swiftui: open panel returned no file paths")
		}
		accepted = true
		return nil
	})
	return
}

func saveFilePanel(opts SavePanelOptions) (path string, accepted bool, err error) {
	err = runFilePanel(func() error {
		panel := newSavePanel(opts)
		if panel == 0 {
			return fmt.Errorf("swiftui: create save panel")
		}
		ok, err := panelAccepted(panel)
		if err != nil || !ok {
			return err
		}
		path = panelURLPath(panel.Send(objc.RegisterName("URL")))
		if path == "" {
			return fmt.Errorf("swiftui: save panel returned no file path")
		}
		accepted = true
		return nil
	})
	return
}

func runFilePanel(run func() error) error {
	if err := loadAppKit(); err != nil {
		return err
	}
	return onAppKitMain(func() error {
		sel := objc.RegisterName
		pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("new"))
		defer pool.Send(sel("drain"))
		if objc.ID(objc.GetClass("NSApplication")).Send(sel("sharedApplication")) == 0 {
			return fmt.Errorf("swiftui: get AppKit application for file panel")
		}
		return run()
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
	if directory = appKitCString(directory); directory != "" {
		url := objc.ID(objc.GetClass("NSURL")).Send(objc.RegisterName("fileURLWithPath:"), appKitString(directory))
		panel.Send(objc.RegisterName("setDirectoryURL:"), url)
	}
}

func setPanelString(panel objc.ID, selector, value string) {
	if value = appKitCString(value); value != "" {
		panel.Send(objc.RegisterName(selector), appKitString(value))
	}
}

func panelAccepted(panel objc.ID) (bool, error) {
	switch code := objc.Send[int](panel, objc.RegisterName("runModal")); code {
	case 0: // NSModalResponseCancel
		return false, nil
	case 1: // NSModalResponseOK
		return true, nil
	default:
		return false, fmt.Errorf("swiftui: unexpected file panel response %d", code)
	}
}

func panelPaths(urls objc.ID) []string {
	n := objc.Send[uint](urls, objc.RegisterName("count"))
	var paths []string
	for i := range n {
		if path := panelURLPath(urls.Send(objc.RegisterName("objectAtIndex:"), i)); path != "" {
			paths = append(paths, path)
		}
	}
	return paths
}

func panelURLPath(url objc.ID) string {
	if url == 0 || !objc.Send[bool](url, objc.RegisterName("isFileURL")) {
		return ""
	}
	path := url.Send(objc.RegisterName("path"))
	return objc.Send[string](path, objc.RegisterName("UTF8String"))
}
