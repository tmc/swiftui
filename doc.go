//go:build darwin && arm64

// Package pure provides a declarative, pure-Go SwiftUI DSL built on swiftgen's
// generated [github.com/tmc/swiftui/pure/internal/swiftuibind] bindings and
// [github.com/tmc/swiftgo] (CGO_ENABLED=0, darwin/arm64).
//
// Views are immutable, lazy Go values ([View]) that hold no live Swift memory
// until materialized inside a per-render [Scope]. Modifiers chain
// left-to-right on [View] and preserve concrete Swift runtime type metadata
// across stacks ([VStack], [HStack], [ZStack]), containers ([ScrollView],
// [Group]), controls ([Text], [Button], [ImageSystem], [Label],
// [ProgressView], [Divider], [Spacer]), and modifier chains; type erasure to
// [*swiftui.AnyView] happens only at a [GoView] body boundary.
//
// A [Host] sets its NSHostingController's root view once, to a [GoView] whose
// body evaluates the render function inside SwiftUI's attribute graph.
// Re-renders invalidate that GoView rather than replacing the root view, so
// SwiftUI keeps AppKit view identity, focus, and scroll positions.
//
// Reactive state is modeled with [State] and two-way [Binding] values. Reading
// a [State] during [Host.Render] subscribes the host automatically so updates
// from any goroutine (including [Host.BindChan] and [Host.BindStream]) coalesce
// a re-render. Custom binding callbacks must be safe for concurrent use.
// Swift ARC may retain them past [Scope.Close].
//
// Callers never write manual defer v.Close() statements. Each body
// evaluation closes its intermediate Swift values in reverse order once
// SwiftUI has copied them. Escaping callbacks (such as button actions) are
// detached to Swift ARC by the generated bindings and live exactly as long as
// SwiftUI keeps the views that use them.
//
// Package pure performs no work at import time: SwiftUI is opened lazily only
// when a host or view is first materialized.
package swiftui
