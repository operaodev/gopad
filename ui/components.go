// Stateless reusable UI controls shared by all screens.
package ui

import (
	"fmt"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

func (m *appModel) primaryButton(testID string, label func() string, press func()) core.Node {
	return base.Button{
		TestID:    testID,
		Class:     primaryButtonClass,
		LabelFunc: label,
		OnPress:   func(core.PressEvent) { press() },
		Children: []core.Node{
			core.Text{ContentFunc: label},
		},
	}
}

func (m *appModel) secondaryButton(testID string, label func() string, press func(), danger bool) core.Node {
	class := secondaryButtonClass
	if danger {
		class = dangerButtonClass
	}
	return base.Button{
		TestID:    testID,
		Class:     class,
		LabelFunc: label,
		OnPress:   func(core.PressEvent) { press() },
		Children: []core.Node{
			core.Text{ContentFunc: label},
		},
	}
}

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
		rowClass    = "flex min-h-12 w-full items-center justify-between gap-3 border-b border-line px-4 py-3.5 text-left text-sm transition-colors hover:bg-surface-hover"
		dotBase     = "flex size-5 shrink-0 items-center justify-center rounded-full border "
		dotIdle     = "border-text-muted/50"
		dotSelected = "border-selection-border bg-accent-fill"
	)
	return base.Button{
		TestID:   props.TestID,
		Role:     core.RoleRadio,
		Selected: props.Selected,
		Class:    rowClass,
		StyleFunc: func() core.Style {
			if props.Selected() {
				return core.Style{Background: core.ColorSelection}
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
						return "font-semibold text-text"
					}
					return "text-text"
				},
				ContentFunc: props.Label,
			},
			core.View{
				ClassFunc: func() string {
					if props.Selected() {
						return dotBase + dotSelected
					}
					return dotBase + dotIdle
				},
				Children: []core.Node{
					core.Show{
						When: props.Selected,
						Then: func(*core.Scope) core.Node {
							return core.Icon{Class: "size-3 text-accent-ink", SVG: lucide.Check()}
						},
					},
				},
			},
		},
	}
}

// Direction is one of eight compass directions, plus neutral in the center.
type Direction uint8

const (
	DirectionNeutral Direction = iota
	DirectionUp
	DirectionUpRight
	DirectionRight
	DirectionDownRight
	DirectionDown
	DirectionDownLeft
	DirectionLeft
	DirectionUpLeft
)

// String names the direction for test IDs and default labels.
func (d Direction) String() string {
	switch d {
	case DirectionUp:
		return "up"
	case DirectionUpRight:
		return "up-right"
	case DirectionRight:
		return "right"
	case DirectionDownRight:
		return "down-right"
	case DirectionDown:
		return "down"
	case DirectionDownLeft:
		return "down-left"
	case DirectionLeft:
		return "left"
	case DirectionUpLeft:
		return "up-left"
	default:
		return "neutral"
	}
}

// DirectionPadProps is a compact three-by-three directional control.
type DirectionPadProps struct {
	TestID   string
	Label    string
	Name     func(Direction) string
	Selected func(Direction) bool
	OnSelect func(Direction)
}

var directionGrid = [3][3]Direction{
	{DirectionUpLeft, DirectionUp, DirectionUpRight},
	{DirectionLeft, DirectionNeutral, DirectionRight},
	{DirectionDownLeft, DirectionDown, DirectionDownRight},
}

