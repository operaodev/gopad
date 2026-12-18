package components

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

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
		labelClass   = "text-[10px] font-semibold uppercase tracking-wider text-text-muted"
		gridClass    = "grid grid-cols-3 gap-1"
		cellBase     = "flex size-8 items-center justify-center rounded-md border transition-colors "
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
