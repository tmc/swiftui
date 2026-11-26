//go:build darwin && arm64

package charts_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo/swiftclosure"
	"github.com/tmc/swiftgo/swiftruntime"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
	"github.com/tmc/swiftui/internal/chartssector"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

func TestChartPlotStyleRetainsBorrowedBuilder(t *testing.T) {
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		calls := 0
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		err = func() error {
			sel := objc.RegisterName
			pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("new"))
			defer pool.Send(sel("drain"))
			chart := charts.SectorChart("Value", "Name", []charts.ChartSector{
				{Name: "first", Value: 46, Color: ui.ColorBlue},
				{Name: "second", Value: 54, Color: ui.ColorOrange},
			}, charts.SectorChartOptions{InnerRadius: 0.55, AngularInset: 2}).View().
				Apply(charts.PlotStyle(func(plot ui.View) ui.View {
					calls++
					return plot.Border(ui.ColorRed, 1)
				})).FrameSize(300, 160)
			scope := viewcore.NewScope(lib)
			defer scope.Close()
			view, err := viewcore.MaterializeView(scope, chart)
			if err != nil {
				return err
			}
			left, err := lib.AnyView().New(view)
			if err != nil {
				return err
			}
			defer left.Close()
			right, err := lib.AnyView().New(view)
			if err != nil {
				return err
			}
			defer right.Close()
			if err := scope.Close(); err != nil {
				return err
			}
			if err := left.Close(); err != nil {
				return err
			}
			if got := swiftclosure.EscapingContextsLive(); got <= before {
				return fmt.Errorf("live contexts after original and first copy close = %d, want > %d", got, before)
			}
			start := calls
			renderer, err := lib.ImageRenderer().NewContent(right)
			if err != nil {
				return err
			}
			defer renderer.Close()
			image, err := renderer.CgImage()
			if err != nil {
				return err
			}
			if image == 0 {
				return fmt.Errorf("last copy rendered no image")
			}
			var release func(uintptr)
			purego.RegisterLibFunc(&release, purego.RTLD_DEFAULT, "CGImageRelease")
			release(image)
			if calls <= start {
				return fmt.Errorf("native renderer did not invoke the retained builder")
			}
			return nil
		}()
		if err != nil {
			return err
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("live contexts after renderer and last copy release = %d, want %d", got, before)
		}
		return nil
	})
}

func TestChartPlotStyleRejectsBeforeNativeEntry(t *testing.T) {
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		lib := chartssector.Default()
		base := lib.MarkDimension().Automatic()
		fallback := swiftuibind.Default().EmptyView().New()
		if base == nil || fallback == nil {
			return fmt.Errorf("create native test values")
		}
		defer base.Close()
		defer fallback.Close()
		calls := 0
		result, err := lib.ChartPlotStyle(base, chartssector.BorrowedValueBuilder[*chartssector.ChartPlotContent, *swiftuibind.EmptyView]{
			Fallback: fallback,
			Build: func(*chartssector.ChartPlotContent) (*swiftuibind.EmptyView, error) {
				calls++
				return fallback, nil
			},
		})
		if result != nil {
			_ = result.Close()
		}
		if result != nil || !errors.Is(err, swiftruntime.ErrNoConformance) || calls != 0 {
			return fmt.Errorf("refused pre-entry plot style returned %v, %v, %d callbacks", result, err, calls)
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("refused call left %d live contexts, want %d", got, before)
		}
		return nil
	})
}
