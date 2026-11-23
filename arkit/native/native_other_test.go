//go:build !darwin || !arm64

package native

import (
	"errors"
	"testing"
)

func TestUnavailable(t *testing.T) {
	if host, err := NewARView(); host != nil || !errors.Is(err, ErrUnavailable) {
		t.Fatalf("unsupported architecture returned %v, %v", host, err)
	}
}
