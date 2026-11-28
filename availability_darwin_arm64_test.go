//go:build darwin && arm64

package swiftui

import (
	"errors"
	"testing"
)

func TestParseOSVersion(t *testing.T) {
	cases := []struct {
		in   string
		want osVersion
		ok   bool
	}{
		{"15.1", osVersion{15, 1, 0}, true},
		{"15.1.2", osVersion{15, 1, 2}, true},
		{"26.0", osVersion{26, 0, 0}, true},
		{"26", osVersion{26, 0, 0}, true},
		{" 26.1.3 \n", osVersion{26, 1, 3}, true},
		{"", osVersion{}, false},
		{"bad", osVersion{}, false},
		{"15.-1", osVersion{}, false},
		{"15.1.2.3", osVersion{}, false},
	}
	for _, tc := range cases {
		got, ok := parseOSVersion(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("parseOSVersion(%q) = (%+v, %v), want (%+v, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestFeatureAvailableMatrix(t *testing.T) {
	v14 := osVersion{14, 7, 0}
	v150 := osVersion{15, 0, 0}
	v151 := osVersion{15, 1, 0}
	v260 := osVersion{26, 0, 0}

	cases := []struct {
		name string
		v    osVersion
		f    Feature
		want bool
	}{
		{"14.7/popover", v14, FeaturePopover, false},
		{"14.7/workoutkit", v14, FeatureWorkoutKit, false},
		{"14.7/liquidglass", v14, FeatureLiquidGlass, false},
		{"15.0/popover", v150, FeaturePopover, false},
		{"15.0/workoutkit", v150, FeatureWorkoutKit, true},
		{"15.0/liquidglass", v150, FeatureLiquidGlass, false},
		{"15.1/popover", v151, FeaturePopover, true},
		{"15.1/workoutkit", v151, FeatureWorkoutKit, true},
		{"15.1/chart3d", v151, FeatureChart3D, false},
		{"26.0/popover", v260, FeaturePopover, true},
		{"26.0/workoutkit", v260, FeatureWorkoutKit, true},
		{"26.0/liquidglass", v260, FeatureLiquidGlass, true},
		{"26.0/chart3d", v260, FeatureChart3D, true},
		{"26.0/webpage", v260, FeatureWebPage, true},
		{"26.0/zero", v260, Feature(0), false},
		{"26.0/unknown", v260, Feature(255), false},
	}
	for _, tc := range cases {
		if got := featureAvailable(tc.v, tc.f); got != tc.want {
			t.Errorf("%s: featureAvailable(%+v, %v) = %v, want %v", tc.name, tc.v, tc.f, got, tc.want)
		}
	}
}

func TestAvailableAndWhenAvailable(t *testing.T) {
	if v := cachedOSVersion(); v.major <= 0 {
		t.Fatalf("cachedOSVersion() = %+v, want positive major version on darwin", v)
	}
	if Available(Feature(0)) {
		t.Fatalf("Available(Feature(0)) = true, want false")
	}
	if Available(Feature(255)) {
		t.Fatalf("Available(Feature(255)) = true, want false")
	}
	if ErrUnavailable == nil || ErrUnavailable.Error() == "" {
		t.Fatalf("ErrUnavailable must be non-empty")
	}

	var modCalled, fallbackCalled bool
	mod := Modifier(func(v View) View {
		modCalled = true
		return v
	})
	fallback := Modifier(func(v View) View {
		fallbackCalled = true
		return v
	})

	base := Text("hello")
	_ = base.WhenAvailable(Feature(255), mod, fallback)
	if modCalled || !fallbackCalled {
		t.Fatalf("unavailable feature: modCalled=%v fallbackCalled=%v, want false/true", modCalled, fallbackCalled)
	}

	// Nil fallback leaves view unchanged without panicking.
	if out := base.WhenAvailable(Feature(255), mod, nil); out.IsEmpty() {
		t.Fatalf("nil fallback returned empty view")
	}

	// Known feature (WorkoutKit is available on macOS 15+).
	if Available(FeatureWorkoutKit) {
		modCalled, fallbackCalled = false, false
		_ = base.WhenAvailable(FeatureWorkoutKit, mod, fallback)
		if !modCalled || fallbackCalled {
			t.Fatalf("available feature: modCalled=%v fallbackCalled=%v, want true/false", modCalled, fallbackCalled)
		}
		if out := base.WhenAvailable(FeatureWorkoutKit, nil, fallback); out.IsEmpty() {
			t.Fatalf("nil mod returned empty view")
		}
	}
}

func TestAvailabilityGuardsReturnErrUnavailable(t *testing.T) {
	orig := currentOSVersion
	currentOSVersion = func() osVersion { return osVersion{14, 7, 0} }
	t.Cleanup(func() { currentOSVersion = orig })

	presented := NewState(false)
	ns := NewNamespace()
	defer ns.Close()

	cases := []struct {
		name string
		view View
	}{
		{"GlassEffect", Text("x").GlassEffect()},
		{"GlassEffectWith", Text("x").GlassEffectWith(GlassClear().Shape(GlassShapeCapsule, 0))},
		{"GlassEffectTransition", Text("x").GlassEffectTransition(GlassEffectTransitionMaterialize)},
		{"GlassEffectContainer", GlassEffectContainer(Text("x"))},
		{"GlassButtonStyle", Button("x", nil).GlassButtonStyle(GlassRegular())},
		{"GlassProminentButtonStyle", Button("x", nil).GlassProminentButtonStyle()},
		{"GlassEffectID", Text("x").GlassEffectID("id", ns)},
		{"GlassEffectUnion", Text("x").GlassEffectUnion("id", ns)},
		{"Popover", Text("x").Popover(presented.Binding(), Text("pop"))},
	}
	scope := new(Scope)
	for _, tc := range cases {
		if _, err := tc.view.build(scope); !errors.Is(err, ErrUnavailable) {
			t.Errorf("%s: got err=%v, want errors.Is(_, ErrUnavailable)", tc.name, err)
		}
	}
}
