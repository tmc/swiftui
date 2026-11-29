package preview

import (
	"strconv"
	"strings"
)

// Diagnostic represents a single compiler diagnostic emitted by swift-frontend
// or swiftc, with optional source context and an actionable macOS/SwiftUI hint.
type Diagnostic struct {
	File       string
	Line       int
	Column     int
	Severity   string
	Message    string
	SourceLine string
	Caret      string
	Hint       string
}

var diagSeverities = []string{
	": error: ",
	": warning: ",
	": note: ",
	": remark: ",
}

// ParseDiagnostics parses standard swift-frontend and swiftc diagnostic output
// into structured [Diagnostic] values and attaches actionable macOS/SwiftUI
// hints for common preview pitfalls.
func ParseDiagnostics(compilerOutput string) []Diagnostic {
	if strings.TrimSpace(compilerOutput) == "" {
		return nil
	}
	normalized := strings.ReplaceAll(compilerOutput, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var out []Diagnostic
	for i := 0; i < len(lines); {
		d, ok := parseDiagHeader(lines[i])
		if !ok {
			i++
			continue
		}
		i++

		// Consume optional context lines (Swift 6 gutter lines or classic
		// source + caret lines) until the next diagnostic header.
		sawGutter := false
		for i < len(lines) {
			line := lines[i]
			if _, nextIsHeader := parseDiagHeader(line); nextIsHeader {
				break
			}
			if lineNum, code, isCodeGutter := parseGutterCodeLine(line); isCodeGutter {
				sawGutter = true
				if lineNum == d.Line && d.SourceLine == "" {
					d.SourceLine = code
				}
				i++
				continue
			}
			if ann, isAnnGutter := parseGutterAnnotationLine(line); isAnnGutter {
				sawGutter = true
				if d.Caret == "" {
					d.Caret = ann
				}
				i++
				continue
			}
			if sawGutter {
				break
			}
			if strings.TrimSpace(line) == "" {
				i++
				break
			}
			if d.SourceLine == "" {
				d.SourceLine = line
				i++
				continue
			}
			if d.Caret == "" && isCaretLine(line) {
				d.Caret = line
				i++
				continue
			}
			break
		}

		d.Hint = diagnosticHint(d)
		out = append(out, d)
	}
	return out
}

func parseDiagHeader(line string) (Diagnostic, bool) {
	if line == "" || line[0] == ' ' || line[0] == '\t' {
		return Diagnostic{}, false
	}
	bestIdx := -1
	bestSep := ""
	for _, sep := range diagSeverities {
		idx := strings.Index(line, sep)
		if idx > 0 && (bestIdx < 0 || idx < bestIdx) {
			bestIdx = idx
			bestSep = sep
		}
	}
	if bestIdx < 0 {
		return Diagnostic{}, false
	}

	loc := line[:bestIdx]
	severity := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(bestSep, ": "), ": "))
	message := strings.TrimSpace(line[bestIdx+len(bestSep):])

	file, lineNum, colNum, ok := parseDiagLocation(loc)
	if !ok {
		return Diagnostic{}, false
	}
	return Diagnostic{
		File:     file,
		Line:     lineNum,
		Column:   colNum,
		Severity: severity,
		Message:  message,
	}, true
}

func parseDiagLocation(loc string) (file string, lineNum, colNum int, ok bool) {
	lastColon := strings.LastIndexByte(loc, ':')
	if lastColon <= 0 {
		return "", 0, 0, false
	}
	n1, err := strconv.Atoi(loc[lastColon+1:])
	if err != nil || n1 < 0 {
		return "", 0, 0, false
	}
	rest := loc[:lastColon]
	prevColon := strings.LastIndexByte(rest, ':')
	if prevColon > 0 {
		if n0, err := strconv.Atoi(rest[prevColon+1:]); err == nil && n0 > 0 {
			return rest[:prevColon], n0, n1, true
		}
	}
	if n1 <= 0 {
		return "", 0, 0, false
	}
	return rest, n1, 0, true
}

// parseGutterCodeLine parses Swift 6 gutter lines such as "6 |     .padding(8)".
func parseGutterCodeLine(line string) (lineNum int, code string, ok bool) {
	pipe := strings.Index(line, " | ")
	if pipe <= 0 {
		return 0, "", false
	}
	numStr := strings.TrimSpace(line[:pipe])
	if numStr == "" {
		return 0, "", false
	}
	n, err := strconv.Atoi(numStr)
	if err != nil || n <= 0 {
		return 0, "", false
	}
	return n, line[pipe+3:], true
}

