//go:build darwin && arm64

package swiftui

import (
	"strings"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui/internal/appkitbind"
)

const pasteboardTypeUTF8String = "public.utf8-plain-text"

// CopyButton returns a [Button] that writes text to the general pasteboard as
// UTF-8 plain text when tapped. Copying is best-effort: if AppKit cannot be
// loaded or the general pasteboard is unavailable or rejects the write, tapping
// the button is a no-op. Any NUL byte truncates text before writing.
func CopyButton(label, text string) View {
	return Button(label, func() {
		copyPasteboardString(text)
	})
}

// PasteButton returns a [Button] that reads UTF-8 plain text from the general
// pasteboard and passes it to onPaste when tapped. Pasting is best-effort: if
// AppKit cannot be loaded, the general pasteboard holds no plain text, or
// onPaste is nil, tapping the button is a no-op.
func PasteButton(label string, onPaste func(string)) View {
	return Button(label, func() {
		if onPaste == nil {
			return
		}
		if text, ok := readPasteboardString(); ok {
			onPaste(text)
		}
	})
}

func copyPasteboardString(text string) {
	if err := loadPanelAppKit(); err != nil {
		return
	}
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer pool.Send(objc.RegisterName("drain"))
	board := appkitbind.GeneralPasteboard()
	if board == 0 {
		return
	}
	clean, _, _ := strings.Cut(text, "\x00")
	appkitbind.ClearPasteboard(board)
	appkitbind.SetPasteboardString(board, panelString(clean), panelString(pasteboardTypeUTF8String))
}

func readPasteboardString() (string, bool) {
	if err := loadPanelAppKit(); err != nil {
		return "", false
	}
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer pool.Send(objc.RegisterName("drain"))
	board := appkitbind.GeneralPasteboard()
	if board == 0 {
		return "", false
	}
	str := appkitbind.PasteboardString(board, panelString(pasteboardTypeUTF8String))
	if str == 0 {
		return "", false
	}
	return objc.Send[string](str, objc.RegisterName("UTF8String")), true
}
