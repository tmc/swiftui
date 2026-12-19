// Package hosttest finds controls in SwiftUI hosting views for macOS tests.
package hosttest

import (
	"fmt"

	"github.com/ebitengine/purego/objc"
)

// EnableAccessibility asks SwiftUI to build its in-process accessibility tree.
func EnableAccessibility() {
	app := objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication"))
	yes := objc.ID(objc.GetClass("NSNumber")).Send(objc.RegisterName("numberWithBool:"), true)
	key := objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), "AXEnhancedUserInterface")
	app.Send(objc.RegisterName("accessibilitySetValue:forAttribute:"), yes, key)
}

// Control returns the unique accessible control of the given role.
// SwiftUI lists expose the same element on the row, cell and hosting view.
func Control(view objc.ID, role string) (objc.ID, error) {
	seen := make(map[objc.ID]bool)
	var matches []objc.ID
	var visit func(objc.ID)
	visit = func(v objc.ID) {
		if v == 0 || seen[v] {
			return
		}
		seen[v] = true
		responds := func(sel objc.SEL) bool { return objc.Send[bool](v, objc.RegisterName("respondsToSelector:"), sel) }
		if sel := objc.RegisterName("accessibilityRole"); responds(sel) {
			r := v.Send(sel)
			if r != 0 && objc.Send[string](r, objc.RegisterName("UTF8String")) == role {
				matches = append(matches, v)
			}
		}
		for _, key := range []string{"accessibilityChildren", "subviews"} {
			sel := objc.RegisterName(key)
			if !responds(sel) {
				continue
			}
			children := v.Send(sel)
			for i := range objc.Send[uint](children, objc.RegisterName("count")) {
				visit(children.Send(objc.RegisterName("objectAtIndex:"), i))
			}
		}
	}
	visit(view)
	if len(matches) != 1 {
		return 0, fmt.Errorf("found %d %s controls, want 1", len(matches), role)
	}
	return matches[0], nil
}
