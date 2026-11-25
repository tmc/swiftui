# Dynamic List

Run from the repository root on macOS (`darwin/arm64`) with Go 1.27+:

```sh
CGO_ENABLED=0 go run ./examples/dynamic-list
```

Press Return or click Add to append a task. Clear All shows the empty state.

Run the model tests with:

```sh
CGO_ENABLED=0 go test -count=1 ./examples/dynamic-list
```
