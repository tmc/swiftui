# Animation Showcase

From the `pure` module on macOS arm64, run:

```sh
GOWORK=off CGO_ENABLED=0 go run ./examples/pure-animation
```

Cycle the transition cards, choose a progress value, and compare the five
curves on the same scene. Scroll down for transform presets, the layered
cards, status banners, and scene cycling. Buttons update Go state inside a
native SwiftUI animation transaction.
