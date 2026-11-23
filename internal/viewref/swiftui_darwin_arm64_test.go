//go:build darwin && arm64

package viewref

import (
	"errors"
	"runtime"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
)

func TestStockAnyViewOwner(t *testing.T) {
	open := func(path string) uintptr {
		t.Helper()
		image, err := purego.Dlopen(path, purego.RTLD_LAZY|purego.RTLD_LOCAL)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := purego.Dlclose(image); err != nil {
				t.Error(err)
			}
		})
		return image
	}
	symbol := func(image uintptr, name string) uintptr {
		t.Helper()
		addr, err := purego.Dlsym(image, name)
		if err != nil {
			t.Fatal(err)
		}
		return addr
	}
	swiftui := open("/System/Library/Frameworks/SwiftUI.framework/SwiftUI")
	core := open("/usr/lib/swift/libswiftCore.dylib")
	emptyInit := symbol(swiftui, "$s7SwiftUI9EmptyViewVACycfC")
	anyInit := symbol(swiftui, "$s7SwiftUI7AnyViewVyACxcAA0D0RzlufC")
	meta := symbol(swiftui, "$s7SwiftUI9EmptyViewVN")
	witness := symbol(swiftui, "$s7SwiftUI9EmptyViewVAA0D0AAWP")
	var retain func(uintptr) uintptr
	var release func(uintptr)
	var count func(uintptr) uint64
	purego.RegisterFunc(&retain, symbol(core, "swift_retain"))
	purego.RegisterFunc(&release, symbol(core, "swift_release"))
	purego.RegisterFunc(&count, symbol(core, "swift_retainCount"))

	// The checked-in generated plans place the zero-size EmptyView's address
	// and its metadata/witness in x0/x1/x2. AnyView.init returns the owned
	// storage reference in x0. Those are also the C register positions.
	purego.SyscallN(emptyInit)
	var input uintptr
	var pin runtime.Pinner
	pin.Pin(&input)
	defer pin.Unpin()
	word, _, _ := purego.SyscallN(anyInit, uintptr(unsafe.Pointer(&input)), meta, witness)
	ref, err := AdoptValue(word, func(word uintptr) (uintptr, error) {
		return retain(word), nil
	}, release)
	if err != nil {
		if word != 0 {
			release(word)
		}
		t.Fatal(err)
	}
	defer ref.Close()
	baseline := count(word)
	if baseline == 0 {
		t.Fatal("invalid retained result")
	}
	clone, err := ref.Clone()
	if err != nil {
		t.Fatal(err)
	}
	defer clone.Close()
	if got := count(word); got != baseline+1 {
		t.Fatalf("retain count with clone = %d, want %d", got, baseline+1)
	}
	if err := ref.WithLegacy(func(uintptr) error {
		t.Error("owned value reached a legacy native consumer")
		return nil
	}); !errors.Is(err, ErrRepresentation) {
		t.Fatalf("legacy borrow of owned value = %v", err)
	}

	copy := ref
	ref.Close()
	if _, err := copy.Clone(); !errors.Is(err, ErrClosed) {
		t.Fatalf("clone stale Go alias = %v", err)
	}
	if err := clone.WithValue(func(clonedWord uintptr) error {
		if clonedWord != word {
			t.Errorf("clone storage = %#x, want %#x", clonedWord, word)
		}
		if got := count(clonedWord); got != baseline {
			t.Errorf("retain count after original release = %d, want %d", got, baseline)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// Keep an oracle reference alive while verifying the clone's release.
	retain(word)
	defer release(word)
	clone.Close()
	clone.Close()
	if got := count(word); got != baseline {
		t.Errorf("retain count after idempotent clone release = %d, want %d", got, baseline)
	}
}