// DirectionPad renders the control without owning any state.
func DirectionPad(props DirectionPadProps) core.Node {
	const (
		rootClass    = "flex flex-col items-center gap-1.5"
		labelClass   = "text-[11px] font-medium text-text-muted"
		gridClass    = "grid grid-cols-3 gap-1"
		cellBase     = "flex size-9 items-center justify-center rounded-lg border transition-colors "
		cellIdle     = "border-border bg-inset-soft text-text-muted hover:border-selection-border hover:text-text"
		cellSelected = "border-selection-border bg-selected-fill text-accent"
		iconClass    = "size-3.5"
	)
	name := props.Name
	if name == nil {
		name = func(directions Direction) string { return directions.String() }
	}
	cells := make([]core.Node, 0, 9)
	for _, row := range directionGrid {
		for _, direction := range row {
			direction := direction
			class := cellBase + cellIdle
			if props.Selected != nil && props.Selected(direction) {
				class = cellBase + cellSelected
			}
			cells = append(cells, base.Button{
				TestID: props.TestID + "-" + direction.String(),
				Class:  class,
				Label:  props.Label + " " + name(direction),
				OnPress: func(core.PressEvent) {
					if props.OnSelect != nil {
						props.OnSelect(direction)
					}
				},
				Children: []core.Node{core.Icon{Class: iconClass, SVG: directionIcon(direction)}},
			})
		}
	}
	return core.View{
		Class: rootClass,
		Children: []core.Node{
			core.Text{
				Class:       labelClass,
				ContentFunc: func() string { return props.Label },
			},
			core.View{
				Class:    gridClass,
				Children: cells,
			},
		},
	}
}

func directionIcon(direction Direction) *core.SVG {
	switch direction {
	case DirectionUp:
		return lucide.ArrowUp()
	case DirectionUpRight:
		return lucide.ArrowUpRight()
	case DirectionRight:
		return lucide.ArrowRight()
	case DirectionDownRight:
		return lucide.ArrowDownRight()
	case DirectionDown:
		return lucide.ArrowDown()
	case DirectionDownLeft:
		return lucide.ArrowDownLeft()
	case DirectionLeft:
		return lucide.ArrowLeft()
	case DirectionUpLeft:
		return lucide.ArrowUpLeft()
	default:
		return lucide.Dot()
	}
}

// FeatureCardProps describes a large navigation card for one controller
// feature. It is presentation only; the caller owns availability and action.
type FeatureCardProps struct {
	TestID  string
	Icon    func() *core.SVG
	Title   func() string
	Detail  func() string
	OnPress func()
}

// FeatureCard renders a tactile card used by the Gamepad feature grid.
func FeatureCard(props FeatureCardProps) core.Node {
	const (
		class       = cardClass + " group flex w-full items-center gap-3 p-3.5 text-left transition-colors hover:border-selection-border hover:bg-surface-hover md:p-4"
		iconTile    = "flex size-10 shrink-0 items-center justify-center rounded-lg bg-accent-soft text-accent"
		iconClass   = "size-5"
		titleClass  = "text-sm font-semibold text-text"
		detailClass = "text-xs text-text-muted"
		arrowClass  = "size-4 shrink-0 text-text-muted transition-transform group-hover:translate-x-0.5"
	)
	return base.Button{
		TestID:    props.TestID,
		Class:     class,
		LabelFunc: props.Title,
		OnPress: func(core.PressEvent) {
			if props.OnPress != nil {
				props.OnPress()
			}
		},
		Children: []core.Node{
			core.View{
				Class: iconTile,
				Children: []core.Node{
					core.Icon{
						Class:   iconClass,
						SVGFunc: props.Icon,
					},
				},
			},
			core.View{
				Class: "flex min-w-0 flex-1 flex-col gap-0.5",
				Children: []core.Node{
					core.Text{
						Class:       titleClass,
						ContentFunc: props.Title,
					},
					core.Text{
						Class:       detailClass,
						ContentFunc: props.Detail,
					},
				},
			},
			core.Icon{
				Class: arrowClass,
				SVG:   lucide.ChevronRight(),
			},
		},
	}
}

// RowProps is a navigation row with an icon, a title, an optional detail and
// a chevron. It is presentation only: the caller owns the action.
type RowProps struct {
	TestID      string
	Icon        func() *core.SVG
	Title       func() string
	Detail      func() string
	OnPress     func()
	Danger      bool
	Last        bool
	HideChevron bool
}

