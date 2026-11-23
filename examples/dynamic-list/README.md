# Dynamic List

Run from the example's Go 1.27 module.

```sh
go run .
```

Press Return or click Add to append a task. Clear All shows the empty state.
The macOS arm64 build uses generated SwiftUI bindings. The Intel build uses
the existing SwiftUI bridge.

On Apple silicon, run the model tests with:

```sh
GOWORK=off CGO_ENABLED=0 go test -count=1 .
```
