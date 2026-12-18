package screens

import (
	"github.com/nsgo-dev/nsgo/core"
)

// ConfigurationProps is the shell around one controller editor.
type ConfigurationProps struct {
	ScreenTestID string
	ScrollTestID string
	Subtitle     string

	Editor core.Node
	Footer core.Node
}

// Configuration renders the scrolling editor and fixed footer.
func Configuration(props ConfigurationProps) core.Node {
	const (
		screenClass  = "flex min-h-0 flex-1 flex-col"
		pageClass    = "mx-auto flex w-full max-w-6xl flex-col gap-4 px-4 py-6 md:px-6"
		pageSubtitle = "text-sm text-text-muted"
	)
	return core.View{TestID: props.ScreenTestID, Class: screenClass, Children: []core.Node{
		core.Scroll{TestID: props.ScrollTestID, Class: "min-h-0 flex-1", Children: []core.Node{
			core.View{Class: pageClass, Children: []core.Node{
				core.Text{Class: pageSubtitle, ContentFunc: func() string { return props.Subtitle }},
				props.Editor,
			}},
		}},
		props.Footer,
	}}
}
