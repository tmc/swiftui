# Changelog

## v0.1.2 - 2026-12-19

- Set `RenderOptions.TransparentBackground` to preserve transparency when
  capturing a hosted view offscreen.
- Preview hot patches now distinguish Swift context descriptors from other
  metadata references. When a reference cannot be matched safely, the
  preview reloads the bundle.
- Preview builds compile and cache Metal shaders alongside Swift bundles.
  Pass shader paths in `CompileOptions.MetalFiles` or use `AutoSPM` to
  discover them in the Swift package target. `Bundle.MetallibPath()` returns
  the compiled library path. Changing the library triggers a reload.
- On macOS 27, host tests exercise SwiftUI controls through accessibility
  when AppKit subviews are absent. Toggle style tests now check the Swift
  types and compare warmed-up renders.
