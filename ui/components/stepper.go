package components

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// StepperProps is a labelled numeric control with a minus and a plus.
type StepperProps struct {
	TestID   string
	Label    string
	Value    int
	Min      int
	Step     int
	Unit     string
	Format   func(int) string
	OnChange func(int)
}

// Stepper renders the control. It keeps no state of its own.
func Stepper(props StepperProps) core.Node {
	const (
		rootClass  = "flex items-center gap-2 rounded-lg border border-line bg-surface px-2 py-1.5"
		labelClass = "text-[11px] font-semibold uppercase tracking-wide text-text-muted"
		valueClass = "min-w-14 text-center text-xs font-semibold text-text"
		buttonBase = "flex size-7 items-center justify-center rounded-md border border-border text-text-muted hover:bg-surface-hover hover:text-text disabled:opacity-40"
	)
	format := props.Format
	if format == nil {
		format = func(value int) string { return fmt.Sprintf("%d %s", value, props.Unit) }
	}
	change := func(delta int) {
		if delta < 0 && props.Value <= props.Min {
			return
		}
		next := props.Value + delta
		if next < props.Min {
			next = props.Min
		}
		if next == props.Value {
			return
		}
		if props.OnChange != nil {
			props.OnChange(next)
		}
	}
	down := base.Button{
		TestID: props.TestID + "-down",
		Class:  buttonBase,
		Label:  "-" + format(props.Step),
		Disabled: func() bool {
			return props.Value <= props.Min
		},
		OnPress: func(core.PressEvent) {
			change(-props.Step)
		},
		Children: []core.Node{core.Icon{Class: "size-3.5", SVG: lucide.Minus()}},
	}
	up := base.Button{
		TestID: props.TestID + "-up",
		Class:  buttonBase,
		Label:  "+" + format(props.Step),
		OnPress: func(core.PressEvent) {
			change(props.Step)
		},
		Children: []core.Node{core.Icon{Class: "size-3.5", SVG: lucide.Plus()}},
	}
	children := make([]core.Node, 0, 4)
	if props.Label != "" {
		children = append(children, core.Text{Class: labelClass, ContentFunc: func() string { return props.Label }})
	}
	children = append(children, down,
		core.Text{Class: valueClass, ContentFunc: func() string { return format(props.Value) }},
		up,
	)
	return core.View{Class: rootClass, Children: children}
}
