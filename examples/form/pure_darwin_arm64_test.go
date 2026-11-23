//go:build darwin && arm64 && !legacy

package main

import (
	"testing"
	"time"
)

func TestProfileBindings(t *testing.T) {
	now := time.Unix(1710000000, 0)
	p := newProfile(now)
	if got, want := p.date.Get(), float64(now.Add(2*time.Hour).Unix()); got != want {
		t.Errorf("initial reminder = %g, want %g", got, want)
	}
	volume := p.volumeBinding()
	if got := volume.Get(); got != 50 {
		t.Errorf("initial slider = %g, want 50", got)
	}
	volume.Set(71.75)
	if got := p.volume.Get(); got != 71 {
		t.Errorf("Go volume = %d, want 71", got)
	}
	p.volume.Set(25)
	if got := volume.Get(); got != 25 {
		t.Errorf("slider after Go update = %g, want 25", got)
	}
}
