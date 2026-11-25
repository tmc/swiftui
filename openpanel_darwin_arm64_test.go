//go:build darwin && arm64

package swiftui_test

import (
	"errors"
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
	if paths, ok, err := pure.OpenPanel(pure.OpenPanelOptions{}); ok || paths != nil || !errors.Is(err, pure.ErrAppNotRunning) {
		t.Errorf("OpenPanel without runner = %q, %v, %v; want nil, false, ErrAppNotRunning", paths, ok, err)
	}
	if path, ok, err := pure.SavePanel(pure.SavePanelOptions{}); ok || path != "" || !errors.Is(err, pure.ErrAppNotRunning) {
		t.Errorf("SavePanel without runner = %q, %v, %v; want empty, false, ErrAppNotRunning", path, ok, err)
	}
}

func TestFilePanelOffMainWithRunner(t *testing.T) {
	runOnMain(t, pure.ExerciseFilePanelDispatch)
}
