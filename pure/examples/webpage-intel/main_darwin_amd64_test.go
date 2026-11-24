package main

import (
	"os"
	"testing"
)

var mainCalls = make(chan func())

func TestMain(m *testing.M) {
	status := make(chan int, 1)
	go func() { status <- m.Run() }()
	for {
		select {
		case f := <-mainCalls:
			f()
		case code := <-status:
			os.Exit(code)
		}
	}
}

func TestNavigation(t *testing.T) {
	result := make(chan error, 1)
	mainCalls <- func() { result <- run() }
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}

func TestSwiftCString(t *testing.T) {
	for _, tc := range []struct {
		in, want string
	}{
		{"", ""},
		{"https://example.org/雪\x00?ignored", "https://example.org/雪"},
		{"a\xe2\x82z", "a\ufffdz"},
		{"\xf0\x80\x80\x80", "\ufffd\ufffd\ufffd\ufffd"},
	} {
		if got := swiftCString(tc.in); got != tc.want {
			t.Errorf("swiftCString(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
