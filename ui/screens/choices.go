package screens

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/ui/components"
)

// Choice is one option in a Choices screen.
type Choice struct {
	TestID   string
	Label    func() string
	Selected func() bool
	OnPress  func()
}

// ChoicesProps is a settings-style list with a back button.
type ChoicesProps struct {
	ScreenTestID string
	TitleTestID  string
	BackTestID   string
	BackLabel    string
	Title        string
	Subtitle     string
	Options      []Choice
	OnBack       func()
}

// Choices renders a back-navigable list of radio rows.
func Choices(props ChoicesProps) core.Node {
	const (
		pageClass    = "mx-auto flex w-full max-w-3xl flex-col gap-4 px-4 py-6 md:px-6"
		headerClass  = "flex items-center gap-3"
		backClass    = "flex size-9 shrink-0 items-center justify-center rounded border border-border text-text-muted transition-colors hover:bg-surface-hover hover:text-text"
		pageTitle    = "text-xl font-semibold tracking-tight text-text"
		pageSubtitle = "text-sm text-text-muted"
		cardClass    = "rounded border border-border bg-surface"
	)
	options := make([]core.Node, 0, len(props.Options))
	for _, option := range props.Options {
		option := option
		options = append(options, components.Choice(components.ChoiceProps{
			TestID:   option.TestID,
			Label:    option.Label,
			Selected: option.Selected,
			OnPress:  option.OnPress,
		}))
	}
	return core.Scroll{TestID: props.ScreenTestID, Class: "min-h-0 flex-1", Children: []core.Node{
		core.View{Class: pageClass, Children: []core.Node{
			core.View{Class: headerClass, Children: []core.Node{
				base.Button{
					TestID: props.BackTestID,
					Class:  backClass,
					Label:  props.BackLabel,
					OnPress: func(core.PressEvent) {
						props.OnBack()
					},
					Children: []core.Node{core.Icon{Class: "size-4", SVG: lucide.ArrowLeft()}},
				},
				core.View{Class: "flex min-w-0 flex-1 flex-col gap-0.5", Children: []core.Node{
					core.Text{TestID: props.TitleTestID, Class: pageTitle, ContentFunc: func() string { return props.Title }},
					core.Text{Class: pageSubtitle, ContentFunc: func() string { return props.Subtitle }},
				}},
			}},
			core.View{Class: cardClass, Children: options},
		}},
	}}
}
