//go:build darwin && arm64

// Command spritekit-preview hosts a native SpriteKit scene in SwiftUI.
package main

import (
	"flag"
	"fmt"
	"log"
	"runtime"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	ui "github.com/tmc/swiftui/pure"
	"github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func init() { runtime.LockOSThread() }

func main() {
	check := flag.Bool("check", false, "check the native host without opening a window")
	flag.Parse()
	if err := run(*check); err != nil {
		log.Fatal(err)
	}
}

func run(check bool) error {
	const path = "/System/Library/Frameworks/SpriteKit.framework/SpriteKit"
	if _, err := purego.Dlopen(path, purego.RTLD_LAZY|purego.RTLD_LOCAL); err != nil {
		return err
	}
	sel := objc.RegisterName
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("new"))
	defer pool.Send(sel("drain"))
	scene := makeScene()
	if scene == 0 {
		return fmt.Errorf("initialize SpriteKit scene")
	}
	sprite, err := ui.NewSpriteView(scene)
	scene.Send(sel("release"))
	if err != nil {
		return err
	}
	defer sprite.Close()
	content := func() ui.Viewable {
		return ui.VStack(ui.Text("SpriteKit"), sprite).FrameSize(320, 224)
	}
	if !check {
		return ui.RunWindow("SpriteKit Preview", 400, 270, content)
	}

	lib, err := swiftui.Open()
	if err != nil {
		return err
	}
	defer lib.Close()
	host, err := ui.NewHost(lib, content)
	if err != nil {
		return err
	}
	defer host.Close()
	size, err := host.FittingSize()
	if err != nil {
		return err
	}
	if size.Width <= 0 || size.Height <= 0 {
		return fmt.Errorf("invalid native fitting size %+v", size)
	}
	fmt.Printf("stock SpriteKit host fits %.0f × %.0f\n", size.Width, size.Height)
	return nil
}

func makeScene() objc.ID {
	sel := objc.RegisterName
	class := func(name string) objc.ID { return objc.ID(objc.GetClass(name)) }
	scene := class("SKScene").Send(sel("alloc")).Send(sel("initWithSize:"), swiftui.CGSize{Width: 320, Height: 200})
	color := func(r, g, b float64) objc.ID {
		return class("NSColor").Send(sel("colorWithSRGBRed:green:blue:alpha:"), r, g, b, 1.0)
	}
	scene.Send(sel("setBackgroundColor:"), color(0.08, 0.11, 0.17))
	circle := class("SKShapeNode").Send(sel("shapeNodeWithCircleOfRadius:"), 48.0)
	circle.Send(sel("setPosition:"), swiftui.CGPoint{X: 160, Y: 100})
	circle.Send(sel("setFillColor:"), color(0.28, 0.57, 0.95))
	circle.Send(sel("setStrokeColor:"), color(0.74, 0.86, 1))
	circle.Send(sel("setLineWidth:"), 3.0)
	scene.Send(sel("addChild:"), circle)
	return scene
}
