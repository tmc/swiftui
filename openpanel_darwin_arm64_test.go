//go:build darwin && arm64

package swiftui_test

import (
	"path/filepath"
	"testing"

	pure "github.com/tmc/swiftui"
)

func TestFilePanelOptionsAndPaths(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	runOnMain(t, func() error { return pure.ExerciseFilePanelOptions(dir) })
}

func TestFilePanelModalResponses(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	runOnMain(t, func() error { return pure.ExerciseFilePanelModal(dir) })
}

func TestFilePanelOffMainWithoutRunner(t *testing.T) {
	if paths, ok := pure.OpenPanel(pure.OpenPanelOptions{}); ok || paths != nil {
		t.Errorf("OpenPanel without runner = %q, %v; want nil, false", paths, ok)
	}
	if path, ok := pure.SavePanel(pure.SavePanelOptions{}); ok || path != "" {
		t.Errorf("SavePanel without runner = %q, %v; want empty, false", path, ok)
	}
}

func TestFilePanelOffMainWithRunner(t *testing.T) {
	runOnMain(t, pure.ExerciseFilePanelDispatch)
}
