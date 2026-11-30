package preview

import (
	"fmt"
	"strconv"
	"strings"
)

type previewMetadata struct {
	Layout               string
	FixedWidth           float64
	FixedHeight          float64
	PreferredColorScheme string
}

// parsePreviewMetadata extracts #Preview traits (.sizeThatFitsLayout,
// .fixedLayout(width:height:)) and body modifiers (.preferredColorScheme,
// .previewLayout) from a brace-balanced #Preview source block.
func parsePreviewMetadata(block string) previewMetadata {
	var meta previewMetadata
	if block == "" {
		return meta
	}

	header, body := splitPreviewHeaderBody(block)
	headerClean := stripSwiftCommentsAndStrings(header)
	bodyClean := stripSwiftCommentsAndStrings(body)

	// Parse #Preview(traits: ...) from header.
	if hasDotMember(headerClean, "sizeThatFitsLayout") {
		meta.Layout = "sizeThatFits"
	} else if w, h, ok := parseFixedSizeCall(headerClean, ".fixedLayout("); ok {
		meta.Layout = "fixed"
		meta.FixedWidth = w
		meta.FixedHeight = h
	}

	// Fallback to .previewLayout(...) in body if header had no layout trait.
	if meta.Layout == "" {
		if l, w, h := parsePreviewLayout(bodyClean); l != "" {
			meta.Layout = l
			meta.FixedWidth = w
			meta.FixedHeight = h
		}
	}

	// Parse .preferredColorScheme(.dark / .light) from body.
	meta.PreferredColorScheme = parsePreferredColorScheme(bodyClean)
	return meta
}

