# Tabs Demo

From the `pure` module on macOS arm64, run:

```sh
GOWORK=off CGO_ENABLED=0 go run ./examples/pure-tabs
```

Home shows sample workspace metrics. Settings contains live Go-backed controls
and a summary that updates as you change them. About links to the repository.

The About page uses a filled circle and standard text alignment. The legacy
outline and centered multiline alignment are omitted. The cards use the pure
API’s secondary color for both secondary and tertiary emphasis.
