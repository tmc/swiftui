package swiftui

// OpenPanelOptions configures OpenPanel.
type OpenPanelOptions struct {
	Title                string
	Message              string
	Prompt               string
	Directory            string
	AllowsMultiple       bool
	CanChooseFiles       bool
	CanChooseDirectories bool
}

// SavePanelOptions configures SavePanel.
type SavePanelOptions struct {
	Title     string
	Message   string
	Prompt    string
	Directory string
	Name      string
}

// OpenPanel presents a modal file picker and returns its selected paths.
// If neither CanChoose field is set, the panel selects files. Call OpenPanel
// on the macOS main thread or while its event loop services the main queue.
// Cancellation or failure returns nil, false.
func OpenPanel(opts OpenPanelOptions) ([]string, bool) {
	paths, ok, err := openFilePanel(opts)
	if err != nil || !ok {
		return nil, false
	}
	return paths, true
}

// SavePanel presents a modal save-location picker and returns its selected
// path. Call SavePanel on the macOS main thread or while its event loop
// services the main queue. Cancellation or failure returns "", false.
func SavePanel(opts SavePanelOptions) (string, bool) {
	path, ok, err := saveFilePanel(opts)
	if err != nil || !ok {
		return "", false
	}
	return path, true
}
