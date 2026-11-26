//go:build darwin && arm64

package localauth

import (
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

// View returns a Button labelled with reason. Activating it asks
// LocalAuthentication to evaluate the biometric-only policy. The button does
// not expose the result. An in-flight request is invalidated when the button
// disappears. Preserve the returned View across renders to keep the same
// request when SwiftUI updates the button.
func View(reason string) swiftui.View {
	return localAuthView(&localAuthAction{reason: reason, newContext: newLocalAuthContext})
}

var loadLocalAuthentication = sync.OnceValue(func() error {
	_, err := purego.Dlopen("/System/Library/Frameworks/LocalAuthentication.framework/LocalAuthentication", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	return err
})

func newLocalAuthContext() objc.ID {
	return objc.ID(objc.GetClass("LAContext")).Send(objc.RegisterName("new"))
}

// localAuthAction owns the pending context until the native reply. The
// disappear callback can invalidate it even if the reply arrives off-main.
type localAuthAction struct {
	reason     string
	newContext func() objc.ID
	onReply    func(bool, objc.ID)

	mu      sync.Mutex
	pending objc.ID
}

func localAuthView(action *localAuthAction) swiftui.View {
	btn := swiftui.Button(action.reason, action.evaluate)
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		if strings.TrimSpace(action.reason) == "" || strings.ContainsRune(action.reason, 0) || !utf8.ValidString(action.reason) {
			return nil, fmt.Errorf("localauth: LocalAuthentication reason must be nonempty UTF-8 without NUL")
		}
		if err := loadLocalAuthentication(); err != nil {
			return nil, fmt.Errorf("localauth: load LocalAuthentication: %w", err)
		}
		value, err := viewcore.MaterializeView(s, btn)
		if err != nil {
			return nil, err
		}
		out, err := s.Lib().OnDisappear(value, action.cancel)
		if err != nil {
			return nil, fmt.Errorf("localauth: observe authentication button disappearance: %w", err)
		}
		s.Track(out)
		return out, nil
	})
}

func (a *localAuthAction) evaluate() {
	a.mu.Lock()
	if a.pending != 0 {
		a.mu.Unlock()
		return
	}
	ctx := a.newContext()
	if ctx == 0 {
		a.mu.Unlock()
		return
	}
	// The second retain protects the evaluate call if native code replies
	// before returning to this goroutine.
	ctx.Send(objc.RegisterName("retain"))
	a.pending = ctx
	a.mu.Unlock()
	defer ctx.Send(objc.RegisterName("release"))

	var once sync.Once
	reply := objc.NewBlock(func(_ objc.Block, success bool, nativeErr objc.ID) {
		once.Do(func() {
			a.mu.Lock()
			a.pending = 0
			a.mu.Unlock()
			defer ctx.Send(objc.RegisterName("release"))
			if a.onReply != nil {
				a.onReply(success, nativeErr)
			}
		})
	})
	defer reply.Release()
	reason := objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), a.reason)
	const biometricPolicy = 1 // LAPolicyDeviceOwnerAuthenticationWithBiometrics
	ctx.Send(objc.RegisterName("evaluatePolicy:localizedReason:reply:"), biometricPolicy, reason, reply)
}

func (a *localAuthAction) cancel() {
	a.mu.Lock()
	ctx := a.pending
	if ctx != 0 {
		ctx.Send(objc.RegisterName("retain"))
	}
	a.mu.Unlock()
	if ctx != 0 {
		defer ctx.Send(objc.RegisterName("release"))
		ctx.Send(objc.RegisterName("invalidate"))
	}
}
