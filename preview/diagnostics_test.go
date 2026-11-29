package preview_test

import (
	"strings"
	"testing"

	"github.com/tmc/swiftui/preview"
)

func TestParseDiagnosticsClassicFormat(t *testing.T) {
	const raw = `/Users/dev/My App/Card.swift:12:10: error: value of type 'some View' has no member 'navigationBarTitleDisplayMode'
        .navigationBarTitleDisplayMode(.inline)
         ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~
/Users/dev/My App/Card.swift:12:10: note: did you mean 'navigationTitle'?
        .navigationBarTitleDisplayMode(.inline)
         ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~
/Users/dev/My App/Card.swift:20:5: warning: result of call to 'padding' is unused
    Text("hi").padding()
    ^~~~~~~~~~~~~~~~~~~~
`

	diags := preview.ParseDiagnostics(raw)
	if len(diags) != 3 {
		t.Fatalf("got %d diagnostics, want 3: %+v", len(diags), diags)
	}

	d0 := diags[0]
	if d0.File != "/Users/dev/My App/Card.swift" || d0.Line != 12 || d0.Column != 10 {
		t.Errorf("d0 loc = %s:%d:%d, want /Users/dev/My App/Card.swift:12:10", d0.File, d0.Line, d0.Column)
	}
	if d0.Severity != "error" {
		t.Errorf("d0.Severity = %q, want error", d0.Severity)
	}
	if !strings.Contains(d0.SourceLine, ".navigationBarTitleDisplayMode(.inline)") {
		t.Errorf("d0.SourceLine = %q", d0.SourceLine)
	}
	if !strings.Contains(d0.Caret, "^~~~") {
		t.Errorf("d0.Caret = %q", d0.Caret)
	}
	if !strings.Contains(d0.Hint, "iOS-only") {
		t.Errorf("d0.Hint = %q, want iOS-only hint", d0.Hint)
	}

	if diags[1].Severity != "note" {
		t.Errorf("d1.Severity = %q, want note", diags[1].Severity)
	}
	if diags[2].Severity != "warning" || diags[2].Line != 20 || diags[2].Column != 5 {
		t.Errorf("d2 = %+v, want warning at 20:5", diags[2])
	}
}

func TestParseDiagnosticsSwift6GutterFormat(t *testing.T) {
	raw := "/tmp/ChartPreview.swift:6:5: error: cannot find 'Chart' in scope\n" +
		"4 | #Preview {\n" +
		"5 |     VStack {\n" +
		"6 |         Chart {\n" +
		"  |         `- error: cannot find 'Chart' in scope\n" +
		"7 |             BarMark(x: .value(\"A\", 1), y: .value(\"B\", 2))\n" +
		"8 |         }\n"

	diags := preview.ParseDiagnostics(raw)
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1: %+v", len(diags), diags)
	}
	d := diags[0]
	if d.File != "/tmp/ChartPreview.swift" || d.Line != 6 || d.Column != 5 {
		t.Errorf("loc = %s:%d:%d", d.File, d.Line, d.Column)
	}
	if d.Severity != "error" {
		t.Errorf("Severity = %q, want error", d.Severity)
	}
	if strings.TrimSpace(d.SourceLine) != "Chart {" {
		t.Errorf("SourceLine = %q, want %q", d.SourceLine, "Chart {")
	}
	if !strings.Contains(d.Caret, "`- error:") {
		t.Errorf("Caret = %q, want gutter annotation", d.Caret)
	}
	if !strings.Contains(d.Hint, "import Charts") {
		t.Errorf("Hint = %q, want import Charts hint", d.Hint)
	}
}

func TestParseDiagnosticsHints(t *testing.T) {
	tests := []struct {
		name     string
		output   string
		wantHint string
	}{
		{
			name: "ios_navigation_bar",
			output: `/tmp/A.swift:5:6: error: value of type 'Text' has no member 'navigationBarTitleDisplayMode'
    .navigationBarTitleDisplayMode(.inline)
     ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~`,
			wantHint: "iOS-only",
		},
		{
			name: "uikit_unavailable",
			output: `/tmp/A.swift:1:8: error: no such module 'UIKit'
import UIKit
       ^`,
			wantHint: "UIKit is unavailable on macOS",
		},
		{
			name: "charts_log_scale",
			output: `/tmp/A.swift:10:6: warning: logarithmic scale domain includes 0
    .chartYScale(type: .log)
     ^~~~~~~~~~~~~~~~~~~~~~~`,
			wantHint: "strictly positive",
		},
		{
			name: "missing_import_charts",
			output: `/tmp/A.swift:8:5: error: cannot find 'BarMark' in scope
    BarMark(x: .value("X", 1), y: .value("Y", 2))
    ^~~~~~~`,
			wantHint: "import Charts",
		},
		{
			name: "state_in_preview",
			output: `/tmp/A.swift:4:5: error: '@Previewable' can only be applied to a local variable in a #Preview
    @State var count = 0
    ^~~~~~`,
			wantHint: "@Previewable @State",
		},
		{
			name: "segmented_picker",
			output: `/tmp/A.swift:9:10: warning: segmented picker clipping
        .pickerStyle(.segmented)
         ^~~~~~~~~~~~~~~~~~~~~~~`,
			wantHint: "offscreen",
		},
		{
			name:     "empty_output",
			output:   "   \n\n  ",
			wantHint: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			diags := preview.ParseDiagnostics(tc.output)
			if tc.wantHint == "" {
				if len(diags) != 0 {
					t.Fatalf("got %d diagnostics, want 0", len(diags))
				}
				return
			}
			if len(diags) != 1 {
				t.Fatalf("got %d diagnostics, want 1", len(diags))
			}
			if !strings.Contains(diags[0].Hint, tc.wantHint) {
				t.Errorf("Hint = %q, want substring %q", diags[0].Hint, tc.wantHint)
			}
		})
	}
}
