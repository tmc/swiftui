//go:build darwin && arm64

// Command chart3d displays mixed 3D marks and a Go-driven surface in Swift Charts.
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"sync/atomic"

	ui "github.com/tmc/swiftui/pure"
)

const width, height = 640, 440

func main() {
	check := flag.Bool("check", false, "measure the chart headlessly and verify surface sampling")
	flag.Parse()

	ui.Main(func() {
		if *check {
			if err := checkChart(); err != nil {
				log.Fatal(err)
			}
			return
		}
		pose := ui.NewState(ui.Chart3DPoseDefault)
		projection := ui.NewState(ui.CameraProjectionPerspective)
		chart := chartView(lossSurface)
		err := ui.RunWindow("Loss landscape", 680, 560, func() ui.Viewable {
			return ui.VStack(
				ui.Text("Loss landscape").Font(ui.FontTitle),
				ui.HStack(
					ui.Button("Default", func() { pose.Set(ui.Chart3DPoseDefault) }),
					ui.Button("Front", func() { pose.Set(ui.Chart3DPoseFront) }),
					ui.Button("Top", func() { pose.Set(ui.Chart3DPoseTop) }),
					ui.Button("Perspective", func() { projection.Set(ui.CameraProjectionPerspective) }),
					ui.Button("Orthographic", func() { projection.Set(ui.CameraProjectionOrthographic) }),
				).Spacing(8),
				chart.Chart3DPose(pose.Get()).Chart3DCameraProjection(projection.Get()).FrameSize(width, height),
			).Spacing(12)
		})
		if err != nil {
			log.Fatal(err)
		}
	})
}

func chartView(surface func(x, z float64) float64) ui.View {
	value := func(label string, v float64) ui.Chart3DValue {
		return ui.Chart3DValue{Label: label, Value: v}
	}
	step := ui.Chart3DRange("Step", 0.6, 1.4)
	depth := ui.Chart3DRange("Depth", 2.6, 3.4)
	marks := []ui.Chart3DMark{
		ui.PointMark3D(value("Step", 1), value("Loss", 0.42), value("Depth", 3)).ForegroundStyle(ui.ColorOrange),
		ui.RectangleMark3D(step, value("Loss", 0.31), depth).ForegroundStyle(ui.ColorTeal),
		ui.RuleMark3D(ui.Chart3DRange("Step", 0.5, 3.5), value("Loss", 0.42), value("Depth", 3)).ForegroundStyle(ui.ColorRed),
	}
	axis := &ui.Chart3DNumericDomain{Lower: 0, Upper: 4}
	loss := &ui.Chart3DNumericDomain{Lower: 0, Upper: 0.65}
	return ui.MixedChart3D(marks, &ui.Chart3DSurface{
		XLabel: "Step", YLabel: "Loss", ZLabel: "Depth", Function: surface,
	}).
		ChartXScale(axis, ui.Chart3DScaleLinear).
		ChartYScale(loss, ui.Chart3DScaleLinear).
		ChartZScale(axis, ui.Chart3DScaleLinear).
		ChartXAxisLabel("Step").
		ChartYAxisLabel("Loss").
		ChartZAxisLabel("Depth")
}

func lossSurface(step, depth float64) float64 {
	x, z := step-2.7, depth-1.6
	return 0.10 + 0.025*(x*x+z*z) + 0.045*math.Pow(math.Sin(1.7*step)*math.Cos(1.3*depth), 2)
}

func checkChart() error {
	var samples atomic.Uint64
	chart := chartView(func(x, z float64) float64 {
		samples.Add(1)
		return lossSurface(x, z)
	})
	host, err := ui.NewHost(nil, func() ui.Viewable {
		return chart.Chart3DPose(ui.NewChart3DPose(35, -22)).
			Chart3DCameraProjection(ui.CameraProjectionOrthographic).FrameSize(width, height)
	})
	if err != nil {
		return err
	}
	size, err := host.FittingSize()
	closeErr := host.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	count := samples.Load()
	if size.Width != width || size.Height != height || count == 0 {
		return fmt.Errorf("chart fitting size %v, surface samples %d", size, count)
	}
	fmt.Printf("Charts3D %.0f×%.0f, %d Go surface samples\n", size.Width, size.Height, count)
	return nil
}
