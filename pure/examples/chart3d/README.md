# Native Charts3D

Run from the `pure` module on an Apple silicon Mac with macOS 26 or later.

```sh
CGO_ENABLED=0 go run ./examples/chart3d
```

The first point uses the values from the legacy Charts3D example. The same chart contains a rectangle, a rule, and a surface sampled from a Go function. The buttons change the native camera pose and projection.

The headless check measures the chart and verifies that Charts called the surface function.

```sh
CGO_ENABLED=0 go run ./examples/chart3d -check
```
