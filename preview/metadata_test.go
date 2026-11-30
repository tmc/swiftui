//go:build darwin && arm64

package preview

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestParsePreviewMetadataTraitsAndColorScheme(t *testing.T) {
	tests := []struct {
		name  string
		block string
		want  previewMetadata
	}{
		{
			name:  "plain",
			block: `#Preview("Simple") { Text("Hi") }`,
			want:  previewMetadata{},
		},
		{
			name:  "sizeThatFitsLayout",
			block: `#Preview("Badge", traits: .sizeThatFitsLayout) { Text("Hi") }`,
			want:  previewMetadata{Layout: "sizeThatFits"},
		},
		{
			name: "fixedLayout_multiline_and_dark",
			block: `#Preview(
    "Fixed Card",
    traits: .fixedLayout(width: 400, height: 300)
) {
    Text("Card")
        .preferredColorScheme(.dark)
}`,
			want: previewMetadata{
				Layout:               "fixed",
				FixedWidth:           400,
				FixedHeight:          300,
				PreferredColorScheme: "dark",
			},
		},
		{
			name:  "fixedLayout_float_and_light",
			block: `#Preview(traits: .fixedLayout(width: 320.5, height: 180.25)) { Text("A").preferredColorScheme(ColorScheme.light) }`,
			want: previewMetadata{
				Layout:               "fixed",
				FixedWidth:           320.5,
				FixedHeight:          180.25,
				PreferredColorScheme: "light",
			},
		},
		{
			name: "ignores_comments_and_strings",
			block: `#Preview(".sizeThatFitsLayout") {
    // .preferredColorScheme(.dark)
    /* .preferredColorScheme(.light) */
    Text(".preferredColorScheme(.dark)")
}`,
			want: previewMetadata{},
		},
		{
			name: "previewLayout_in_body",
			block: `#Preview("Body Layout") {
    Text("Hi")
        .previewLayout(.fixed(width: 240, height: 120))
        .preferredColorScheme(.light)
}`,
			want: previewMetadata{
				Layout:               "fixed",
				FixedWidth:           240,
				FixedHeight:          120,
				PreferredColorScheme: "light",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := parsePreviewMetadata(tc.block)
			if got != tc.want {
				t.Errorf("parsePreviewMetadata() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestSynthesizePreviewProviderShims(t *testing.T) {
	const src = `import SwiftUI

struct Card_Previews: PreviewProvider {
    static var previews: some View {
        Group {
            Text("One")
                .previewDisplayName("First Card")
                .previewLayout(.sizeThatFits)
            Text("Two")
                .previewDisplayName("Second Card")
                .previewLayout(.fixed(width: 320, height: 200))
                .preferredColorScheme(.dark)
        }
    }
}

#if DEBUG
struct DebugOnly_Previews: PreviewProvider {
    static var previews: some View {
        Text("Debug")
            .previewDisplayName("Debug Legacy")
            .preferredColorScheme(.light)
    }
}
#endif
`
	shimmed, shims := synthesizePreviewProviderShims(src, true)
	if len(shims) != 3 {
		t.Fatalf("got %d shims, want 3: %+v", len(shims), shims)
	}
	if !strings.Contains(shimmed, `extension Card_Previews {`) {
		t.Errorf("expected extension Card_Previews in shimmed source:\n%s", shimmed)
	}
	if !strings.Contains(shimmed, `#Preview("First Card")`) || !strings.Contains(shimmed, `#Preview("Second Card")`) {
		t.Errorf("expected split #Preview shims in source:\n%s", shimmed)
	}
	if !strings.Contains(shimmed, `#Preview("Debug Legacy")`) {
		t.Errorf("expected Debug Legacy #Preview shim in source:\n%s", shimmed)
	}
	if shims[0].Layout != "sizeThatFits" {
		t.Errorf("shims[0].Layout = %q, want sizeThatFits", shims[0].Layout)
	}
	if shims[1].Layout != "fixed" || shims[1].FixedWidth != 320 || shims[1].FixedHeight != 200 || shims[1].PreferredColorScheme != "dark" {
		t.Errorf("shims[1] = %+v, want fixed 320x200 dark", shims[1])
	}
	if shims[2].PreferredColorScheme != "light" {
		t.Errorf("shims[2].PreferredColorScheme = %q, want light", shims[2].PreferredColorScheme)
	}

	// With includeDebug=false, #if DEBUG PreviewProvider must be skipped.
	_, shimsNoDebug := synthesizePreviewProviderShims(src, false)
	if len(shimsNoDebug) != 2 {
		t.Fatalf("with includeDebug=false got %d shims, want 2", len(shimsNoDebug))
	}
}

func TestParsePackageDeploymentTarget(t *testing.T) {
	tests := []struct {
		name     string
		manifest string
		want     string
	}{
		{
			name:     "v14",
			manifest: `let package = Package(name: "A", platforms: [.macOS(.v14)], targets: [])`,
			want:     "14.0",
		},
		{
			name:     "v15",
			manifest: `let package = Package(name: "A", platforms: [.iOS(.v17), .macOS(.v15)], targets: [])`,
			want:     "15.0",
		},
		{
			name:     "v26",
			manifest: `let package = Package(name: "A", platforms: [.macOS(.v26)], targets: [])`,
			want:     "26.0",
		},
		{
			name:     "v10_15",
			manifest: `let package = Package(name: "A", platforms: [.macOS(.v10_15)], targets: [])`,
			want:     "10.15",
		},
		{
			name:     "string_version",
			manifest: `let package = Package(name: "A", platforms: [.macOS("14.2")], targets: [])`,
			want:     "14.2",
		},
		{
			name:     "commented_out",
			manifest: "// platforms: [.macOS(.v14)]\nlet package = Package(name: \"A\", targets: [])",
			want:     "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := parsePackageDeploymentTarget(tc.manifest); got != tc.want {
				t.Errorf("parsePackageDeploymentTarget() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFindPackageManifestUpwardMultiDir(t *testing.T) {
	root := t.TempDir()
	manifest := filepath.Join(root, "Package.swift")
	if err := os.WriteFile(manifest, []byte("// swift-tools-version: 5.9\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	deep := filepath.Join(root, "Sources", "MyTarget", "Features", "Sidebar", "Components")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}

	gotManifest, gotRoot := findPackageManifest(deep)
	if gotManifest != manifest || gotRoot != root {
		t.Fatalf("findPackageManifest(%q) = (%q, %q), want (%q, %q)", deep, gotManifest, gotRoot, manifest, root)
	}
}

func TestNeedsWholeTargetCompile(t *testing.T) {
	primary := map[string][]byte{
		"SidebarView.swift": []byte(`import SwiftUI
struct SidebarView: View {
    var body: some View { Text("Sidebar") }
}
`),
	}
	siblingRef := map[string][]byte{
		"InspectorWindow.swift": []byte(`import SwiftUI
struct InspectorWindow: View {
    var body: some View { SidebarView() }
}
`),
	}
	siblingNoRef := map[string][]byte{
		"Tokens.swift": []byte(`import SwiftUI
enum Palette { static let accent = Color.blue }
`),
	}

	if !needsWholeTargetCompile(primary, siblingRef) {
		t.Error("expected needsWholeTargetCompile=true when sibling references SidebarView")
	}
	if needsWholeTargetCompile(primary, siblingNoRef) {
		t.Error("expected needsWholeTargetCompile=false when sibling does not reference primary declarations")
	}
}

func TestCompilerFlagConstruction(t *testing.T) {
	tc := &toolchain{
		target:     "arm64-apple-macosx26.0",
		minOS:      "26.0.0",
		sdk:        "/SDK",
		sdkVersion: "26.0",
	}

	// Default flags: -Onone, -D DEBUG, hot-patch flags enabled, no -suppress-warnings.
	defArgs := tc.baseFrontendArgs(compileConfig{modName: "Mod"}, 0, false)
	if !slices.Contains(defArgs, "-Onone") {
		t.Errorf("default args missing -Onone: %v", defArgs)
	}
	if !containsPair(defArgs, "-D", "DEBUG") {
		t.Errorf("default args missing -D DEBUG: %v", defArgs)
	}
	if !slices.Contains(defArgs, "-enable-implicit-dynamic") || !slices.Contains(defArgs, "-enable-experimental-opaque-type-erasure") {
		t.Errorf("default args missing hot-patch flags: %v", defArgs)
	}
	if slices.Contains(defArgs, "-suppress-warnings") {
		t.Errorf("default args should not include -suppress-warnings: %v", defArgs)
	}

	// Custom flags: DisableHotPatch, NoDebug, Optimize, SuppressWarnings, DeploymentTarget.
	customCfg := compileConfig{
		modName:          "Mod",
		disableHotPatch:  true,
		noDebug:          true,
		optimize:         true,
		suppressWarnings: true,
		deploymentTarget: "14.0",
	}
	feArgs := tc.baseFrontendArgs(customCfg, 0, false)
	if !slices.Contains(feArgs, "-O") || slices.Contains(feArgs, "-Onone") {
		t.Errorf("custom args want -O without -Onone: %v", feArgs)
	}
	if containsPair(feArgs, "-D", "DEBUG") {
		t.Errorf("custom args should omit -D DEBUG when NoDebug=true: %v", feArgs)
	}
	if slices.Contains(feArgs, "-enable-implicit-dynamic") || slices.Contains(feArgs, "-enable-experimental-opaque-type-erasure") {
		t.Errorf("custom args should omit hot-patch flags when DisableHotPatch=true: %v", feArgs)
	}
	if !slices.Contains(feArgs, "-suppress-warnings") {
		t.Errorf("custom args missing -suppress-warnings: %v", feArgs)
	}
	if !containsPair(feArgs, "-target", "arm64-apple-macosx14.0") {
		t.Errorf("custom args missing -target arm64-apple-macosx14.0: %v", feArgs)
	}

	scArgs := swiftcArgs(customCfg, "/tmp/out.dylib", []string{"/tmp/a.swift"}, 0)
	if !slices.Contains(scArgs, "-O") || !slices.Contains(scArgs, "-suppress-warnings") {
		t.Errorf("swiftcArgs missing -O or -suppress-warnings: %v", scArgs)
	}
	if slices.Contains(scArgs, "-enable-implicit-dynamic") || containsPair(scArgs, "-D", "DEBUG") {
		t.Errorf("swiftcArgs should omit hot-patch and DEBUG flags: %v", scArgs)
	}
	if !containsPair(scArgs, "-target", "arm64-apple-macosx14.0") {
		t.Errorf("swiftcArgs missing -target arm64-apple-macosx14.0: %v", scArgs)
	}

	// Env var fallback for DisableHotPatch.
	t.Setenv("SWIFTPREVIEW_DISABLE_HOTPATCH", "1")
	if !effectiveDisableHotPatch(false) {
		t.Error("expected effectiveDisableHotPatch(false) == true when SWIFTPREVIEW_DISABLE_HOTPATCH=1")
	}
}

func containsPair(args []string, a, b string) bool {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == a && args[i+1] == b {
			return true
		}
	}
	return false
}
