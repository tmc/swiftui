//go:build darwin && arm64

// Command pure-video-player presents AVKit playback through SwiftUI VideoPlayer.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui/pure"
)

const defaultSource = "https://devstreaming-cdn.apple.com/videos/streaming/examples/img_bipbop_adv_example_ts/master.m3u8"

func main() {
	overlay := flag.Bool("overlay", false, "show the source name over the video")
	flag.Parse()
	pure.Main(func() {
		if err := run(flag.Args(), *overlay); err != nil {
			log.Fatal(err)
		}
	})
}

func run(args []string, overlay bool) (err error) {
	source, err := parseSource(args)
	if err != nil {
		return err
	}
	player, err := openPlayer(source)
	if err != nil {
		return err
	}
	defer player.Send(objc.RegisterName("release"))
	video, err := makeVideo(player, source.name, overlay)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, video.Close()) }()
	player.Send(objc.RegisterName("play"))
	defer player.Send(objc.RegisterName("pause"))
	return pure.RunWindow("Video Player", 800, 600, func() pure.Viewable {
		return playbackView(video, source)
	})
}

type mediaSource struct {
	address, name string
	local         bool
}

func parseSource(args []string) (mediaSource, error) {
	if len(args) == 0 {
		return parseSource([]string{defaultSource})
	}
	if len(args) != 1 {
		return mediaSource{}, fmt.Errorf("usage: pure-video-player [-overlay] [file or URL]")
	}
	input := args[0]
	if input == "" || strings.ContainsRune(input, 0) {
		return mediaSource{}, fmt.Errorf("invalid video source")
	}
	u, err := url.Parse(input)
	if err == nil && (u.Scheme == "http" || u.Scheme == "https") {
		if u.Hostname() == "" {
			return mediaSource{}, fmt.Errorf("video URL requires a host")
		}
		name := path.Base(u.Path)
		if name == "." || name == "/" {
			name = u.Hostname()
		}
		return mediaSource{address: u.String(), name: name}, nil
	}
	if err == nil && u.Scheme == "file" {
		if u.Host != "" && u.Host != "localhost" {
			return mediaSource{}, fmt.Errorf("file URL must be local")
		}
		input = u.Path
	}
	filename, err := filepath.Abs(input)
	if err != nil {
		return mediaSource{}, err
	}
	info, err := os.Stat(filename)
	if err != nil {
		return mediaSource{}, err
	}
	if !info.Mode().IsRegular() {
		return mediaSource{}, fmt.Errorf("%s is not a regular file", filename)
	}
	return mediaSource{address: filename, name: info.Name(), local: true}, nil
}

func openPlayer(source mediaSource) (objc.ID, error) {
	_, err := purego.Dlopen("/System/Library/Frameworks/AVFoundation.framework/AVFoundation", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return 0, fmt.Errorf("open AVFoundation: %w", err)
	}
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer pool.Send(objc.RegisterName("drain"))
	text := objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), source.address)
	sel := "URLWithString:"
	if source.local {
		sel = "fileURLWithPath:"
	}
	address := objc.ID(objc.GetClass("NSURL")).Send(objc.RegisterName(sel), text)
	if address == 0 {
		return 0, fmt.Errorf("AVFoundation could not read source %q", source.address)
	}
	player := objc.ID(objc.GetClass("AVPlayer")).Send(objc.RegisterName("alloc")).
		Send(objc.RegisterName("initWithURL:"), address)
	if player == 0 {
		return 0, fmt.Errorf("could not create AVPlayer")
	}
	return player, nil
}

func makeVideo(player objc.ID, name string, overlay bool) (*pure.VideoPlayer, error) {
	if !overlay {
		return pure.NewVideoPlayer(player)
	}
	label := pure.VStack(
		pure.HStack(pure.Text(name).Font(pure.FontCaption), pure.Spacer()),
		pure.Spacer(),
	).Padding(16)
	return pure.NewVideoPlayerWithOverlay(player, label)
}

func playbackView(video *pure.VideoPlayer, source mediaSource) pure.View {
	mode := "Streaming"
	if source.local {
		mode = "Local file"
	}
	return pure.VStack(
		pure.HStack(
			pure.Text("Playback Demo").Font(pure.FontTitle2),
			pure.Spacer(), pure.Label(mode, "play.circle.fill"),
		),
		pure.ZStack(video).FrameSize(720, 420),
		pure.HStack(pure.Text("Source"), pure.Text(source.name), pure.Spacer(),
			pure.Text("Native AVKit controls · Autoplay")),
	).Spacing(16).Padding(20)
}
