# Profile Form

Run from this directory with Go 1.27.

```sh
GOWORK=off go run .
```

On Apple silicon the form runs through generated Go bindings to stock SwiftUI.
Type in Name, Password, and the multiline Profile field. Scroll to Preferences
and try the notification toggle, volume slider, accent color picker, and reminder
date and time. Notifications and volume update the summary.

Intel Macs use the original backend. To compare that backend on Apple silicon,
run `GOWORK=off go run -tags legacy .`.
