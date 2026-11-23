# Video player

Run from the pure module on macOS arm64.

    CGO_ENABLED=0 go run ./examples/pure-video-player
    CGO_ENABLED=0 go run ./examples/pure-video-player -overlay "/path/to/video.mp4"

The player starts automatically and shows AVKit's native playback controls.
Pass a regular local file or an HTTP(S) media URL. With no argument the demo
uses Apple's HLS sample, which needs a network connection. The optional
overlay displays the source name over the video.
