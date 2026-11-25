//go:build darwin

// Package mainthread reports whether the calling goroutine is executing on the
// OS main thread.
package mainthread

import (
	"sync"

	"github.com/ebitengine/purego"
)

var pthreadMainNP = sync.OnceValue(func() func() int32 {
	addr, err := purego.Dlsym(purego.RTLD_DEFAULT, "pthread_main_np")
	if err != nil {
		return nil
	}
	var fn func() int32
	purego.RegisterFunc(&fn, addr)
	return fn
})

// OnMain reports whether the calling OS thread is the macOS main thread.
// Callers that rely on the result staying true must hold [runtime.LockOSThread].
func OnMain() bool {
	fn := pthreadMainNP()
	return fn != nil && fn() > 0
}
