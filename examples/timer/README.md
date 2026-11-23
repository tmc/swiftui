# Reactive timer

From this directory, run `go run .`. On Apple silicon the demo uses stock
SwiftUI through the generated Go bindings. Start, Stop and Reset control the
Go ticker and the elapsed time and progress update together.

On Intel Macs the demo uses the original SwiftUI bridge. To select that
backend on Apple silicon, run `go run -tags legacy .`.

The example requires Go 1.27. Its module uses relative paths to this checkout's
root and pure modules.
