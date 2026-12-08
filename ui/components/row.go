package components

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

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
		class        = "flex w-full items-center gap-3 border-b border-border px-4 py-3 text-left transition-colors hover:bg-surface-hover"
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
