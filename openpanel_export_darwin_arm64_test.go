//go:build darwin && arm64

package swiftui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"
)

func ExerciseFilePanelOptions(dir string) error {
	var result error
	err := runFilePanel(func() { result = checkFilePanelOptions(dir) })
	if err != nil {
		return err
	}
	return result
}

func checkFilePanelOptions(dir string) error {
	text := func(panel objc.ID, selector string) string {
		value := panel.Send(objc.RegisterName(selector))
		return objc.Send[string](value, objc.RegisterName("UTF8String"))
	}

	open := newOpenPanel(OpenPanelOptions{
		Title: "Choose résumé", Message: "Choose directories", Prompt: "Select",
		Directory: dir, AllowsMultiple: true, CanChooseDirectories: true,
	})
	if text(open, "title") != "Choose résumé" || text(open, "message") != "Choose directories" || text(open, "prompt") != "Select" {
		return fmt.Errorf("native OpenPanel label or message mismatch")
	}
	if !objc.Send[bool](open, objc.RegisterName("allowsMultipleSelection")) ||
		!objc.Send[bool](open, objc.RegisterName("canChooseDirectories")) ||
		objc.Send[bool](open, objc.RegisterName("canChooseFiles")) {
		return fmt.Errorf("native OpenPanel selection flags mismatch")
	}
	if got := panelURLPath(open.Send(objc.RegisterName("directoryURL"))); got != dir {
		return fmt.Errorf("native OpenPanel directory = %q, want %q", got, dir)
	}
	open = newOpenPanel(OpenPanelOptions{})
	if !objc.Send[bool](open, objc.RegisterName("canChooseFiles")) || objc.Send[bool](open, objc.RegisterName("canChooseDirectories")) {
		return fmt.Errorf("default OpenPanel must choose files only")
	}

	save := newSavePanel(SavePanelOptions{
		Title: "Save résumé", Message: "Choose destination", Prompt: "Write",
		Directory: dir, Name: "résumé.txt",
	})
	if text(save, "title") != "Save résumé" || text(save, "message") != "Choose destination" ||
		text(save, "prompt") != "Write" || text(save, "nameFieldStringValue") != "résumé.txt" {
		return fmt.Errorf("native SavePanel labels or name mismatch")
	}
	if got := panelURLPath(save.Send(objc.RegisterName("directoryURL"))); got != dir {
		return fmt.Errorf("native SavePanel directory = %q, want %q", got, dir)
	}

	want := []string{filepath.Join(dir, "résumé"), filepath.Join(dir, "line\nbreak")}
	urls := objc.ID(objc.GetClass("NSMutableArray")).Send(objc.RegisterName("array"))
	for _, path := range want {
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			return err
		}
		url := objc.ID(objc.GetClass("NSURL")).Send(objc.RegisterName("fileURLWithPath:"), panelString(path))
		urls.Send(objc.RegisterName("addObject:"), url)
	}
	got := panelPaths(urls)
	if len(got) != len(want) || got[1] != want[1] {
		return fmt.Errorf("native URL paths = %q, want %q", got, want)
	}
	// NSURL may decompose Unicode characters. Both spellings must address
	// the same filesystem entry.
	a, err := os.Stat(got[0])
	if err != nil {
		return err
	}
	b, err := os.Stat(want[0])
	if err != nil {
		return err
	}
	if !os.SameFile(a, b) {
		return fmt.Errorf("native URL path %q addresses a different file than %q", got[0], want[0])
	}
	return nil
}

func ExerciseFilePanelModal(dir string) error {
	var result error
	err := runFilePanel(func() { result = checkFilePanelModal(dir) })
	if err != nil {
		return err
	}
	return result
}

func checkFilePanelModal(dir string) error {
	objc.Send[bool](sharedApplication(), objc.RegisterName("setActivationPolicy:"), int(1))
	sharedApplication().Send(objc.RegisterName("finishLaunching"))
	open := newOpenPanel(OpenPanelOptions{Directory: dir})
	if cancelModalPanel(open) {
		return fmt.Errorf("cancelled native OpenPanel reported approval")
	}
	save := newSavePanel(SavePanelOptions{Directory: dir, Name: "new file.txt"})
	if cancelModalPanel(save) {
		return fmt.Errorf("cancelled native SavePanel reported approval")
	}
	return nil
}

func cancelModalPanel(panel objc.ID) bool {
	mode := objc.ID(objc.GetClass("NSArray")).Send(objc.RegisterName("arrayWithObject:"), panelString("NSModalPanelRunLoopMode"))
	panel.Send(objc.RegisterName("performSelector:withObject:afterDelay:inModes:"),
		objc.RegisterName("cancel:"), objc.ID(0), 0.5, mode)
	defer objc.ID(objc.GetClass("NSObject")).Send(objc.RegisterName("cancelPreviousPerformRequestsWithTarget:"), panel)
	return panelAccepted(panel)
}

func ExerciseFilePanelDispatch() error {
	start := make(chan struct{})
	done := make(chan struct{})
	defer close(done)
	result := make(chan error, 1)
	go func() {
		select {
		case <-start:
		case <-done:
			return
		}
		var panelErr error
		err := runFilePanel(func() {
			defer stopApplicationLoop()
			if !onAppMainThread() {
				panelErr = fmt.Errorf("background panel executed away from main thread")
				return
			}
			if cancelModalPanel(newOpenPanel(OpenPanelOptions{})) {
				panelErr = fmt.Errorf("cancelled off-main OpenPanel reported approval")
			}
		})
		if err != nil {
			_, stopErr := queueAppTask(stopApplicationLoop)
			err = errors.Join(err, stopErr)
		}
		result <- errors.Join(err, panelErr)
	}()
	var posted sync.Once
	var queueErr error
	err := RunWindow("Panel dispatch test", 300, 120, func() Viewable {
		posted.Do(func() { _, queueErr = queueAppTask(func() { close(start) }) })
		return Text("Panel dispatch")
	})
	if err != nil || queueErr != nil {
		return errors.Join(err, queueErr)
	}
	select {
	case err := <-result:
		return err
	case <-time.After(3 * time.Second):
		return fmt.Errorf("off-main panel did not return")
	}
}

// ExerciseFilePanelPathLifetime copies native URL paths with the same
// conversion and autorelease scope used by OpenPanel.
func ExerciseFilePanelPathLifetime(paths []string) ([]string, error) {
	var result []string
	err := runFilePanel(func() {
		urls := objc.ID(objc.GetClass("NSMutableArray")).Send(objc.RegisterName("array"))
		for _, path := range paths {
			url := objc.ID(objc.GetClass("NSURL")).Send(objc.RegisterName("fileURLWithPath:"), panelString(path))
			urls.Send(objc.RegisterName("addObject:"), url)
		}
		result = panelPaths(urls)
	})
	return result, err
}
