# Web Browser

On Apple Silicon macOS, run from the pure module with Go 1.27.

```sh
GOWORK=off CGO_ENABLED=0 go run ./examples/pure-web-browser https://go.dev
```

Enter an HTTP or HTTPS address or a search phrase and click Go. Home navigates
to the Go site and Reload refreshes the current page. The page stays in the
same system WebKit view as the Go state updates the toolbar.
