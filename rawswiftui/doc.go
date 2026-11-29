// Package rawswiftui embeds raw SwiftUI view DSL snippets and pre-compiled
// Swift companion dynamic libraries directly into [github.com/tmc/swiftui]
// view trees without cgo or Xcode.
//
// In development, [View] and [ViewWithImports] wrap an inline SwiftUI view
// expression, compile it once into a SHA-256 disk cache, attach the resulting
// dynamic library to SwiftUI's shared [github.com/tmc/swiftgo.Library] via
// AttachCompanionImage, and return a regular [github.com/tmc/swiftui.View]:
//
//	card := rawswiftui.View(`
//		VStack(spacing: 8) {
//			Image(systemName: "sparkles").foregroundStyle(.yellow)
//			Text("Hello from raw SwiftUI").font(.headline)
//		}
//		.padding(16)
//	`)
//
// In production or when passing two-way Go state into SwiftUI, pre-compile a
// Swift file into a companion dynamic library and call [Dylib] with [StringArg],
// [IntArg], [BoolArg], [BindInt], [BindStateInt], [BindBool], [BindStateBool],
// and [Action]:
//
//	card := rawswiftui.Dylib(
//		"libCounterShim.dylib",
//		"CounterShim.makeCounterCard(title:getCount:setCount:onTap:)",
//		rawswiftui.StringArg("Counter"),
//		rawswiftui.BindStateInt(count),
//		rawswiftui.Action(onTap),
//	)
package rawswiftui
