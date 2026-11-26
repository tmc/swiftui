//go:build darwin && arm64

package charts3d_test

import (
	"fmt"
	"math"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts3d"
)

func TestChart3DCameraAndScales(t *testing.T) {
	runOnMain(t, func() error {
		chart := charts3d.PointChart("x", 1.5, "y", 2, "z", 2.5).View()
		zeroToFive := &charts3d.NumericDomain{Lower: 0, Upper: 5}
		for _, row := range []struct {
			name string
			view ui.View
		}{
			{"pose", chart.Apply(charts3d.WithPose(charts3d.NewPose(35, -22)))},
			{"perspective", chart.Apply(charts3d.WithCameraProjection(charts3d.CameraProjectionPerspective))},
			{"automatic projection", chart.Apply(charts3d.WithCameraProjection(charts3d.CameraProjectionAutomatic))},
			{"orthographic", chart.Apply(charts3d.WithCameraProjection(charts3d.CameraProjectionOrthographic))},
			{"unspecified projection", chart.Apply(charts3d.WithCameraProjection(-1))},
			{"default pose", chart.Apply(charts3d.WithPose(charts3d.PoseDefault))},
			{"front pose", chart.Apply(charts3d.WithPose(charts3d.PoseFront))},
			{"back pose", chart.Apply(charts3d.WithPose(charts3d.PoseBack))},
			{"top pose", chart.Apply(charts3d.WithPose(charts3d.PoseTop))},
			{"bottom pose", chart.Apply(charts3d.WithPose(charts3d.PoseBottom))},
			{"left pose", chart.Apply(charts3d.WithPose(charts3d.PoseLeft))},
			{"right pose", chart.Apply(charts3d.WithPose(charts3d.PoseRight))},
			{"x log", chart.Apply(charts3d.XScale(&charts3d.NumericDomain{Lower: 1, Upper: 5}, charts3d.ScaleLog))},
			{"y power", chart.Apply(charts3d.YScale(zeroToFive, charts3d.ScalePower(2)))},
			{"z automatic", chart.Apply(charts3d.ZScale(zeroToFive, charts3d.ScaleAutomatic))},
			{"x linear", chart.Apply(charts3d.XScale(nil, charts3d.ScaleLinear))},
			{"y automatic", chart.Apply(charts3d.YScale(nil, charts3d.ScaleAutomatic))},
			{"y square root", chart.Apply(charts3d.YScale(zeroToFive, charts3d.ScaleSquareRoot))},
			{"z symmetric log", chart.Apply(charts3d.ZScale(zeroToFive, charts3d.ScaleSymmetricLog(1)))},
			{"z without domain", chart.Apply(charts3d.ZScale(nil, charts3d.ScaleLog))},
		} {
			host, err := ui.NewHost(func() ui.Viewable { return row.view.FrameSize(240, 180) })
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
		for _, d := range []charts3d.NumericDomain{{Lower: 5, Upper: 1}, {Lower: math.NaN(), Upper: 1}} {
			host, err := ui.NewHost(func() ui.Viewable { return chart.Apply(charts3d.XScale(&d, charts3d.ScaleAutomatic)) })
			if err == nil {
				host.Close()
				return fmt.Errorf("accepted invalid domain: %v", d)
			}
		}
		return nil
	})
}
