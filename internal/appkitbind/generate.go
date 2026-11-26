//go:build darwin && arm64

// Package appkitbind provides typed calls to selected AppKit methods.
// Callers load AppKit and manage the main thread and object lifetimes.
package appkitbind

//go:generate swiftgen objc-gen -module AppKit -pkg appkitbind -o appkit.gen.go -list selectors.txt
