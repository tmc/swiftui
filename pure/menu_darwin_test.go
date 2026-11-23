//go:build darwin && arm64

package pure_test

import (
	"strings"
	"testing"

	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftui/pure"
)

func TestAppCommandsValidateBeforeOpening(t *testing.T) {
	before := swiftcall.OpenCount()
	app := pure.App{
		Windows: []pure.WindowConfig{{Root: pure.Text("unused")}},
		Commands: []pure.CommandGroup{{Title: "Tools", Items: []pure.CommandItem{{
			Title: "submenu", Children: []pure.CommandItem{{Title: "invalid", ShortcutKey: "\x00"}},
		}}}},
	}
	if err := pure.Run(app); err == nil || !strings.Contains(err.Error(), "contains NUL") {
		t.Fatalf("Run with invalid command = %v", err)
	}
	if got := swiftcall.OpenCount(); got != before {
		t.Fatalf("invalid app opened %d Swift images", got-before)
	}
}

func TestAppCommandMenus(t *testing.T) {
	runOnMain(t, pure.ExerciseCommandMenus)
}
