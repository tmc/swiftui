# Markdown Editor

Run from the repository root on macOS (`darwin/arm64`) with Go 1.27+:

```sh
CGO_ENABLED=0 go run ./examples/markdown-editor
```

Run its tests with:

```sh
CGO_ENABLED=0 go test ./examples/markdown-editor
```

Edit the draft on the left to see the formatted preview update live on the
right.
