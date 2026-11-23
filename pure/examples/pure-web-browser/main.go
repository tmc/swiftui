//go:build darwin && arm64

// Command pure-web-browser embeds WebKit in a SwiftUI window.
package main

import (
	"log"
	"net/url"
	"os"
	"strings"

	"github.com/tmc/swiftui/pure"
)

const home = "https://go.dev"

func main() {
	pure.Main(func() {
		address := home
		if len(os.Args) > 1 {
			if resolved := resolveAddress(os.Args[1]); resolved != "" {
				address = resolved
			}
		}
		if err := run(address); err != nil {
			log.Fatal(err)
		}
	})
}

func run(address string) error {
	web, err := pure.NewWebView(address, pure.WebViewOptions{
		BackForwardGestures:      true,
		MagnificationGestures:    true,
		ClearUnderPageBackground: true,
	})
	if err != nil {
		return err
	}
	defer web.Close()

	location := pure.NewState(address)
	notice := pure.NewState("")
	load := func(raw string) {
		target := resolveAddress(raw)
		if target == "" {
			return
		}
		if err := web.LoadURL(target); err != nil {
			notice.Set(err.Error())
			return
		}
		location.Set(target)
		notice.Set("")
	}
	render := func() pure.Viewable {
		return pure.VStack(
			pure.HStack(
				pure.Button("Home", func() { load(home) }),
				pure.Button("Reload", func() {
					if err := web.Reload(); err != nil {
						notice.Set(err.Error())
					}
				}),
				pure.TextField("Search or enter URL", location.Binding()),
				pure.Button("Go", func() { load(location.Get()) }),
			).Spacing(8).Padding(12),
			pure.Divider(),
			web,
			pure.Text(notice.Get()).Padding(8),
		).Spacing(0)
	}
	return pure.Run(pure.App{Windows: []pure.WindowConfig{{
		ID: "browser", Title: "Pure Web Browser", Width: 1000, Height: 720,
		Render: render,
	}}})
}

func resolveAddress(raw string) string {
	text := strings.TrimSpace(raw)
	if text == "" {
		return ""
	}
	if address, err := url.Parse(text); err == nil {
		if address.Scheme == "http" || address.Scheme == "https" {
			if address.Host != "" {
				return address.String()
			}
			return ""
		}
		if address.Scheme != "" && strings.Contains(text, "://") {
			return ""
		}
	}
	if address, err := url.Parse("https://" + text); err == nil && address.User == nil && strings.Contains(address.Hostname(), ".") {
		return address.String()
	}
	return "https://duckduckgo.com/?q=" + url.QueryEscape(text)
}
