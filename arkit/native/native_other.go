//go:build !darwin

package native

// Host is unavailable on this platform.
type Host struct{}

// NewARView returns ErrUnavailable on this platform.
func NewARView() (*Host, error) { return nil, ErrUnavailable }

// FittingSize returns ErrUnavailable on this platform.
func (*Host) FittingSize() (width, height float64, err error) { return 0, 0, ErrUnavailable }

// Close releases no resources on this platform.
func (*Host) Close() error { return nil }