func splitPreviewHeaderBody(block string) (header, body string) {
	inStr := false
	inLine := false
	blockDepth := 0
	parenDepth := 0
	for i := 0; i < len(block); i++ {
		c := block[i]
		if inLine {
			if c == '\n' {
				inLine = false
			}
			continue
		}
		if blockDepth > 0 {
			if c == '/' && i+1 < len(block) && block[i+1] == '*' {
				blockDepth++
				i++
			} else if c == '*' && i+1 < len(block) && block[i+1] == '/' {
				blockDepth--
				i++
			}
			continue
		}
		if inStr {
			if c == '\\' && i+1 < len(block) {
				i++
				continue
			}
			if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '/' && i+1 < len(block) {
			if block[i+1] == '/' {
				inLine = true
				i++
				continue
			}
			if block[i+1] == '*' {
				blockDepth = 1
				i++
				continue
			}
		}
		switch c {
		case '"':
			inStr = true
		case '(':
			parenDepth++
		case ')':
			if parenDepth > 0 {
				parenDepth--
			}
		case '{':
			if parenDepth == 0 {
				return block[:i], block[i:]
			}
		}
	}
	return block, ""
}

// stripSwiftCommentsAndStrings replaces comments and string literal contents
// with spaces while preserving line breaks and surrounding tokens.
func stripSwiftCommentsAndStrings(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	inStr := false
	inLine := false
	blockDepth := 0
	for i := 0; i < len(src); i++ {
		c := src[i]
		if inLine {
			if c == '\n' {
				inLine = false
				b.WriteByte('\n')
			}
			continue
		}
		if blockDepth > 0 {
			if c == '/' && i+1 < len(src) && src[i+1] == '*' {
				blockDepth++
				i++
			} else if c == '*' && i+1 < len(src) && src[i+1] == '/' {
				blockDepth--
				i++
			} else if c == '\n' {
				b.WriteByte('\n')
			}
			continue
		}
		if inStr {
			if c == '\\' && i+1 < len(src) {
				i++
				continue
			}
			if c == '"' {
				inStr = false
				b.WriteByte('"')
			} else if c == '\n' {
				b.WriteByte('\n')
			} else {
				b.WriteByte(' ')
			}
			continue
		}
		if c == '/' && i+1 < len(src) {
			if src[i+1] == '/' {
				inLine = true
				i++
				continue
			}
			if src[i+1] == '*' {
				blockDepth = 1
				i++
				continue
			}
		}
		if c == '"' {
			inStr = true
			b.WriteByte('"')
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

func hasDotMember(cleanSrc, member string) bool {
	needle := "." + member
	for i := 0; i < len(cleanSrc); {
		idx := strings.Index(cleanSrc[i:], needle)
		if idx < 0 {
			return false
		}
		end := i + idx + len(needle)
		if end == len(cleanSrc) || !isSwiftIdentPart(cleanSrc[end]) {
			return true
		}
		i = end
	}
	return false
}

func parseFixedSizeCall(cleanSrc, callPrefix string) (w, h float64, ok bool) {
	idx := strings.Index(cleanSrc, callPrefix)
	if idx < 0 {
		return 0, 0, false
	}
	args, found := extractParenContent(cleanSrc, idx+len(callPrefix)-1)
	if !found {
		return 0, 0, false
	}
	w, okW := parseNamedFloat(args, "width")
	h, okH := parseNamedFloat(args, "height")
	if !okW || !okH {
		return 0, 0, false
	}
	return w, h, true
}

func parsePreviewLayout(cleanSrc string) (layout string, w, h float64) {
	idx := strings.Index(cleanSrc, ".previewLayout(")
	if idx < 0 {
		return "", 0, 0
	}
	args, found := extractParenContent(cleanSrc, idx+len(".previewLayout(")-1)
	if !found {
		return "", 0, 0
	}
	if hasDotMember(args, "sizeThatFits") {
		return "sizeThatFits", 0, 0
	}
	if fw, fh, ok := parseFixedSizeCall(args, ".fixed("); ok {
		return "fixed", fw, fh
	}
	return "", 0, 0
}

func parsePreferredColorScheme(cleanSrc string) string {
	scheme := ""
	const needle = ".preferredColorScheme("
	for i := 0; i < len(cleanSrc); {
		idx := strings.Index(cleanSrc[i:], needle)
		if idx < 0 {
			break
		}
		openIdx := i + idx + len(needle) - 1
		args, found := extractParenContent(cleanSrc, openIdx)
		if !found {
			break
		}
		arg := strings.TrimSpace(args)
		if hasDotMember(arg, "dark") {
			scheme = "dark"
		} else if hasDotMember(arg, "light") {
			scheme = "light"
		}
		i = openIdx + len(args) + 2
	}
	return scheme
}

func extractParenContent(s string, openIdx int) (string, bool) {
	if openIdx < 0 || openIdx >= len(s) || s[openIdx] != '(' {
		return "", false
	}
	depth := 0
	for i := openIdx; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return s[openIdx+1 : i], true
			}
		}
	}
	return "", false
}

func parseNamedFloat(args, label string) (float64, bool) {
	needle := label + ":"
	idx := strings.Index(args, needle)
	if idx < 0 {
		return 0, false
	}
	rest := strings.TrimSpace(args[idx+len(needle):])
	end := 0
	for end < len(rest) {
		c := rest[end]
		if (c >= '0' && c <= '9') || c == '.' || c == '_' || (end == 0 && (c == '+' || c == '-')) {
			end++
			continue
		}
		break
	}
	if end == 0 {
		return 0, false
	}
	numStr := strings.ReplaceAll(rest[:end], "_", "")
	v, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// --- Legacy PreviewProvider discovery and shim synthesis (A7) ---

type previewProviderDecl struct {
	TypeName string
	Line     int
	InDebug  bool
	Items    []previewProviderItem
}

type previewProviderItem struct {
	Name                 string
	Expr                 string // non-empty when split from Group { ... }
	Line                 int
	Layout               string
	FixedWidth           float64
	FixedHeight          float64
	PreferredColorScheme string
}

type synthesizedShim struct {
	ShimLine             int
	OrigLine             int
	Layout               string
	FixedWidth           float64
	FixedHeight          float64
	PreferredColorScheme string
}

// synthesizePreviewProviderShims scans src for legacy PreviewProvider types
// and appends lightweight #Preview shims to an in-memory copy of src so they
// are discovered via PreviewRegistry without mutating files on disk.
//
// If src contains no PreviewProvider declarations, it returns (src, nil).
func synthesizePreviewProviderShims(src string, includeDebug bool) (string, []synthesizedShim) {
	decls := discoverPreviewProviders(src, includeDebug)
	if len(decls) == 0 {
		return src, nil
	}

	var b strings.Builder
	b.WriteString(src)
	if !strings.HasSuffix(src, "\n") {
		b.WriteByte('\n')
	}
	curLine := strings.Count(b.String(), "\n") + 1

	writeLine := func(s string) {
		b.WriteString(s)
		b.WriteByte('\n')
		curLine += strings.Count(s, "\n") + 1
	}

	var shims []synthesizedShim
	for _, decl := range decls {
		if decl.InDebug {
			writeLine("#if DEBUG")
		}
		hasSplitItems := len(decl.Items) > 1
		if hasSplitItems {
			writeLine(fmt.Sprintf("extension %s {", decl.TypeName))
			for idx, item := range decl.Items {
				writeLine(fmt.Sprintf("    @SwiftUI.ViewBuilder fileprivate static func __swiftuiPreviewShim_%d() -> some SwiftUI.View {", idx))
				writeLine(item.Expr)
				writeLine("    }")
			}
			writeLine("}")
		}
		for idx, item := range decl.Items {
			shimLine := curLine
			name := item.Name
			if name == "" {
				if hasSplitItems {
					name = fmt.Sprintf("%s #%d", decl.TypeName, idx+1)
				} else {
					name = decl.TypeName
				}
			}
			writeLine(fmt.Sprintf("#Preview(%q) {", name))
			if hasSplitItems {
				writeLine(fmt.Sprintf("    %s.__swiftuiPreviewShim_%d()", decl.TypeName, idx))
			} else {
				writeLine(fmt.Sprintf("    %s.previews", decl.TypeName))
			}
			writeLine("}")
			shims = append(shims, synthesizedShim{
				ShimLine:             shimLine,
				OrigLine:             item.Line,
				Layout:               item.Layout,
				FixedWidth:           item.FixedWidth,
				FixedHeight:          item.FixedHeight,
				PreferredColorScheme: item.PreferredColorScheme,
			})
		}
		if decl.InDebug {
			writeLine("#endif")
		}
	}

	return b.String(), shims
}

func discoverPreviewProviders(src string, includeDebug bool) []previewProviderDecl {
	cleaned := stripSwiftComments(src)
	lines := strings.Split(cleaned, "\n")
	// Build line-start byte offsets in cleaned (stripSwiftComments preserves '\n').
	lineOffsets := make([]int, len(lines))
	off := 0
	for i, l := range lines {
		lineOffsets[i] = off
		off += len(l) + 1
	}

	// Track #if DEBUG state per line.
	type ifFrame struct {
		isDebug bool
		inElse  bool
	}
	var ifStack []ifFrame
	isInDebug := func() (inDebug, active bool) {
		active = true
		for _, f := range ifStack {
			if f.isDebug {
				if !f.inElse {
					inDebug = true
					if !includeDebug {
						active = false
					}
				} else if includeDebug {
					active = false
				}
			}
		}
		return inDebug, active
	}

	var decls []previewProviderDecl
	braceDepth := 0
	for lineIdx := 0; lineIdx < len(lines); lineIdx++ {
		trimmed := strings.TrimSpace(lines[lineIdx])
		if strings.HasPrefix(trimmed, "#if ") || strings.HasPrefix(trimmed, "#if\t") {
			cond := strings.TrimSpace(trimmed[3:])
			ifStack = append(ifStack, ifFrame{isDebug: cond == "DEBUG"})
			continue
		}
		if strings.HasPrefix(trimmed, "#else") || strings.HasPrefix(trimmed, "#elseif") {
			if len(ifStack) > 0 {
				ifStack[len(ifStack)-1].inElse = true
			}
			continue
		}
		if strings.HasPrefix(trimmed, "#endif") {
			if len(ifStack) > 0 {
				ifStack = ifStack[:len(ifStack)-1]
			}
			continue
		}

		if braceDepth == 0 {
			inDebug, active := isInDebug()
			if active {
				if typeName, ok := matchPreviewProviderDecl(trimmed); ok {
					startOff := lineOffsets[lineIdx]
					openBrace := strings.IndexByte(cleaned[startOff:], '{')
					if openBrace >= 0 {
						openIdx := startOff + openBrace
						closeIdx := findMatchingBrace(cleaned, openIdx)
						if closeIdx > openIdx {
							body := cleaned[openIdx+1 : closeIdx]
							bodyStartLine := 1 + strings.Count(cleaned[:openIdx+1], "\n")
							items := parsePreviewProviderBody(typeName, lineIdx+1, body, bodyStartLine)
							if len(items) > 0 {
								decls = append(decls, previewProviderDecl{
									TypeName: typeName,
									Line:     lineIdx + 1,
									InDebug:  inDebug,
									Items:    items,
								})
							}
							// Advance lineIdx to the closing brace line.
							endLineIdx := strings.Count(cleaned[:closeIdx], "\n")
							lineIdx = endLineIdx
							continue
						}
					}
				}
			}
		}

		braceDepth += countBracesOutsideStrings(trimmed)
		if braceDepth < 0 {
			braceDepth = 0
		}
	}
	return decls
}

func matchPreviewProviderDecl(trimmedLine string) (string, bool) {
	if !strings.Contains(trimmedLine, "PreviewProvider") {
		return "", false
	}
	tokens := tokenizeHeaderWords(trimmedLine)
	for i := 0; i+1 < len(tokens); i++ {
		if tokens[i] == "struct" || tokens[i] == "enum" || tokens[i] == "class" {
			name := tokens[i+1]
			// Check that "PreviewProvider" appears as a conformance token after ':'.
			colonIdx := strings.IndexByte(trimmedLine, ':')
			if colonIdx < 0 {
				return "", false
			}
			rest := trimmedLine[colonIdx+1:]
			if brace := strings.IndexByte(rest, '{'); brace >= 0 {
				rest = rest[:brace]
			}
			for _, tok := range tokenizeHeaderWords(rest) {
				if tok == "PreviewProvider" {
					return name, true
				}
			}
		}
	}
	return "", false
}

func tokenizeHeaderWords(s string) []string {
	var out []string
	for i := 0; i < len(s); {
		if !isSwiftIdentStart(s[i]) {
			i++
			continue
		}
		j := i + 1
		for j < len(s) && isSwiftIdentPart(s[j]) {
			j++
		}
		out = append(out, s[i:j])
		i = j
	}
	return out
}

func parsePreviewProviderBody(typeName string, declLine int, body string, bodyStartLine int) []previewProviderItem {
	// Find `static var previews` inside the PreviewProvider body.
	previewsIdx := findPreviewsVarBody(body)
	if previewsIdx < 0 {
		return nil
	}
	closeIdx := findMatchingBrace(body, previewsIdx)
	if closeIdx <= previewsIdx {
		return nil
	}
	inner := body[previewsIdx+1 : closeIdx]
	innerStartLine := bodyStartLine + strings.Count(body[:previewsIdx+1], "\n")

	// Check if inner is a single `Group { ... }` with optional trailing modifiers.
	if items, ok := trySplitGroupPreviews(typeName, inner, innerStartLine); ok && len(items) > 0 {
		return items
	}

	// Single preview item (uses TypeName.previews directly).
	cleanInner := stripSwiftCommentsAndStrings(inner)
	layout, fw, fh := parsePreviewLayout(cleanInner)
	scheme := parsePreferredColorScheme(cleanInner)
	name := parsePreviewDisplayName(inner)
	if name == "" {
		name = typeName
	}
	return []previewProviderItem{{
		Name:                 name,
		Line:                 declLine,
		Layout:               layout,
		FixedWidth:           fw,
		FixedHeight:          fh,
		PreferredColorScheme: scheme,
	}}
}

func findPreviewsVarBody(body string) int {
	for i := 0; i < len(body); {
		idx := strings.Index(body[i:], "previews")
		if idx < 0 {
			return -1
		}
		pos := i + idx
		beforeOK := pos == 0 || !isSwiftIdentPart(body[pos-1])
		afterPos := pos + len("previews")
		afterOK := afterPos == len(body) || !isSwiftIdentPart(body[afterPos])
		if beforeOK && afterOK {
			// Verify `var` precedes `previews` on the same line.
			lineStart := strings.LastIndexByte(body[:pos], '\n') + 1
			prefix := body[lineStart:pos]
			if strings.Contains(prefix, "var") {
				if brace := strings.IndexByte(body[afterPos:], '{'); brace >= 0 {
					return afterPos + brace
				}
			}
		}
		i = afterPos
	}
	return -1
}

func trySplitGroupPreviews(typeName, inner string, innerStartLine int) ([]previewProviderItem, bool) {
	trimmed := strings.TrimSpace(inner)
	if !strings.HasPrefix(trimmed, "Group") {
		return nil, false
	}
	// Ensure "Group" is followed by whitespace or '{'.
	afterGroup := trimmed[len("Group"):]
	if len(afterGroup) == 0 || (afterGroup[0] != '{' && afterGroup[0] != ' ' && afterGroup[0] != '\t' && afterGroup[0] != '\n' && afterGroup[0] != '\r') {
		return nil, false
	}
	groupPos := strings.Index(inner, "Group")
	openBraceRel := strings.IndexByte(inner[groupPos+len("Group"):], '{')
	if openBraceRel < 0 {
		return nil, false
	}
	openIdx := groupPos + len("Group") + openBraceRel
	closeIdx := findMatchingBrace(inner, openIdx)
	if closeIdx <= openIdx {
		return nil, false
	}

	// Trailing text after `Group { ... }` may contain default modifiers (e.g. .preferredColorScheme(.dark)).
	trailing := strings.TrimSpace(inner[closeIdx+1:])
	if trailing != "" && !strings.HasPrefix(trailing, ".") {
		// Another sibling view after Group; don't split.
		return nil, false
	}
	trailingClean := stripSwiftCommentsAndStrings(trailing)
	defaultLayout, defaultW, defaultH := parsePreviewLayout(trailingClean)
	defaultScheme := parsePreferredColorScheme(trailingClean)

	groupBody := inner[openIdx+1 : closeIdx]
	groupStartLine := innerStartLine + strings.Count(inner[:openIdx+1], "\n")

	exprs, lines, ok := splitViewBuilderChildren(groupBody, groupStartLine)
	if !ok || len(exprs) <= 1 {
		return nil, false
	}

	items := make([]previewProviderItem, 0, len(exprs))
	for i, expr := range exprs {
		cleanExpr := stripSwiftCommentsAndStrings(expr)
		layout, fw, fh := parsePreviewLayout(cleanExpr)
		if layout == "" {
			layout, fw, fh = defaultLayout, defaultW, defaultH
		}
		scheme := parsePreferredColorScheme(cleanExpr)
		if scheme == "" {
			scheme = defaultScheme
		}
		name := parsePreviewDisplayName(expr)
		if name == "" {
			name = fmt.Sprintf("%s #%d", typeName, i+1)
		}
		items = append(items, previewProviderItem{
			Name:                 name,
			Expr:                 expr,
			Line:                 lines[i],
			Layout:               layout,
			FixedWidth:           fw,
			FixedHeight:          fh,
			PreferredColorScheme: scheme,
		})
	}
	return items, true
}

func splitViewBuilderChildren(groupBody string, startLine int) (exprs []string, exprLines []int, ok bool) {
	rawLines := strings.Split(groupBody, "\n")
	var cur []string
	curStartLine := 0
	braceDepth, parenDepth, bracketDepth := 0, 0, 0

	flush := func() {
		if len(cur) == 0 {
			return
		}
		text := strings.TrimSpace(strings.Join(cur, "\n"))
		if text != "" {
			exprs = append(exprs, text)
			exprLines = append(exprLines, curStartLine)
		}
		cur = nil
	}

	for idx, raw := range rawLines {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			if len(cur) > 0 {
				cur = append(cur, raw)
			}
			continue
		}
		atTop := braceDepth == 0 && parenDepth == 0 && bracketDepth == 0
		if atTop {
			// Bail out on control flow or local bindings so we fall back safely to TypeName.previews.
			firstWord := firstIdentWord(trimmed)
			switch firstWord {
			case "if", "else", "switch", "for", "while", "let", "var", "return", "guard":
				return nil, nil, false
			}
			isContinuation := strings.HasPrefix(trimmed, ".") ||
				strings.HasPrefix(trimmed, ")") ||
				strings.HasPrefix(trimmed, "]") ||
				strings.HasPrefix(trimmed, "}") ||
				strings.HasPrefix(trimmed, "{")
			if !isContinuation && len(cur) > 0 {
				flush()
			}
			if len(cur) == 0 {
				curStartLine = startLine + idx
			}
		}
		cur = append(cur, raw)

		db, dp, dk := countDelimsOutsideStrings(trimmed)
		braceDepth += db
		parenDepth += dp
		bracketDepth += dk
		if braceDepth < 0 || parenDepth < 0 || bracketDepth < 0 {
			return nil, nil, false
		}
	}
	flush()
	if braceDepth != 0 || parenDepth != 0 || bracketDepth != 0 {
		return nil, nil, false
	}
	return exprs, exprLines, true
}

func firstIdentWord(s string) string {
	if len(s) == 0 || !isSwiftIdentStart(s[0]) {
		return ""
	}
	i := 1
	for i < len(s) && isSwiftIdentPart(s[i]) {
		i++
	}
	return s[:i]
}

func parsePreviewDisplayName(src string) string {
	const needle = ".previewDisplayName("
	idx := strings.Index(src, needle)
	if idx < 0 {
		return ""
	}
	rest := strings.TrimSpace(src[idx+len(needle):])
	if len(rest) == 0 || rest[0] != '"' {
		return ""
	}
	var b strings.Builder
	for i := 1; i < len(rest); i++ {
		c := rest[i]
		if c == '\\' && i+1 < len(rest) {
			i++
			switch rest[i] {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte(rest[i])
			}
			continue
		}
		if c == '"' {
			return b.String()
		}
		b.WriteByte(c)
	}
	return ""
}

func findMatchingBrace(s string, openIdx int) int {
	if openIdx < 0 || openIdx >= len(s) || s[openIdx] != '{' {
		return -1
	}
	depth := 0
	inStr := false
	for i := openIdx; i < len(s); i++ {
		c := s[i]
		if inStr {
			if c == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if c == '"' {
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func countBracesOutsideStrings(s string) int {
	db, _, _ := countDelimsOutsideStrings(s)
	return db
}

func countDelimsOutsideStrings(s string) (braces, parens, brackets int) {
	inStr := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inStr {
			if c == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if c == '"' {
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case '{':
			braces++
		case '}':
			braces--
		case '(':
			parens++
		case ')':
			parens--
		case '[':
			brackets++
		case ']':
			brackets--
		}
	}
	return braces, parens, brackets
}
