//go:build darwin && arm64

package swiftui

import (
	"unsafe"

	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ToolbarItemPlacement determines where SwiftUI places a toolbar item.
type ToolbarItemPlacement int32

const (
	ToolbarItemPlacementAutomatic ToolbarItemPlacement = iota
	ToolbarItemPlacementPrincipal
	ToolbarItemPlacementNavigation
	ToolbarItemPlacementPrimaryAction
	ToolbarItemPlacementSecondaryAction
	ToolbarItemPlacementCancellationAction
	ToolbarItemPlacementConfirmationAction
	ToolbarItemPlacementDestructiveAction
	ToolbarItemPlacementStatus
)

var toolbarPlacementSymbols = [...]string{
	"$s7SwiftUI20ToolbarItemPlacementV9automaticACvgZ",
	"$s7SwiftUI20ToolbarItemPlacementV9principalACvgZ",
	"$s7SwiftUI20ToolbarItemPlacementV10navigationACvgZ",
	"$s7SwiftUI20ToolbarItemPlacementV13primaryActionACvgZ",
	"$s7SwiftUI20ToolbarItemPlacementV15secondaryActionACvgZ",
	"$s7SwiftUI20ToolbarItemPlacementV18cancellationActionACvgZ",
	"$s7SwiftUI20ToolbarItemPlacementV18confirmationActionACvgZ",
	"$s7SwiftUI20ToolbarItemPlacementV17destructiveActionACvgZ",
	"$s7SwiftUI20ToolbarItemPlacementV6statusACvgZ",
}

// ToolbarItem adds a SwiftUI toolbar item to v. Unknown placements use
// automatic placement.
func (v View) ToolbarItem(placement ToolbarItemPlacement, content Viewable) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		base, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		item, err := materializeToolbarItem(s, placement, content)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.ToolbarContentClosure(base, swiftuibind.ValueBuilder[swiftuibind.ToolbarContent]{Fallback: item})
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	}}
}

func materializeToolbarItem(s *Scope, placement ToolbarItemPlacement, content Viewable) (swiftValue, error) {
	if placement < 0 || int(placement) >= len(toolbarPlacementSymbols) {
		placement = ToolbarItemPlacementAutomatic
	}
	lib := s.lib.SwiftLibrary()
	rt, err := lib.Runtime()
	if err != nil {
		return swiftValue{}, err
	}
	view, err := eraseBuilderView(s, content)
	if err != nil {
		return swiftValue{}, err
	}
	viewType, err := view.SwiftType()
	if err != nil {
		return swiftValue{}, err
	}
	proto, err := s.lib.ViewProtocol()
	if err != nil {
		return swiftValue{}, err
	}
	witness, err := viewType.WitnessTable(proto)
	if err != nil {
		return swiftValue{}, err
	}
	emptyTuple, err := rt.TypeByMangledName("yt")
	if err != nil {
		return swiftValue{}, err
	}
	accessor, err := lib.Resolve("$s7SwiftUI11ToolbarItemVMa")
	if err != nil {
		return swiftValue{}, err
	}
	resultType, err := rt.InstantiateGeneric(accessor, emptyTuple.Pointer(), viewType.Pointer(), witness)
	if err != nil {
		return swiftValue{}, err
	}
	placeType, err := lib.TypeByAccessor("$s7SwiftUI20ToolbarItemPlacementVMa")
	if err != nil {
		return swiftValue{}, err
	}
	place, err := swiftruntime.NewManagedValue(placeType)
	if err != nil {
		return swiftValue{}, err
	}
	defer place.Destroy()
	getter, err := lib.Bind(swiftcall.Plan{
		Symbol: toolbarPlacementSymbols[placement], IndirectResult: true,
		Result: swiftcall.ResultSpec{Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
	})
	if err != nil {
		return swiftValue{}, err
	}
	if _, err := getter.Execute(0, uintptr(place.Pointer()), nil); err != nil {
		return swiftValue{}, err
	}
	place.SetInitialized()
	loan, err := lendFixedView(view)
	if err != nil {
		return swiftValue{}, err
	}
	defer loan.Close()
	call, err := lib.Bind(toolbarItemPlan)
	if err != nil {
		return swiftValue{}, err
	}
	out, err := lib.NewValue(resultType, func(dst unsafe.Pointer) error {
		args := []swiftcall.Arg{swiftcall.Int(uintptr(place.Pointer())), builderArg(loan)}
		if _, err := call.Execute(0, uintptr(dst), args, viewType.Pointer(), witness); err != nil {
			return err
		}
		place.Discard()
		return nil
	})
	if err != nil {
		return swiftValue{}, err
	}
	s.Track(out)
	if err := loan.Err(); err != nil {
		return swiftValue{}, err
	}
	return swiftValue{out}, nil
}

var toolbarItemPlan = swiftcall.Plan{
	Symbol:         "$s7SwiftUI11ToolbarItemVAAytRszrlE9placement7contentACyytq_GAA0cD9PlacementV_q_yXEtcfC",
	IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1, Count: 1, Ownership: swiftcall.OwnershipTake},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 1, Stack: -1, Count: 2, Ownership: swiftcall.OwnershipBorrow},
	},
	Hidden: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 3, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 4, Stack: -1},
	},
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultNone, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
}
