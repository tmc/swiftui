# Glass

Glass layers SwiftUI materials over a music-player backdrop. Play and Pause
toggle the icon. The slider changes the volume setting.

Run with Go 1.27 from this directory.

```sh
GOWORK=off go run .
```

On Apple silicon the example uses generated SwiftUI bindings. On Intel it
uses the original Swift bridge. On Apple silicon you can run the original
backend for comparison with `GOWORK=off go run -tags glasslegacy .`.
