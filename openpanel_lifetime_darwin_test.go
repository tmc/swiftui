//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	pure "github.com/tmc/swiftui"
)

func TestFilePanelPathsSurviveAutorelease(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	paths := []string{filepath.Join(dir, "résumé.txt"), filepath.Join(dir, "line\nbreak.txt")}
	for i, path := range paths {
		if err := os.WriteFile(path, []byte{byte('A' + i)}, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	runOnMain(t, func() error {
		got, err := pure.ExerciseFilePanelPathLifetime(paths)
		if err != nil {
			return err
		}
		runtime.GC()
		if len(got) != len(paths) {
			return fmt.Errorf("native URL paths = %q, want %d", got, len(paths))
		}
		for i, path := range got {
			if filepath.Dir(path) != dir {
				return fmt.Errorf("native URL escaped temporary directory: %q", path)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if len(data) != 1 || data[0] != byte('A'+i) {
				return fmt.Errorf("post-pool read %q = %q", path, data)
			}
		}
		return nil
	})
}
