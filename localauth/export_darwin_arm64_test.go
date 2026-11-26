//go:build darwin && arm64

package localauth

import (
	"fmt"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui"
)

func invalidatedLocalAuthAction(replies chan<- error) *localAuthAction {
	return &localAuthAction{
		reason: "confirm test behavior",
		newContext: func() objc.ID {
			ctx := newLocalAuthContext()
			ctx.Send(objc.RegisterName("invalidate"))
			return ctx
		},
		onReply: func(success bool, nativeErr objc.ID) {
			var err error
			const invalidContext = -10 // LAErrorInvalidContext
			if code := objc.Send[int](nativeErr, objc.RegisterName("code")); success || nativeErr == 0 || code != invalidContext {
				err = fmt.Errorf("invalidated LAContext reply success=%t code=%d, want false and %d", success, code, invalidContext)
			}
			replies <- err
		},
	}
}

func MakeInvalidatedLocalAuthButton(replies chan<- error) swiftui.View {
	return localAuthView(invalidatedLocalAuthAction(replies))
}

func EvaluateInvalidatedLocalAuth(replies chan<- error) error {
	if err := loadLocalAuthentication(); err != nil {
		return err
	}
	action := invalidatedLocalAuthAction(replies)
	action.evaluate()
	return nil
}
