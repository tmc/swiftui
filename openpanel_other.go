//go:build !darwin

package swiftui

import "errors"

var errFilePanelUnavailable = errors.New("swiftui: file panels require AppKit")

func openFilePanel(OpenPanelOptions) ([]string, bool, error) {
	return nil, false, errFilePanelUnavailable
}

func saveFilePanel(SavePanelOptions) (string, bool, error) {
	return "", false, errFilePanelUnavailable
}
