//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"math"
	"testing"

	ui "github.com/tmc/swiftui/pure"
)

func TestChart3DCameraAndScales(t *testing.T) {
	runOnMain(t, func() error {
		chart := ui.PointChart3D("x", 1.5, "y", 2, "z", 2.5)
		zeroToFive := &ui.Chart3DNumericDomain{Lower: 0, Upper: 5}
		for _, row := range []struct {
			name string
			view ui.View
		}{
			{"pose", chart.Chart3DPose(ui.NewChart3DPose(35, -22))},
			{"perspective", chart.Chart3DCameraProjection(ui.CameraProjectionPerspective)},
			{"automatic projection", chart.Chart3DCameraProjection(ui.CameraProjectionAutomatic)},
			{"orthographic", chart.Chart3DCameraProjection(ui.CameraProjectionOrthographic)},
			{"unspecified projection", chart.Chart3DCameraProjection(-1)},
			{"default pose", chart.Chart3DPose(ui.Chart3DPoseDefault)},
			{"front pose", chart.Chart3DPose(ui.Chart3DPoseFront)},
			{"back pose", chart.Chart3DPose(ui.Chart3DPoseBack)},
			{"top pose", chart.Chart3DPose(ui.Chart3DPoseTop)},
			{"bottom pose", chart.Chart3DPose(ui.Chart3DPoseBottom)},
			{"left pose", chart.Chart3DPose(ui.Chart3DPoseLeft)},
			{"right pose", chart.Chart3DPose(ui.Chart3DPoseRight)},
			{"x log", chart.ChartXScale(&ui.Chart3DNumericDomain{Lower: 1, Upper: 5}, ui.Chart3DScaleLog)},
			{"y power", chart.ChartYScale(zeroToFive, ui.Chart3DScalePower(2))},
			{"z automatic", chart.ChartZScale(zeroToFive, ui.Chart3DScaleAutomatic)},
			{"x linear", chart.ChartXScale(nil, ui.Chart3DScaleLinear)},
			{"y automatic", chart.ChartYScale(nil, ui.Chart3DScaleAutomatic)},
			{"y square root", chart.ChartYScale(zeroToFive, ui.Chart3DScaleSquareRoot)},
			{"z symmetric log", chart.ChartZScale(zeroToFive, ui.Chart3DScaleSymmetricLog(1))},
			{"z without domain", chart.ChartZScale(nil, ui.Chart3DScaleLog)},
		} {
			host, err := ui.NewHost(nil, func() ui.Viewable { return row.view.FrameSize(240, 180) })
			if err != nil {
				return fmt.Errorf("%s: %w", row.name, err)
			}
			size, err := host.FittingSize()
			closeErr := host.Close()
			if err != nil {
				return fmt.Errorf("%s fitting size: %w", row.name, err)
			}
			if closeErr != nil {
				return closeErr
			}
			if size.Width != 240 || size.Height != 180 {
				return fmt.Errorf("%s fitting size = %v", row.name, size)
			}
			t.Logf("%s %gx%g", row.name, size.Width, size.Height)
		}
		for _, d := range []ui.Chart3DNumericDomain{{Lower: 5, Upper: 1}, {Lower: math.NaN(), Upper: 1}} {
			host, err := ui.NewHost(nil, func() ui.Viewable { return chart.ChartXScale(&d, ui.Chart3DScaleAutomatic) })
			if err == nil {
				host.Close()
				return fmt.Errorf("accepted invalid domain: %v", d)
			}
		}
		return nil
	})
}
