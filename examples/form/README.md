# Profile Form

Run from the repository root on macOS (`darwin/arm64`) with Go 1.27+:

```sh
CGO_ENABLED=0 go run ./examples/form
```

Run its tests with:

```sh
CGO_ENABLED=0 go test ./examples/form
```

Type in Name, Password, and the multiline Profile field. Scroll to Preferences
to try the notification toggle, volume slider, accent color picker, and reminder
date and time. Notifications and volume update the summary.
