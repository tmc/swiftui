//go:build darwin

package native

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

var mainWork = make(chan func())

func TestMain(m *testing.M) {
	runtime.LockOSThread()
	done := make(chan int, 1)
	go func() { done <- m.Run() }()
	for {
		select {
		case work := <-mainWork:
			work()
		case status := <-done:
			os.Exit(status)
		}
	}
}

func TestPreviewOwnership(t *testing.T) {
	if err := (*Preview)(nil).Close(); err != nil {
		t.Fatalf("off-main (*Preview)(nil).Close() = %v, want nil", err)
	}
	if err := (&Preview{}).Close(); err != nil {
		t.Fatalf("off-main (&Preview{}).Close() = %v, want nil", err)
	}
	path := filepath.Join(t.TempDir(), "Quick Look fixture café.txt")
	if err := os.WriteFile(path, []byte("Quick Look ownership fixture\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if p, err := Open(path); p != nil || !errors.Is(err, ErrMainThread) {
		t.Fatalf("off-main Open = %v, %v", p, err)
	}
	result := make(chan error, 1)
	mainWork <- func() { result <- verifyPreview(path) }
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}

func verifyPreview(path string) error {
	if err := loadQuickLook(); err != nil {
		return err
	}
	pool := class("NSAutoreleasePool").Send(sel("new"))
	defer func() {
		if pool != 0 {
			pool.Send(sel("drain"))
		}
	}()
	if p, err := Open(path + ".missing"); p != nil || !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("missing preview = %v, %v", p, err)
	}
	preview, err := Open(path)
	if err != nil {
		return err
	}
	defer preview.Close()
	var initWeak func(*objc.ID, objc.ID) objc.ID
	var weakRetained func(*objc.ID) objc.ID
	var destroyWeak func(*objc.ID)
	purego.RegisterLibFunc(&initWeak, purego.RTLD_DEFAULT, "objc_initWeak")
	purego.RegisterLibFunc(&weakRetained, purego.RTLD_DEFAULT, "objc_loadWeakRetained")
	purego.RegisterLibFunc(&destroyWeak, purego.RTLD_DEFAULT, "objc_destroyWeak")
	var weak objc.ID
	var pin runtime.Pinner
	pin.Pin(&weak)
	defer pin.Unpin()
	wantFile, err := os.Stat(path)
	if err != nil {
		return err
	}
	var view, item objc.ID
	if err := preview.WithNSView(func(id objc.ID) error {
		if !objc.Send[bool](id, sel("isKindOfClass:"), objc.GetClass("QLPreviewView")) {
			return fmt.Errorf("preview does not borrow a QLPreviewView")
		}
		if err := preview.Close(); !errors.Is(err, ErrInUse) {
			return fmt.Errorf("close while borrowed = %v", err)
		}
		view, item = id, id.Send(sel("previewItem"))
		actual := objc.Send[string](item.Send(sel("path")), sel("UTF8String"))
		if shown, err := os.Stat(actual); err != nil || !os.SameFile(shown, wantFile) {
			return fmt.Errorf("preview URL path = %q, want file %q", actual, path)
		}
		initWeak(&weak, id)
		return nil
	}); err != nil {
		return err
	}
	defer destroyWeak(&weak)
	for _, check := range []struct {
		active bool
		item   objc.ID
	}{{false, 0}, {true, item}} {
		if err := preview.SetActive(check.active); err != nil {
			return err
		}
		if err := preview.WithNSView(func(id objc.ID) error {
			if actual := id.Send(sel("previewItem")); actual != check.item {
				return fmt.Errorf("active=%t: native item = %#x, want %#x", check.active, actual, check.item)
			}
			return nil
		}); err != nil {
			return err
		}
	}
	current := weakRetained(&weak)
	current.Send(sel("release"))
	if current != view {
		return fmt.Errorf("live preview weak identity = %#x, want %#x", current, view)
	}
	container := class("NSView").Send(sel("new"))
	defer func() { container.Send(sel("release")) }()
	if err := preview.WithNSView(func(id objc.ID) error {
		container.Send(sel("addSubview:"), id)
		return nil
	}); err != nil {
		return err
	}
	alias := *preview
	if err := preview.Close(); err != nil {
		return err
	}
	if err := alias.SetActive(true); !errors.Is(err, ErrClosed) {
		return fmt.Errorf("reactivate closed alias = %v", err)
	}
	if err := alias.Close(); err != nil {
		return err
	}
	attached := weakRetained(&weak)
	itemAfterClose := attached.Send(sel("previewItem"))
	attached.Send(sel("release"))
	if attached != view || itemAfterClose != 0 {
		return fmt.Errorf("container-owned preview after close = (%#x, %#x), want (%#x, nil)", attached, itemAfterClose, view)
	}
	container.Send(sel("release"))
	container = 0
	pool.Send(sel("drain"))
	pool = 0
	if retained := weakRetained(&weak); retained != 0 {
		retained.Send(sel("release"))
		return fmt.Errorf("Quick Look view survived closing its owner")
	}
	return nil
}
