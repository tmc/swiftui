//go:build darwin && arm64

package translation_test

import (
	"fmt"
	"os"
	"runtime"
	"testing"

	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
	"github.com/tmc/swiftui/translation"
)

var mainWork = make(chan func())

func TestMain(m *testing.M) {
	runtime.LockOSThread()
	done := make(chan int, 1)
	go func() { done <- m.Run() }()
	for {
		select {
		case fn := <-mainWork:
			fn()
		case code := <-done:
			os.Exit(code)
		}
	}
}

func runOnMain(t *testing.T, fn func() error) {
	t.Helper()
	errCh := make(chan error, 1)
	mainWork <- func() {
		errCh <- fn()
	}
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}

func TestTranslationPresentation(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		texts := []string{"", "short", "\xff\xff", "手元で検証するための長い文字列\x00ignored"}
		for _, text := range texts {
			s := viewcore.NewScope(lib)
			// Build the legacy constant-true value without mounting it.
			// A mounted presentation may fetch languages or show a prompt.
			_, err := viewcore.MaterializeView(s, translation.Presentation(swiftui.Text("Translation anchor"), text))
			closeErr := s.Close()
			if err != nil {
				return fmt.Errorf("materialize %q: %w", text, err)
			}
			if closeErr != nil {
				return closeErr
			}
		}
		content := swiftui.Text("Translation anchor")
		fitting := func(view swiftui.View) (swiftui.Size, error) {
			host, err := swiftui.NewHost(func() swiftui.Viewable { return view })
			if err != nil {
				return swiftui.Size{}, err
			}
			defer host.Close()
			return host.FittingSize()
		}
		want, err := fitting(content)
		if err != nil {
			return err
		}
		got, err := fitting(translation.DormantPresentationForTest(content, texts[3]))
		if err != nil {
			return err
		}
		if got != want || got.Width <= 0 || got.Height <= 0 {
			return fmt.Errorf("translation anchor fitting size %v, want %v", got, want)
		}
		return nil
	})
}
