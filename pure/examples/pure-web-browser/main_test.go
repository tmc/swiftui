//go:build darwin && arm64

package main

import "testing"

func TestResolveAddress(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"  ", ""},
		{"http://127.0.0.1:8080/hello", "http://127.0.0.1:8080/hello"},
		{" https://go.dev/doc ", "https://go.dev/doc"},
		{"go.dev/doc", "https://go.dev/doc"},
		{"release notes", "https://duckduckgo.com/?q=release+notes"},
		{"https:///broken", ""},
		{"file:///tmp/private.html", ""},
	} {
		if got := resolveAddress(tc.input); got != tc.want {
			t.Errorf("resolveAddress(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
