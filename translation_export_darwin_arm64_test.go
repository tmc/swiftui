//go:build darwin && arm64

package swiftui

import "testing"

var DormantTranslationPresentationForTest = func(view Viewable, text string) View {
	return translationPresentation(view, text, false)
}

func TestTranslationCString(t *testing.T) {
	for _, test := range []struct {
		input, want string
	}{
		{"before\x00after", "before"},
		{"\xff\xff", "��"},
		{"\xe2\x82", "�"},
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
