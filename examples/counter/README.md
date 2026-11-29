# Counter

Run from the repository root on macOS (`darwin/arm64`) with Go 1.27+:

```sh
CGO_ENABLED=0 go run ./examples/counter
```

Run its tests with:

```sh
CGO_ENABLED=0 go test ./examples/counter
```

Use Add, Subtract, and Reset to animate the count and halo.
