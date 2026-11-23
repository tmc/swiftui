# Profile Controls

Run the pilot on Apple Silicon macOS with Go 1.27.

```sh
cd pure
GOWORK=off CGO_ENABLED=0 go run ./examples/pure-controls
```

The name, password, notification toggle, volume slider, and frequency
picker update Go state. The summary shows the password length. Reset
restores the defaults.

The native test edits the secure field through its AppKit field editor,
dispatches a Picker menu action, and checks that both controls retain
their identity and reflect subsequent Go state updates.

```sh
GOWORK=off CGO_ENABLED=0 go test -count=1 ./examples/pure-controls
GOWORK=off CGO_ENABLED=0 go test -race -count=1 ./examples/pure-controls
```
