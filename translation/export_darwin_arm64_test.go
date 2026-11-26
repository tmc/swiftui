//go:build darwin && arm64

package translation

import (
	"testing"

	"github.com/tmc/swiftui"
)

var DormantPresentationForTest = func(view swiftui.Viewable, text string) swiftui.View {
	return translationPresentation(view, text, false)
}

func TestTranslationCString(t *testing.T) {
	for _, test := range []struct {
		input, want string
	}{
		{"before\x00after", "before"},
		{"\xff\xff", "\uFFFD\uFFFD"},
		{"\xe2\x82", "\uFFFD"},
	} {
		value, err := translationCString(test.input)
		if err != nil {
			t.Fatal(err)
		}
		got, err := value.GoString()
		value.Release()
		if err != nil || got != test.want {
			t.Errorf("Swift String(cString: %q) = %q, %v; want %q", test.input, got, err, test.want)
		}
	}
}
