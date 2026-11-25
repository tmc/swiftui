//go:build darwin && !arm64

package native

import "github.com/ebitengine/purego/objc"

// Host is unavailable on this architecture.
type Host struct{}

// NewARView returns ErrUnavailable on this architecture.
func NewARView() (*Host, error) { return nil, ErrUnavailable }

// FittingSize returns ErrUnavailable on this architecture.
func (*Host) FittingSize() (width, height float64, err error) { return 0, 0, ErrUnavailable }

// WithNSView returns ErrUnavailable on this architecture.
func (*Host) WithNSView(func(objc.ID) error) error { return ErrUnavailable }

// Close releases no resources on this architecture.
func (*Host) Close() error { return nil }
