package screens

import (
	"github.com/nsgo-dev/nsgo/core"
)

// GamepadProps describes the connected controller screen. The preview and
// options are built by the caller.
type GamepadProps struct {
	ScreenTestID string
	Subtitle     string
	Connected    func() bool

	Preview core.Node
	Options core.Node
	Empty   core.Node
}

// Gamepad renders the connected controller screen or its empty state.
func Gamepad(props GamepadProps) core.Node {
	const (
		pageClass    = "mx-auto flex w-full max-w-5xl flex-col gap-4 px-4 py-6 md:px-6"
		pageSubtitle = "text-sm text-text-muted"
		emptyClass   = "flex min-h-0 flex-1 items-center justify-center px-4 py-8"
	)
	return core.Show{
		When: props.Connected,
		Then: func(*core.Scope) core.Node {
			return core.Scroll{TestID: props.ScreenTestID, Class: "min-h-0 flex-1", Children: []core.Node{
				core.View{Class: pageClass, Children: []core.Node{
					core.Text{Class: pageSubtitle, ContentFunc: func() string { return props.Subtitle }},
					props.Preview,
					props.Options,
				}},
			}}
		},
		Else: func(*core.Scope) core.Node {
			return core.View{TestID: props.ScreenTestID, Class: emptyClass, Children: []core.Node{props.Empty}}
		},
	}
}
