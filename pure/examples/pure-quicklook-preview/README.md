# Quick Look preview

From the pure module on macOS arm64:

    CGO_ENABLED=0 go run ./examples/pure-quicklook-preview
    CGO_ENABLED=0 go run ./examples/pure-quicklook-preview "/path/to/a local file.pdf"

The demo opens the selected file in the macOS Quick Look panel and keeps its
metadata in the main SwiftUI window. Close the panel and click **Preview** to
open it again. With no argument, the demo uses its bundled text sample and
removes the temporary copy when the window closes.
