//go:build darwin && arm64

package pure

import (
	"math"
	"testing"

	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftui/pure/internal/chartsbind"
)

func TestChart3DCustomPoseNativeAngles(t *testing.T) {
	charts := chartsbind.Default()
	if err := charts.Err(); err != nil {
		t.Fatal(err)
	}
	lib := charts.SwiftLibrary()
	pose, err := NewChart3DPose(35, -22).materialize(lib)
	if err != nil {
		t.Fatal(err)
	}
	defer pose.Close()
	// Expected radians were read by a separate Swift client from the
	// public Spatial.Angle2D properties of the native pose.
	for _, row := range []struct {
		symbol string
		want   float64
	}{
		{"$s6Charts11Chart3DPoseV7azimuthSo7SPAngleavg", 0.6108652381980153},
		{"$s6Charts11Chart3DPoseV11inclinationSo7SPAngleavg", -0.3839724354387524},
	} {
		get, err := lib.Bind(swiftcall.Plan{
			Symbol: row.symbol, Self: swiftcall.SelfPointer,
			Result: swiftcall.ResultSpec{Kind: swiftcall.ResultFloat},
		})
		if err != nil {
			t.Fatal(err)
		}
		result, err := get.ExecuteOn(pose, 0, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := math.Float64frombits(uint64(result.F[0][0])); got != row.want {
			t.Errorf("%s = %.17g, want %.17g", row.symbol, got, row.want)
		}
	}
}
