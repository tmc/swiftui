// Command webpage-intel exercises stock WebPage navigation without opening a window.
package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/pure/examples/webpage-intel/internal/foundationbind"
	"github.com/tmc/swiftui/pure/examples/webpage-intel/internal/webkitbind"
)

func init() { runtime.LockOSThread() }

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("WebPage loaded and reloaded the loopback page and ignored an invalid URL")
}

func run() error {
	var isMain func() int32
	purego.RegisterLibFunc(&isMain, purego.RTLD_DEFAULT, "pthread_main_np")
	if isMain() != 1 {
		return errors.New("WebPage requires the macOS main thread")
	}
	cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return err
	}
	defer purego.Dlclose(cf)
	var createString func(uintptr, string, uint32) uintptr
	var release func(uintptr)
	var runMode func(uintptr, float64, bool) int32
	purego.RegisterLibFunc(&createString, cf, "CFStringCreateWithCString")
	purego.RegisterLibFunc(&release, cf, "CFRelease")
	purego.RegisterLibFunc(&runMode, cf, "CFRunLoopRunInMode")
	const utf8Encoding = 0x08000100
	mode := createString(0, "kCFRunLoopDefaultMode", utf8Encoding)
	if mode == 0 {
		return errors.New("create CoreFoundation run loop mode")
	}
	defer release(mode)

	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer listener.Close()
	requests := make(chan string, 8)
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		switch r.URL.RequestURI() {
		case "/page":
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<!doctype html><title>WebPage</title><img src="/parsed">`)
		case "/parsed":
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
		if r.URL.Path != "/favicon.ico" {
			requests <- r.URL.RequestURI()
		}
	})}
	defer server.Close()
	go server.Serve(listener)

	// The parser's image request confirms that the document response was
	// processed before issuing Reload.
	await := func(want string) error {
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			select {
			case got := <-requests:
				if got != want {
					return fmt.Errorf("received request %q, want %q", got, want)
				}
				return nil
			default:
				runMode(mode, 0.01, true)
			}
		}
		return fmt.Errorf("timed out waiting for request %q", want)
	}

	kit, err := webkitbind.Open()
	if err != nil {
		return err
	}
	defer kit.Close()
	rt, err := kit.SwiftLibrary().Runtime()
	if err != nil {
		return err
	}
	foundation, err := foundationbind.Open(swiftgo.WithRuntime(rt))
	if err != nil {
		return err
	}
	defer foundation.Close()
	cfg := kit.WebPageConfiguration().New()
	if cfg == nil {
		return kit.Err()
	}
	page := kit.WebPage().NewConfiguration(cfg)
	if page == nil {
		return errors.Join(kit.Err(), cfg.Close())
	}
	defer page.Close()
	if err := cfg.Close(); err != nil {
		return err
	}

	address := "http://" + listener.Addr().String() + "/page"
	loaded, err := load(kit, foundation, page, address+"\x00?ignored")
	if err != nil {
		return err
	}
	if !loaded {
		return errors.New("Foundation rejected the loopback URL")
	}
	if err := await("/page"); err != nil {
		return err
	}
	if err := await("/parsed"); err != nil {
		return err
	}
	reload, err := page.Reload(false)
	if err != nil {
		return err
	}
	if err := reload.Close(); err != nil {
		return err
	}
	if err := await("/page"); err != nil {
		return err
	}
	if err := await("/parsed"); err != nil {
		return err
	}
	loaded, err = load(kit, foundation, page, "http://[:::")
	if err != nil {
		return err
	}
	if loaded {
		return errors.New("Foundation accepted an invalid URL")
	}
	runMode(mode, 0.1, false)
	select {
	case got := <-requests:
		return fmt.Errorf("unexpected request after invalid URL: %q", got)
	default:
		return nil
	}
}

func load(kit *webkitbind.Library, foundation *foundationbind.Library, page *webkitbind.WebPage, address string) (bool, error) {
	url, err := foundation.URL().NewString(swiftCString(address))
	if errors.Is(err, swiftgo.ErrInitFailed) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer url.Close()
	source := foundation.URLRequest().NewURL(url)
	if source == nil {
		return false, foundation.Err()
	}
	defer source.Close()

	typ, err := kit.URLRequest().SwiftType()
	if err != nil {
		return false, err
	}
	if source.SwiftValue().Type().Pointer() != typ.Pointer() {
		return false, errors.New("Foundation and WebKit URLRequest metadata differ")
	}
	var owned *swiftgo.Value
	err = source.SwiftValue().Borrow(func(src unsafe.Pointer) error {
		var err error
		owned, err = kit.SwiftLibrary().NewValue(typ, func(dst unsafe.Pointer) error {
			return typ.Copy(dst, src)
		})
		return err
	})
	if err != nil {
		return false, err
	}
	request, err := kit.URLRequest().AdoptSwiftValue(owned)
	if err != nil {
		return false, errors.Join(err, owned.Close())
	}
	if err := source.Close(); err != nil {
		return false, errors.Join(err, request.Close())
	}
	result, err := page.Load(request)
	closeRequest := request.Close()
	if err != nil {
		return false, errors.Join(err, closeRequest)
	}
	return true, errors.Join(closeRequest, result.Close())
}

// swiftCString matches Swift String(cString:), including replacement of
// malformed UTF-8 by maximal subparts.
func swiftCString(s string) string {
	s, _, _ = strings.Cut(s, "\x00")
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for len(s) > 0 {
		r, n := utf8.DecodeRuneInString(s)
		if r == utf8.RuneError && n == 1 {
			for n < len(s) && !utf8.FullRuneInString(s[:n]) && !utf8.FullRuneInString(s[:n+1]) {
				n++
			}
		}
		b.WriteRune(r)
		s = s[n:]
	}
	return b.String()
}
