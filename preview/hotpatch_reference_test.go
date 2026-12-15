//go:build darwin && arm64

package preview

import (
	"encoding/binary"
	"runtime"
	"testing"
	"unsafe"
)

func TestSymbolicReferenceIdentity(t *testing.T) {
	// Two independent copies of a field record. Only a nominal type can
	// be matched by name. A protocol reference needs its own identity.
	for _, tt := range []struct {
		tag   byte
		equal bool
	}{
		{1, true},   // direct nominal type
		{12, false}, // imported ObjC protocol
		{24, false}, // absolute reference
	} {
		var data [2][40]byte
		var names [2]string
		for i := range data {
			r := &data[i]
			r[0] = tt.tag
			binary.LittleEndian.PutUint32(r[1:], 15)
			r[16] = 17 // struct
			r[24] = 8
			copy(r[32:], "Example")
			names[i] = decodeSymbolicName(uintptr(unsafe.Pointer(&r[0])))
		}
		runtime.KeepAlive(&data)
		if names[0] == "" || (names[0] == names[1]) != tt.equal {
			t.Errorf("tag %d: got %q and %q, want equal=%v", tt.tag, names[0], names[1], tt.equal)
		}
	}
}
