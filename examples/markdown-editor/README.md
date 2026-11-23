# Markdown Editor

From the repository root, run the example with Go 1.27.

```sh
cd examples/markdown-editor
GOWORK=off go run .
```

On Apple silicon the editor uses generated Go bindings to SwiftUI. Edit the
draft on the left, then click **Refresh Preview** to update the formatted view
on the right.

Intel Macs use the original backend. To select that backend on Apple silicon,
run `GOWORK=off go run -tags legacy .` from the example directory.
