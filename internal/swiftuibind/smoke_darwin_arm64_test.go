package swiftuibind

import (
	"testing"

	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
)

var (
	importImageOpens   = swiftcall.OpenCount()
	importRuntimeOpens = swiftruntime.OpenCount()
)

func TestLazyOpen(t *testing.T) {
	if images, runtimes := importImageOpens, importRuntimeOpens; images != 0 || runtimes != 0 {
		t.Fatalf("opens before Open: image=%d runtime=%d", images, runtimes)
	}

	lib, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()

	text := lib.Text().NewVerbatim("SwiftUI from Go")
	if text == nil {
		t.Fatalf("NewVerbatim: %v", lib.Err())
	}
	if err := text.Close(); err != nil {
		t.Fatal(err)
	}
	if err := text.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}
