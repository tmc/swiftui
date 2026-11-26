//go:build darwin && arm64

package charts

import (
	"github.com/tmc/swiftui/internal/viewcore"
	"testing"

	"github.com/tmc/swiftui/internal/chartsbind"
	sdk "github.com/tmc/swiftui/internal/swiftuibind"
)

func TestChartCoordinateTypes(t *testing.T) {
	lib, err := sdk.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	charts, err := chartsbind.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer charts.Close()
	scope := viewcore.NewScope(lib)
	defer scope.Close()

	// This coordinate cannot be represented exactly by a float64.
	x, err := chartCoordinate(scope, charts, "Index", 1<<53+1)
	if err != nil {
		t.Fatal(err)
	}
	y, err := chartCoordinate(scope, charts, "Value", 3.25)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		value *chartsbind.PlottableValue[viewcore.SwiftValue]
		name  string
	}{
		{x, "6Charts14PlottableValueVySiG"},
		{y, "6Charts14PlottableValueVySdG"},
	} {
		want, err := charts.SwiftLibrary().TypeByMangledName(tc.name)
		if err != nil {
			t.Fatal(err)
		}
		got, err := tc.value.SwiftType()
		if err != nil {
			t.Fatal(err)
		}
		if got.Pointer() != want.Pointer() {
			t.Fatalf("coordinate Swift type = %s, want %s", got.Name(), want.Name())
		}
	}
}
