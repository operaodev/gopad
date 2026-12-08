package components

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// ChoiceProps is a radio-like row for a list of options.
type ChoiceProps struct {
	TestID   string
	Label    func() string
	Selected func() bool
	OnPress  func()
}

// Choice renders one selectable row.
func Choice(props ChoiceProps) core.Node {
	const (
		rowClass    = "flex w-full items-center justify-between border-b border-border px-4 py-3 text-left text-sm transition-colors hover:bg-surface-hover"
		dotBase     = "size-3.5 rounded-sm "
		dotIdle     = "border border-text-muted"
		dotSelected = "border-2 border-selection-border bg-accent-fill"
	)
	return base.Button{
		TestID:   props.TestID,
		Role:     core.RoleRadio,
		Selected: props.Selected,
		Class:    rowClass,
		StyleFunc: func() core.Style {
			if props.Selected() {
				return core.Style{Background: core.RGBA(0x04f8f6, 0.12)}
			}
			return core.Style{}
		},
		LabelFunc: props.Label,
		OnPress: func(core.PressEvent) {
			props.OnPress()
		},
		Children: []core.Node{
			core.Text{
				ClassFunc: func() string {
					if props.Selected() {
						return "font-medium text-accent"
					}
					return "text-text"
				},
				ContentFunc: props.Label,
			},
			core.View{
				Class: dotBase,
				ClassFunc: func() string {
					if props.Selected() {
						return dotBase + dotSelected
					}
					return dotBase + dotIdle
				},
			},
		},
	}
}
