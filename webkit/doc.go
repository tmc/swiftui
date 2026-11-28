// Package webkit provides pure-Go SwiftUI WebKit views on macOS
// (darwin/arm64, CGO_ENABLED=0).
//
// Two view controllers are available:
//   - [WebView] wraps AppKit's WKWebView via [swiftui.NativeView] and works on
//     all supported macOS releases (macOS 15 and later). Configure it with
//     [WebViewOptions].
//   - [WebPage] wraps SwiftUI's native WebKit.WebPage view and requires
//     macOS 26 or later (runtime-gated via [swiftui.Available] with
//     [swiftui.FeatureWebPage] / [swiftui.ErrUnavailable]).
//
// Six [swiftui.Modifier] functions customize macOS 26+ SwiftUI [WebPage] views
// (unlike [WebViewOptions], which configures [WebView] on all macOS releases):
// [BackForwardGestures], [MagnificationGestures], [LinkPreviews],
// [ElementFullscreen], [TextSelection], and [ContentBackground].
//
// Both controllers expose a [WebView.View] / [WebPage.View] method returning a
// composable [swiftui.View]. All operations require the macOS main thread:
//
//	w, err := webkit.NewWebView("https://example.com", webkit.WebViewOptions{
//		BackForwardGestures: webkit.BehaviorEnabled,
//	})
//	if err != nil {
//		return err
//	}
//	defer w.Close()
//	view := swiftui.VStack(swiftui.Text("Browser"), w.View())
package webkit
