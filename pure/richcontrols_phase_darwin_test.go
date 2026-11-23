//go:build darwin && arm64

package pure_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui/pure"
	sdk "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestAsyncImageContentMode(t *testing.T) {
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 71, 29))); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		mode ui.ContentMode
		want sdk.CGSize
	}{
		{"fit", ui.ContentModeFit, sdk.CGSize{Width: 142, Height: 58}},
		{"fill", ui.ContentModeFill, sdk.CGSize{Width: 100 * 71.0 / 29, Height: 100}},
		{"failure", ui.ContentModeFit, sdk.CGSize{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			ready := make(chan struct{})
			release := sync.OnceFunc(func() { close(ready) })
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				select {
				case <-ready:
				case <-r.Context().Done():
					return
				}
				if tc.name == "failure" {
					http.NotFound(w, r)
					return
				}
				w.Header().Set("Content-Type", "image/png")
				_, _ = w.Write(data.Bytes())
			}))
			defer server.Close()
			defer release()
			runOnMain(t, func() error {
				baseline := swiftclosure.EscapingContextsLive()
				err := func() error {
					lib, err := sdk.Open()
					if err != nil {
						return err
					}
					defer lib.Close()
					pool := send(class("NSAutoreleasePool"), "new")
					defer send(pool, "drain")
					proposal := sdk.CGSize{Width: 142, Height: 100}
					want := tc.want
					if tc.name == "failure" {
						icon, err := ui.NewHost(lib, func() ui.Viewable {
							return ui.ImageSystem("exclamationmark.triangle")
						})
						if err != nil {
							return err
						}
						defer icon.Close()
						want, err = icon.SizeThatFits(proposal)
						if err != nil {
							return err
						}
					}
					host, err := ui.NewHost(lib, func() ui.Viewable {
						return ui.AsyncImageContentMode(server.URL, tc.mode)
					})
					if err != nil {
						return err
					}
					defer host.Close()
					initial, err := host.SizeThatFits(proposal)
					if err != nil {
						return err
					}
					if initial.Width <= 0 || initial.Height <= 0 {
						return fmt.Errorf("empty loading indicator: %v", initial)
					}
					release()
					for until := time.Now().Add(4 * time.Second); time.Now().Before(until); {
						pumpAppKit()
						size, err := host.SizeThatFits(proposal)
						if err != nil {
							return err
						}
						if requests.Load() == 1 && math.Abs(size.Width-want.Width) <= 1 && math.Abs(size.Height-want.Height) <= 1 {
							return nil
						}
					}
					size, _ := host.SizeThatFits(proposal)
					return fmt.Errorf("loaded size = %v; want %v, requests=%d", size, want, requests.Load())
				}()
				if err != nil {
					return err
				}
				if got := swiftclosure.EscapingContextsLive(); got != baseline {
					return fmt.Errorf("phase contexts after close = %d, want %d", got, baseline)
				}
				return nil
			})
		})
	}
}

func TestAsyncImageContentModeInvalidURL(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := sdk.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		scope := ui.NewScope(lib)
		defer scope.Close()
		view, err := ui.AsyncImageContentMode("http://[invalid", ui.ContentModeFit).Materialize(scope)
		if err != nil {
			return err
		}
		got, err := view.SwiftType()
		if err != nil {
			return err
		}
		want, err := lib.Image().SwiftType()
		if err != nil {
			return err
		}
		if got.Pointer() != want.Pointer() {
			return fmt.Errorf("invalid URL produced %s, want %s", got.Name(), want.Name())
		}
		return nil
	})
}
