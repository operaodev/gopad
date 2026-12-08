package components

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// HeaderProps is a page header with an optional back button.
type HeaderProps struct {
	BackTestID  string
	BackLabel   string
	OnBack      func()
	TitleTestID string
	Title       func() string
	Subtitle    func() string
}

// PageHeader renders the title block shared by screens.
func PageHeader(props HeaderProps) core.Node {
	const (
		rootClass     = "flex items-center gap-3"
		backClass     = "flex size-9 shrink-0 items-center justify-center rounded border border-border text-text-muted transition-colors hover:bg-surface-hover hover:text-text"
		titleClass    = "text-xl font-semibold tracking-tight text-text"
		subtitleClass = "text-sm text-text-muted"
	)
	children := make([]core.Node, 0, 2)
	if props.OnBack != nil {
		children = append(children, base.Button{
			TestID: props.BackTestID,
			Class:  backClass,
			Label:  props.BackLabel,
			OnPress: func(core.PressEvent) {
				props.OnBack()
			},
			Children: []core.Node{core.Icon{Class: "size-4", SVG: lucide.ArrowLeft()}},
		})
	}
	children = append(children, core.View{Class: "flex min-w-0 flex-1 flex-col gap-0.5", Children: []core.Node{
		core.Text{TestID: props.TitleTestID, Class: titleClass, ContentFunc: props.Title},
		core.Text{Class: subtitleClass, ContentFunc: props.Subtitle},
	}})
	return core.View{Class: rootClass, Children: children}
}
