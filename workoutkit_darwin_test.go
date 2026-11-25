//go:build darwin && arm64

package swiftui_test

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftruntime"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// Produced by WorkoutPlan(.custom(CustomWorkout(activity: .running,
// location: .outdoor, displayName: "SwiftGen native workout", blocks: [])),
// id: UUID(uuidString: "01234567-89AB-CDEF-ABCD-0123456789AB")!).dataRepresentation.
const nativeWorkoutPlan = "SiQwMTIzNDU2Ny04OUFCLUNERUYtQUJDRC0wMTIzNDU2Nzg5QUJaHQglEAMaF1N3aWZ0R2VuIG5hdGl2ZSB3b3Jrb3V0wD4B0D4F"

func TestWorkoutPreviewNative(t *testing.T) {
	data, err := base64.StdEncoding.DecodeString(nativeWorkoutPlan)
	if err != nil {
		t.Fatal(err)
	}
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		plan, err := ui.DecodeWorkoutPlan(data)
		if err != nil {
			return err
		}
		defer plan.Close()
		s := ui.NewScope(lib)
		defer s.Close()
		for _, tc := range []struct {
			plan *ui.WorkoutPlan
			want string
		}{
			{plan, "Color"}, // Native macOS 26 WorkoutKit overlay result.
			{nil, "EmptyView"},
		} {
			view := ui.WorkoutPreview(tc.plan)
			result, err := ui.MaterializeView(view, s)
			if err != nil {
				return err
			}
			typ, err := result.SwiftType()
			if err != nil {
				return err
			}
			if got := typ.UnqualifiedName(); got != tc.want {
				return fmt.Errorf("workout preview type = %q, native oracle = %q", got, tc.want)
			}
			erased, err := lib.AnyView().New(result)
			if err != nil {
				return err
			}
			s.Track(erased)
		}
		stack := ui.VStack(ui.Text("Workout"), ui.WorkoutPreview(plan))
		if _, err := ui.MaterializeView(stack, s); err != nil {
			return fmt.Errorf("compose generated workout preview: %w", err)
		}
		if err := plan.Close(); err != nil {
			return err
		}
		if _, err := ui.MaterializeView(ui.WorkoutPreview(plan), s); !errors.Is(err, swiftgo.ErrClosed) {
			return fmt.Errorf("closed plan: got %v, want %v", err, swiftgo.ErrClosed)
		}
		return checkWorkoutImages()
	})
}

func TestWorkoutPlanRejectsInvalidData(t *testing.T) {
	for _, input := range [][]byte{nil, {1, 2, 3}, make([]byte, 80)} {
		p, err := ui.DecodeWorkoutPlan(input)
		if p != nil {
			_ = p.Close()
		}
		var thrown *swiftruntime.SwiftError
		if !errors.As(err, &thrown) || p != nil {
			t.Fatalf("decoded %d invalid bytes: plan=%v err=%v", len(input), p, err)
		}
	}
}

func checkWorkoutImages() error {
	var count func() uint32
	var name func(uint32) string
	purego.RegisterLibFunc(&count, purego.RTLD_DEFAULT, "_dyld_image_count")
	purego.RegisterLibFunc(&name, purego.RTLD_DEFAULT, "_dyld_get_image_name")
	var overlay bool
	for i, n := uint32(0), count(); i < n; i++ {
		path := name(i)
		overlay = overlay || strings.Contains(path, "/_WorkoutKit_SwiftUI.framework/")
		if strings.Contains(path, "libWorkoutKitSwiftUIBridge") || strings.Contains(path, "libSwiftUIBridge") {
			return fmt.Errorf("loaded a custom Swift bridge: %s", path)
		}
	}
	if !overlay {
		return fmt.Errorf("native WorkoutKit SwiftUI overlay was not loaded")
	}
	return nil
}
