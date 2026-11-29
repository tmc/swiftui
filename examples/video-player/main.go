//go:build darwin && arm64

// Command video-player displays an AVPlayer in a native SwiftUI window using
// the avkit overlay package.
//
// Usage:
//
//	CGO_ENABLED=0 go run ./examples/video-player [url-or-file]
package main

import (
	"fmt"
	"log"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/avkit"
)

const defaultURL = "https://devstreaming-cdn.apple.com/videos/streaming/examples/img_bipbop_adv_example_ts/master.m3u8"

const (
	windowWidth  = 840
	windowHeight = 620
)

var loadAVFoundation = sync.OnceValue(func() error {
	_, err := purego.Dlopen("/System/Library/Frameworks/AVFoundation.framework/AVFoundation", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	return err
})

func main() {
	rawURL := defaultURL
	if len(os.Args) > 1 {
		rawURL = os.Args[1]
	}
	ui.Main(func() {
		if err := run(rawURL); err != nil {
			log.Fatal(err)
		}
	})
}

func run(rawURL string) error {
	avPlayer, err := openAVPlayer(rawURL)
	if err != nil {
		return err
	}
	defer func() {
		avPlayer.Send(objc.RegisterName("pause"))
		avPlayer.Send(objc.RegisterName("replaceCurrentItemWithPlayerItem:"), objc.ID(0))
		avPlayer.Send(objc.RegisterName("release"))
	}()

	source := sourceLabel(rawURL)
	video, err := avkit.NewVideoPlayerWithOverlay(avPlayer, overlayBadge(source))
	if err != nil {
		return fmt.Errorf("create video player: %w", err)
	}
	defer func() {
		if closeErr := video.Close(); closeErr != nil {
			log.Print(closeErr)
		}
	}()

	playing := ui.NewState(true)
	avPlayer.Send(objc.RegisterName("play"))

	onPlay := func() {
		avPlayer.Send(objc.RegisterName("play"))
		playing.Set(true)
	}
	onPause := func() {
		avPlayer.Send(objc.RegisterName("pause"))
		playing.Set(false)
	}

	return ui.Run(ui.App{
		StandardMenus: true,
		Windows: []ui.WindowConfig{{
			ID:     "video-player",
			Title:  "Video Player",
			Width:  windowWidth,
			Height: windowHeight,
			Render: func() ui.Viewable {
				return buildPlayerView(rawURL, video, playing.Get(), onPlay, onPause)
			},
		}},
	})
}

func openAVPlayer(rawURL string) (objc.ID, error) {
	if rawURL == "" || strings.ContainsRune(rawURL, 0) {
		return 0, fmt.Errorf("invalid media URL %q", rawURL)
	}
	if err := loadAVFoundation(); err != nil {
		return 0, fmt.Errorf("load AVFoundation: %w", err)
	}
	sel := objc.RegisterName
	nsStr := objc.ID(objc.GetClass("NSString")).Send(sel("stringWithUTF8String:"), rawURL)
	var nsURL objc.ID
	if parsed, err := url.Parse(rawURL); err == nil && parsed.IsAbs() {
		nsURL = objc.ID(objc.GetClass("NSURL")).Send(sel("URLWithString:"), nsStr)
	} else {
		abs, err := filepath.Abs(rawURL)
		if err != nil {
			return 0, fmt.Errorf("resolve media path: %w", err)
		}
		pathStr := objc.ID(objc.GetClass("NSString")).Send(sel("stringWithUTF8String:"), abs)
		nsURL = objc.ID(objc.GetClass("NSURL")).Send(sel("fileURLWithPath:"), pathStr)
	}
	if nsURL == 0 {
		return 0, fmt.Errorf("create media URL for %q", rawURL)
	}
	player := objc.ID(objc.GetClass("AVPlayer")).Send(sel("alloc")).Send(sel("initWithURL:"), nsURL)
	if player == 0 {
		return 0, fmt.Errorf("create AVPlayer for %q", rawURL)
	}
	return player, nil
}

func sourceLabel(rawURL string) string {
	s := strings.TrimSpace(rawURL)
	if s == "" {
		return "Untitled"
	}
	if i := strings.LastIndexByte(s, '/'); i >= 0 && i < len(s)-1 {
		return s[i+1:]
	}
	return s
}

func overlayBadge(source string) ui.View {
	return ui.HStack(
		ui.ImageSystem("film"),
		ui.Text(source).Font(ui.FontCaption).LineLimit(1),
	).Spacing(6).
		PaddingEdges(ui.EdgeHorizontal, 10).
		PaddingEdges(ui.EdgeVertical, 4).
		BackgroundRoundedRect(ui.ColorBlack.Opacity(0.55), 8).
		ForegroundStyle(ui.ColorWhite)
}

func infoCard(title, value string) ui.View {
	return ui.GroupBox(title,
		ui.Text(value).
			Font(ui.FontCaption).
			LineLimit(1).
			FillWidthAligned(ui.AlignLeading),
	)
}

func buildPlayerView(rawURL string, video *avkit.VideoPlayer, playing bool, onPlay, onPause func()) ui.View {
	statusText := "Paused"
	statusColor := ui.ColorOrange
	if playing {
		statusText = "Playing"
		statusColor = ui.ColorGreen
	}

	header := ui.HStack(
		ui.VStack(
			ui.Text("Playback Demo").Font(ui.FontTitle2).FontWeight(ui.WeightBold),
			ui.Text("AVPlayer hosted in SwiftUI via avkit.NewVideoPlayerWithOverlay.").
				Font(ui.FontSubheadline).
				ForegroundStyleNamed("secondary"),
		).Alignment(ui.HorizontalLeading).Spacing(4),
		ui.Spacer(),
		ui.Text(statusText).
			Font(ui.FontCaption).
			FontWeight(ui.WeightSemibold).
			ForegroundStyle(statusColor),
	).Spacing(12)

	controls := ui.HStack(
		ui.Button("Play", onPlay).Disabled(playing),
		ui.Button("Pause", onPause).Disabled(!playing),
		ui.Spacer(),
		ui.CopyButton("Copy URL", rawURL),
	).Spacing(10)

	cards := ui.HStack(
		infoCard("Source", sourceLabel(rawURL)),
		infoCard("Transport", "Native AVKit controls"),
		infoCard("Overlay", "SwiftUI VideoOverlay"),
	).Spacing(12)

	return ui.VStack(
		header,
		video.View().
			MaxFrame(math.Inf(1), math.Inf(1)).
			CornerRadius(10),
		controls,
		cards,
	).Alignment(ui.HorizontalLeading).Spacing(14).Padding(20)
}