// parseGutterAnnotationLine parses Swift 6 gutter annotation lines such as
// "  |          `- error: ..." or "  |          ^~~~~".
func parseGutterAnnotationLine(line string) (annotation string, ok bool) {
	pipe := strings.Index(line, "| ")
	if pipe < 0 {
		return "", false
	}
	if strings.TrimSpace(line[:pipe]) != "" {
		return "", false
	}
	ann := strings.TrimRight(line[pipe+2:], " \t")
	if strings.TrimSpace(ann) == "" {
		return "", false
	}
	return ann, true
}

func isCaretLine(line string) bool {
	hasMarker := false
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case ' ', '\t':
		case '^', '~':
			hasMarker = true
		default:
			return false
		}
	}
	return hasMarker
}

func diagnosticHint(d Diagnostic) string {
	combined := d.Message + "\n" + d.SourceLine

	// 1. iOS-only navigation bar / UIKit modifiers on macOS.
	for _, sym := range []string{
		"navigationBarTitleDisplayMode",
		"navigationBarItems",
		"navigationBarHidden",
		"navigationBarBackButtonHidden",
		"statusBarHidden",
	} {
		if strings.Contains(combined, sym) {
			return "iOS-only navigation bar modifier; omit on macOS or guard with #if os(iOS)."
		}
	}

	for _, sym := range []string{
		"UIKit",
		"UIColor",
		"UIImage",
		"UIFont",
		"UIViewRepresentable",
		"UIView",
		"UIScreen",
		"UIApplication",
	} {
		if strings.Contains(combined, sym) {
			return "UIKit is unavailable on macOS; use SwiftUI types or AppKit (NSColor/NSImage/NSViewRepresentable) guarded with #if canImport(AppKit)."
		}
	}

	if strings.Contains(combined, "insetGrouped") || strings.Contains(combined, "InsetGroupedListStyle") ||
		strings.Contains(combined, "GroupedListStyle") {
		return "InsetGrouped/Grouped ListStyle is iOS-only; use .listStyle(.inset) or .listStyle(.sidebar) on macOS."
	}

	for _, sym := range []string{
		"fullScreenCover",
		"keyboardType",
		"textInputAutocapitalization",
		"pageTabViewStyle",
		"indexViewStyle",
	} {
		if strings.Contains(combined, sym) {
			return "iOS-only SwiftUI modifier; use a macOS equivalent (such as .sheet) or guard with #if os(iOS)."
		}
	}

	// 2. Swift Charts traps: missing import Charts, or log scale with 0.
	if strings.Contains(combined, "chartYScale") || strings.Contains(combined, "chartXScale") {
		if strings.Contains(combined, ".log") {
			return "Logarithmic chart scales require strictly positive (> 0) domain and data values; clamp zeros or use .linear."
		}
	}

	if strings.Contains(d.Message, "cannot find") {
		for _, chartSym := range []string{
			"'Chart'",
			"'BarMark'",
			"'LineMark'",
			"'AreaMark'",
			"'PointMark'",
			"'RuleMark'",
			"'SectorMark'",
			"'RectangleMark'",
			"'PlottableValue'",
			"'AxisMarks'",
		} {
			if strings.Contains(d.Message, chartSym) {
				return "Add 'import Charts' at the top of the file to use Swift Charts views and marks."
			}
		}

		for _, swiftUISym := range []string{
			"'Text'",
			"'VStack'",
			"'HStack'",
			"'ZStack'",
			"'View'",
			"'Color'",
		} {
			if strings.Contains(d.Message, swiftUISym) {
				return "Add 'import SwiftUI' at the top of the file."
			}
		}
	}

	// 3. @State inside #Preview needing @Previewable @State or a wrapper struct.
	if strings.Contains(combined, "@State") &&
		(strings.Contains(combined, "#Preview") ||
			strings.Contains(d.Message, "@Previewable") ||
			strings.Contains(d.Message, "property wrapper") ||
			strings.Contains(d.Message, "cannot use mutating") ||
			strings.Contains(d.Message, "local variable")) {
		return "Use '@Previewable @State' inside #Preview (macOS 14+/Swift 5.9+) or wrap stateful preview content in a helper View struct."
	}
	if strings.Contains(d.Message, "Previewable") {
		return "Use '@Previewable @State' inside #Preview (macOS 14+/Swift 5.9+) or wrap stateful preview content in a helper View struct."
	}

	// 4. Picker(.segmented) offscreen clipping / sizing hint on macOS.
	if strings.Contains(combined, ".segmented") || strings.Contains(combined, "SegmentedPickerStyle") {
		return "On macOS, Picker with .pickerStyle(.segmented) should specify an explicit frame width or .labelsHidden() when rendered offscreen to avoid clipping."
	}

	return ""
}
