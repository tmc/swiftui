// Package swiftui provides a declarative, pure-Go SwiftUI DSL for macOS 15
// and later on Apple silicon (CGO_ENABLED=0, darwin/arm64), built on generated
// SwiftUI bindings and [github.com/tmc/swiftgo].
//
// Features introduced in macOS 26 — including Liquid Glass
// ([View.GlassEffect], [GlassEffectContainer]), 3D charts
// ([github.com/tmc/swiftui/charts3d]), and SwiftUI WebPage views and modifiers
// ([github.com/tmc/swiftui/webkit]) — are runtime-gated via [Available],
// [View.WhenAvailable], and [ErrUnavailable].
//
// Views are immutable, lazy Go values ([View]) that hold no live Swift memory
// until materialized inside a per-render [Scope]. Modifiers chain
// left-to-right on [View] and preserve concrete Swift runtime type metadata
// across stacks ([VStack], [HStack], [ZStack]), containers ([ScrollView],
// [Group], [NavigationSplitView], [NavigationSplitViewThreeColumn], [GeometryReader]),
// controls ([Text], [Button], [ImageSystem], [Label], [ProgressView],
// [Divider], [Spacer]), gradients ([LinearGradient], [RadialGradient]),
// pasteboard and sharing controls ([CopyButton], [PasteButton], [ShareLink]),
// pointer and URL events ([View.OnContinuousHover], [View.OnOpenURL]), and
// modifier chains; type erasure to AnyView happens only at a [GoView] body
// boundary.
//
// Call [Main] from the program's main goroutine and pass an [App] describing
// windows ([WindowConfig]), menu-bar items, and settings to [Run]. Under the
// hood, a [Host] sets its NSHostingController's root view once, to a [GoView]
// whose body evaluates the render function inside SwiftUI's attribute graph.
// Re-renders invalidate that GoView rather than replacing the root view, so
// SwiftUI keeps AppKit view identity, focus, and scroll positions.
//
// Reactive state is modeled with [State] and two-way [Binding] values. Reading
// a [State] during [Host.Render] subscribes the host automatically so updates
// from any goroutine (including [Host.BindChan] and [Host.BindStream]) coalesce
// a re-render. Custom binding callbacks must be safe for concurrent use;
// Swift ARC may retain them past [Scope.Close].
//
// Callers never write manual defer v.Close() statements. Each body
// evaluation closes its intermediate Swift values in reverse order once
// SwiftUI has copied them. Escaping callbacks (such as button actions) are
// detached to Swift ARC by the generated bindings and live as long as
// SwiftUI keeps the views that use them.
//
// Package swiftui performs no work at import time: SwiftUI is opened lazily
// only when a host or view is first materialized.
//
// On platforms other than darwin/arm64, this package and its framework
// subpackages declare the same API so that code depending on them type-checks,
// but nothing runs: functions return zero values or an error reporting that
// darwin/arm64 is required, and actions without a result, such as [Main],
// panic with that error.
package swiftui
