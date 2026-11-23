# Multi-Window

On Apple Silicon macOS, run from the pure module with Go 1.27.

```sh
GOWORK=off CGO_ENABLED=0 go run ./examples/pure-multi-window
```

Increment the count in the main window and watch it change in the inspector.
Close the inspector and use Open Inspector to reopen it. Command–Comma opens
Settings. In the inspector, the native panels show selected file paths and a
save destination. Choosing a save destination does not write a file.
