//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func inputValue[T any](s *Scope, b Binding[T]) (*swiftgo.Value, error) {
	binding, err := b.swiftBinding(s)
	if err != nil {
		return nil, err
	}
	return binding.SwiftValue().Clone()
}

func inputTitle(s *Scope, title string) (*swiftuibind.LocalizedStringKey, error) {
	key := s.lib.LocalizedStringKey().New(title)
	if key == nil {
		return nil, s.valueError()
	}
	s.Track(key)
	return key, nil
}

// Toggle returns a switch that reads and updates isOn.
func Toggle(title string, isOn Binding[bool]) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		key, err := inputTitle(s, title)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Toggle title: %w", err)
		}
		owned, err := inputValue(s, isOn)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Toggle binding: %w", err)
		}
		b, err := s.lib.BindingBool().AdoptSwiftValue(owned)
		if err != nil {
			owned.Close()
			return nil, fmt.Errorf("swiftui: Toggle binding: %w", err)
		}
		s.Track(b)
		view, err := s.lib.ToggleText().NewIsOn(key, b)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Toggle: %w", err)
		}
		s.Track(view)
		return view, nil
	}}
}

func stringInputBinding(s *Scope, text Binding[string]) (*swiftuibind.BindingString, error) {
	owned, err := inputValue(s, text)
	if err != nil {
		return nil, err
	}
	b, err := s.lib.BindingString().AdoptSwiftValue(owned)
	if err != nil {
		owned.Close()
		return nil, err
	}
	s.Track(b)
	return b, nil
}

// TextField returns a single-line field that reads and updates text.
func TextField(title string, text Binding[string]) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		key, err := inputTitle(s, title)
		if err != nil {
			return nil, fmt.Errorf("swiftui: TextField title: %w", err)
		}
		b, err := stringInputBinding(s, text)
		if err != nil {
			return nil, fmt.Errorf("swiftui: TextField binding: %w", err)
		}
		view, err := s.lib.TextFieldText().NewTextAxis(key, b, swiftuibind.AxisHorizontal)
		if err != nil {
			return nil, fmt.Errorf("swiftui: TextField: %w", err)
		}
		s.Track(view)
		return view, nil
	}}
}

// SecureField returns a single-line field with concealed text.
func SecureField(title string, text Binding[string]) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		key, err := inputTitle(s, title)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SecureField title: %w", err)
		}
		b, err := stringInputBinding(s, text)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SecureField binding: %w", err)
		}
		view, err := s.lib.SecureFieldText().NewTextOnCommit(key, b, func() {})
		if err != nil {
			return nil, fmt.Errorf("swiftui: SecureField: %w", err)
		}
		s.Track(view)
		return view, nil
	}}
}

// Slider returns a continuous slider over a finite, increasing interval.
func Slider(title string, value Binding[float64], min, max float64) View {
	slider := View{build: func(s *Scope) (swiftuibind.View, error) {
		if !(min < max) || math.IsInf(min, 0) || math.IsInf(max, 0) {
			return nil, fmt.Errorf("swiftui: Slider: bounds must form a finite, increasing interval")
		}
		binding, err := value.swiftBinding(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Slider binding: %w", err)
		}
		exemplar, err := binding.WrappedValue()
		if err != nil {
			return nil, fmt.Errorf("swiftui: Slider bound type: %w", err)
		}
		defer exemplar.Close()
		bounds, err := sliderBounds(s, swiftValue{exemplar}, min, max)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Slider bounds: %w", err)
		}
		s.Track(bounds)
		view, err := s.lib.SliderEmptyViewEmptyView().NewValueInOnEditingChanged(binding, bounds, func(bool) {})
		if err != nil {
			return nil, fmt.Errorf("swiftui: Slider: %w", err)
		}
		s.Track(view)
		return view, nil
	}}
	return HStack(Text(title), slider).view()
}

func sliderBounds(s *Scope, exemplar swiftuibind.SwiftValue, min, max float64) (*swiftuibind.ClosedRange[swiftuibind.SwiftValue], error) {
	lib := s.lib.SwiftLibrary()
	meta, err := lib.TypeByMangledName("SNySdG")
	if err != nil {
		return nil, err
	}
	// The compiler lowers ClosedRange<Double> to two adjacent Double fields.
	// Check its runtime layout before creating the managed value.
	layout := meta.Layout()
	if layout.Size != 16 || layout.Stride != 16 || layout.Alignment != 8 || !layout.Trivial {
		return nil, fmt.Errorf("unexpected ClosedRange<Double> layout: %+v", layout)
	}
	raw, err := lib.NewValue(meta, func(p unsafe.Pointer) error {
		*(*[2]float64)(p) = [2]float64{min, max}
		return nil
	})
	if err != nil {
		return nil, err
	}
	bounds, err := s.lib.ClosedRange().AdoptSwiftValue(raw, exemplar)
	if err != nil {
		raw.Close()
		return nil, err
	}
	return bounds, nil
}

// Picker returns a native picker whose options carry selection values of type T.
func Picker[T comparable](title string, selection Binding[T], options ...Viewable) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		key, err := inputTitle(s, title)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Picker title: %w", err)
		}
		binding, err := selection.swiftBinding(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Picker selection: %w", err)
		}
		content, err := materializeChildren(s, options)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Picker options: %w", err)
		}
		picker, err := s.lib.Picker().NewSelectionContent(key, binding, swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: content})
		if err != nil {
			return nil, fmt.Errorf("swiftui: Picker: %w", err)
		}
		s.Track(picker)
		return picker, nil
	}}
}

// Tag supplies the selection value of a Picker option.
// It supports the same scalar types as Binding.SwiftBinding.
func (v View) Tag[T comparable](tag T) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		codec, err := scalarBindingCodec[T]()
		if err != nil {
			return nil, fmt.Errorf("swiftui: Tag: %w", err)
		}
		lib := s.lib.SwiftLibrary()
		meta, err := lib.TypeByMangledName(codec.mangled)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Tag metadata: %w", err)
		}
		val, err := lib.NewValue(meta, func(p unsafe.Pointer) error { return codec.write(p, tag) })
		if err != nil {
			return nil, fmt.Errorf("swiftui: Tag value: %w", err)
		}
		defer val.Close()
		modifier, err := swiftuibind.NewTagTraitWritingModifierFields(s.lib, swiftValue{val}, true)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Tag modifier: %w", err)
		}
		s.Track(modifier)
		content, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		view, err := s.lib.ModifiedContent().NewContentModifier(content, modifier)
		if err != nil {
			return nil, fmt.Errorf("swiftui: apply Tag: %w", err)
		}
		s.Track(view)
		return view, nil
	}}
}
