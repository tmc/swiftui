//go:build darwin && arm64

package pure

import (
	"testing"
	"time"
	"unsafe"

	"github.com/tmc/swiftui/pure/internal/chartsbind"
	foundationdatebind "github.com/tmc/swiftui/pure/internal/foundationdatebind"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestChart3DDateMetadata(t *testing.T) {
	charts := chartsbind.Default()
	if err := charts.Err(); err != nil {
		t.Fatal(err)
	}
	lib := charts.SwiftLibrary()
	s := NewScope(swiftui.Default())
	defer s.Close()
	lower := time.UnixMilli(1_700_000_000_123)
	upper := time.UnixMilli(1_700_086_400_456)
	dateType, err := lib.TypeByMangledName("10Foundation4DateV")
	if err != nil {
		t.Fatal(err)
	}
	wantCoord, err := charts.PlottableValue().SwiftType(dateType)
	if err != nil {
		t.Fatal(err)
	}
	coord, _, err := chart3DCoordinate(s, charts, Chart3DDateValue("Time axis with Unicode π", lower, Chart3DTimeUnitWeek))
	if err != nil {
		t.Fatal(err)
	}
	if coord.Type().Pointer() != wantCoord.Pointer() {
		t.Fatalf("point x is %s, want %s", coord.Type().Name(), wantCoord.Name())
	}

	var tags [6]uint32
	for i := range tags {
		unit, err := Chart3DTimeUnit(i).materialize(lib)
		if err != nil {
			t.Fatal(err)
		}
		tag, err := unit.EnumTag()
		_ = unit.Destroy()
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range tags[:i] {
			if tag == other {
				t.Fatalf("calendar case %d aliases an earlier unit", i)
			}
		}
		tags[i] = tag
	}
	unknown, err := Chart3DTimeUnit(255).materialize(lib)
	if err != nil {
		t.Fatal(err)
	}
	defer unknown.Destroy()
	if got, err := unknown.EnumTag(); err != nil || got != tags[0] {
		t.Fatalf("unknown calendar unit selected %d (%v), want day %d", got, err, tags[0])
	}
	t.Logf("Calendar.Component case tags %v", tags)

	d := Chart3DDateDomain{Lower: lower, Upper: upper}
	domain, witness, err := d.materialize(lib)
	if err != nil {
		t.Fatal(err)
	}
	defer domain.Close()
	if witness == 0 || domain.Type().Name() != "Swift.ClosedRange<Foundation.Date>" {
		t.Fatalf("domain metadata = %s, witness = %#x", domain.Type().Name(), witness)
	}
	foundation := foundationdatebind.Default()
	elem, err := foundation.Date().SwiftType()
	if err != nil {
		t.Fatal(err)
	}
	fields, err := domain.Type().FieldOffsets()
	if err != nil {
		t.Fatal(err)
	}
	if err := domain.Borrow(func(ptr unsafe.Pointer) error {
		for i, want := range []float64{1700000000.123, 1700086400.456} {
			value, err := foundation.SwiftLibrary().NewValue(elem, func(dst unsafe.Pointer) error {
				return elem.Copy(dst, unsafe.Add(ptr, fields[i]))
			})
			if err != nil {
				return err
			}
			defer value.Close()
			date, err := foundation.Date().AdoptSwiftValue(value)
			if err != nil {
				return err
			}
			if got := date.TimeIntervalSince1970(); got != want {
				t.Errorf("endpoint %d = %.16g, want %.16g", i, got, want)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if value, _, err := (Chart3DDateDomain{Lower: upper, Upper: lower}).materialize(lib); err == nil {
		_ = value.Close()
		t.Fatal("accepted a reversed Date range")
	}
}
