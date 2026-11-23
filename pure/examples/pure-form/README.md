# Profile Form

From the `pure` module on macOS arm64, run:

```sh
GOWORK=off CGO_ENABLED=0 go run ./examples/pure-form
```

Edit the name, password, and bio in the form, then try the preferences at the
bottom. Notifications and volume update the summary. The color picker supports
opacity, and the reminder picker displays both date and time.
