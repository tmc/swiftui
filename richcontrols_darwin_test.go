//go:build darwin && arm64

package swiftui_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	ui "github.com/tmc/swiftui"
)

func TestNativeGaugeAndLink(t *testing.T) {
	runOnMain(t, func() error {
		state := ui.NewState(0.125)
		// Loopback is a local link target; the test only constructs the control.
		root := ui.VStack(
			ui.Gauge("Static", 0.5),
			ui.GaugeRange("Load", state, 0, 1),
			ui.Link("Details", "http://127.0.0.1:1/"),
		)
		host, err := ui.NewHost(func() ui.Viewable { return root })
		if err != nil {
			return err
		}
		defer host.Close()
		size, err := host.FittingSize()
		if err != nil {
			return err
		}
		if size.Width <= 0 || size.Height <= 0 {
			return fmt.Errorf("gauge and link have empty fitting size: %v", size)
		}
		state.Set(0.5)
		if rendered, err := host.RenderIfDirty(); err != nil || !rendered {
			return fmt.Errorf("state update did not reach the live host: rendered=%v error=%v", rendered, err)
		}
		return nil
	})
}

func TestNativeAsyncImageLoopback(t *testing.T) {
	var requests atomic.Int32
	source := image.NewRGBA(image.Rect(0, 0, 71, 29))
	for y := source.Bounds().Min.Y; y < source.Bounds().Max.Y; y++ {
		for x := source.Bounds().Min.X; x < source.Bounds().Max.X; x++ {
			source.Set(x, y, color.RGBA{R: 255, B: 13, A: 255})
		}
	}
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, source); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/witness.png" {
			http.NotFound(w, r)
			return
		}
		requests.Add(1)
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngData.Bytes())
	}))
	defer server.Close()
	runOnMain(t, func() error {
		host, err := ui.NewHost(func() ui.Viewable {
			return ui.AsyncImage(server.URL + "/witness.png")
		})
		if err != nil {
			return err
		}
		defer host.Close()
		root, err := hostingView(host)
		if err != nil {
			return err
		}
		send(root, "layoutSubtreeIfNeeded")
		for deadline := time.Now().Add(4 * time.Second); time.Now().Before(deadline); {
			pumpAppKit()
			size, err := host.FittingSize()
			if err != nil {
				return err
			}
			if requests.Load() == 1 && size.Width == 71 && size.Height == 29 {
				return nil
			}
		}
		size, _ := host.FittingSize()
		return fmt.Errorf("async image loads=%d fitting size=%v, want one 71x29 image", requests.Load(), size)
	})
}
