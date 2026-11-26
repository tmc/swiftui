//go:build darwin && arm64

package charts3d

import (
	"testing"
	"unsafe"

	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

func TestChart3DIntegerPreservesNativePrecision(t *testing.T) {
	charts := chartsbind.Default()
	if err := charts.Err(); err != nil {
		t.Fatal(err)
	}
	s := viewcore.NewScope(swiftuibind.Default())
	defer s.Close()
	const lower = 1<<53 + 1
	coord, name, err := chart3DCoordinate(s, charts, IntegerValue("Integer", lower))
	if err != nil {
		t.Fatal(err)
	}
	intType, err := charts.SwiftLibrary().TypeByMangledName("Si")
	if err != nil {
		t.Fatal(err)
	}
	wantCoord, err := charts.PlottableValue().SwiftType(intType)
	if err != nil {
		t.Fatal(err)
	}
	if name != "Si" || coord.Type().Pointer() != wantCoord.Pointer() {
		t.Fatalf("point x is %s, want %s", coord.Type().Name(), wantCoord.Name())
	}
	domain, witness, err := materializeIntegerDomain(charts.SwiftLibrary(), IntegerDomain{Upper: lower + 4, Lower: lower})
	if err != nil {
		t.Fatal(err)
	}
	defer domain.Close()
	if witness == 0 || domain.Type().Name() != "Swift.ClosedRange<Swift.Int>" {
		t.Fatalf("domain metadata = %s, witness = %#x", domain.Type().Name(), witness)
	}
	if err := domain.Borrow(func(ptr unsafe.Pointer) error {
		if got, want := *(*[2]int)(ptr), [2]int{lower, lower + 4}; got != want {
			t.Errorf("Int range %v, want %v", got, want)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
