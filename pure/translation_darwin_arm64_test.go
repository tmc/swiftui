//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"testing"

	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestTranslationPresentation(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftui.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		texts := []string{"", "short", "\xff\xff", "手元で検証するための長い文字列\x00ignored"}
		for _, text := range texts {
			s := ui.NewScope(lib)
			// Build the legacy constant-true value without mounting it.
			// A mounted presentation may fetch languages or show a prompt.
			_, err := ui.TranslationPresentation(ui.Text("Translation anchor"), text).Materialize(s)
			closeErr := s.Close()
			if err != nil {
				return fmt.Errorf("materialize %q: %w", text, err)
			}
			if closeErr != nil {
				return closeErr
			}
		}
		content := ui.Text("Translation anchor")
		fitting := func(view ui.View) (swiftui.CGSize, error) {
			host, err := ui.NewHost(lib, func() ui.Viewable { return view })
			if err != nil {
				return swiftui.CGSize{}, err
			}
			defer host.Close()
			return host.FittingSize()
		}
		want, err := fitting(content)
		if err != nil {
			return err
		}
		got, err := fitting(ui.DormantTranslationPresentationForTest(content, texts[3]))
		if err != nil {
			return err
		}
		if got != want || got.Width <= 0 || got.Height <= 0 {
			return fmt.Errorf("translation anchor fitting size %v, want %v", got, want)
		}
		return nil
	})
}
