package screens

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/operaodev/gopad/ui/components"
)

// Choice is one option in a Choices screen.
type Choice struct {
	TestID   string
	Label    func() string
	Selected func() bool
	OnPress  func()
}

// ChoicesProps is a settings-style list.
type ChoicesProps struct {
	ScreenTestID string
	Subtitle     string
	Options      []Choice
}

// Choices renders a list of radio rows.
func Choices(props ChoicesProps) core.Node {
	const (
		pageClass    = "mx-auto flex w-full max-w-3xl flex-col gap-4 px-4 py-6 md:px-6"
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
			core.Text{Class: pageSubtitle, ContentFunc: func() string { return props.Subtitle }},
			core.View{Class: cardClass, Children: options},
		}},
	}}
}