// Row renders the row used by Settings and other option lists.
func Row(props RowProps) core.Node {
	const (
		class        = "flex min-h-12 w-full items-center gap-3 border-b border-line px-4 py-3 text-left transition-colors hover:bg-surface-hover"
		titleClass   = "text-sm font-medium text-text"
		detailClass  = "text-xs text-text-muted"
		dangerTitle  = "text-sm font-medium text-danger-text"
		dangerDetail = "text-xs text-danger-text"
	)
	rowClass := class
	if props.Last {
		rowClass += " border-b-0"
	}
	title, detail := titleClass, detailClass
	iconClass := "size-5 shrink-0 text-text-muted"
	if props.Danger {
		title, detail = dangerTitle, dangerDetail
		iconClass = "size-5 shrink-0 text-danger-text"
	}
	children := make([]core.Node, 0, 3)
	if props.Icon != nil {
		children = append(children, core.Icon{Class: iconClass, SVG: props.Icon()})
	}
	textChildren := []core.Node{
		core.Text{Class: title, ContentFunc: props.Title},
	}
	if props.Detail != nil {
		textChildren = append(textChildren, core.Text{Class: detail, ContentFunc: props.Detail})
	}
	children = append(children, core.View{Class: "flex min-w-0 flex-1 flex-col gap-0.5", Children: textChildren})
	if !props.HideChevron {
		children = append(children, core.Icon{Class: "size-4 shrink-0 text-text-muted", SVG: lucide.ChevronRight()})
	}
	return base.Button{
		TestID:    props.TestID,
		Class:     rowClass,
		LabelFunc: props.Title,
		OnPress: func(core.PressEvent) {
			if props.OnPress != nil {
				props.OnPress()
			}
		},
		Children: children,
	}
}

// StepperProps is a labelled numeric control with a minus and a plus.
type StepperProps struct {
	TestID   string
	Label    string
	Value    int
	Min      int
	Max      int
	Step     int
	Unit     string
	Format   func(int) string
	OnChange func(int)
}

// Stepper renders the control. It keeps no state of its own.
func Stepper(props StepperProps) core.Node {
	const (
		rootClass  = "flex items-center gap-2 rounded-lg border border-line bg-surface px-2 py-1.5"
		labelClass = "text-[11px] font-medium text-text-muted"
		valueClass = "min-w-14 text-center font-mono text-xs font-semibold tabular-nums text-text"
		buttonBase = "flex size-9 items-center justify-center rounded-lg border border-border text-text-muted hover:bg-surface-hover hover:text-text disabled:opacity-40 md:size-8"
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
		if props.Max > 0 && next > props.Max {
			next = props.Max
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
		Disabled: func() bool {
			return props.Max > 0 && props.Value >= props.Max
		},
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

// Tab is one option in a Tabs bar.
type Tab struct {
	Key         string
	Label       string
	LabelFunc   func() string
	TestID      string
	LabelTestID string
	Selected    bool
	Dirty       bool
}

// Tabs renders a compact segmented navigation bar. It owns no state: the
// caller decides what is selected and what a press means.
func Tabs(tabs []Tab, onSelect func(string), class string, styles ...core.Style) core.Node {
	const (
		baseClass    = "flex flex-wrap items-center gap-1 self-start rounded-xl border border-border bg-inset-soft p-1"
		itemBase     = "relative inline-flex min-h-10 shrink-0 items-center justify-center rounded-lg border px-3.5 py-2 text-sm font-medium transition-colors "
		itemIdle     = "border-transparent text-text-muted hover:bg-surface hover:text-text"
		itemSelected = "border-border bg-surface text-accent shadow-sm"
		dirtyClass   = "absolute right-1.5 top-1.5 size-1.5 rounded-full bg-[#e7a84e]"
	)
	if class == "" {
		class = baseClass
	}
	children := make([]core.Node, 0, len(tabs))
	for _, tab := range tabs {
		tab := tab
		itemClass := itemBase + itemIdle
		if tab.Selected {
			itemClass = itemBase + itemSelected
		}
		label := func() string {
			if tab.LabelFunc != nil {
				return tab.LabelFunc()
			}
			return tab.Label
		}
		children = append(children, base.Button{
			TestID:    tab.TestID,
			Class:     itemClass,
			LabelFunc: label,
			OnPress: func(core.PressEvent) {
				onSelect(tab.Key)
			},
			Children: []core.Node{
				core.Text{TestID: tab.LabelTestID, ContentFunc: label},
				core.Show{When: func() bool { return tab.Dirty }, Then: func(*core.Scope) core.Node {
					return core.View{Class: dirtyClass}
				}},
			},
		})
	}
	node := core.View{Class: class, Children: children}
	if len(styles) > 0 {
		node.Style = styles[0]
	}
	return node
}
