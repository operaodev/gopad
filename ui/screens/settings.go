package screens

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/operaodev/gopad/ui/components"
)

// SettingsItem is one row in the settings list.
type SettingsItem struct {
	TestID  string
	Icon    func() *core.SVG
	Title   string
	Detail  string
	OnPress func()
}

// SettingsProps describes the Settings screen without tying it to the app
// model.
type SettingsProps struct {
	Title        string
	Subtitle     string
	SectionTitle string
	Items        []SettingsItem
}

// Settings renders the Settings screen.
func Settings(props SettingsProps) core.Node {
	const (
		pageClass    = "mx-auto flex w-full max-w-3xl flex-col gap-4 px-4 py-6 md:px-6"
		cardClass    = "rounded border border-border bg-surface"
		headerClass  = "border-b border-border px-4 py-3"
		titleClass   = "text-sm font-semibold text-text"
		pageTitle    = "text-xl font-semibold tracking-tight text-text"
		pageSubtitle = "text-sm text-text-muted"
	)
	items := make([]core.Node, 0, len(props.Items))
	for _, item := range props.Items {
		item := item
		items = append(items, components.Row(components.RowProps{
			TestID:  item.TestID,
			Icon:    item.Icon,
			Title:   func() string { return item.Title },
			Detail:  func() string { return item.Detail },
			OnPress: item.OnPress,
		}))
	}
	return core.Scroll{TestID: "settings-screen", Class: "min-h-0 flex-1", Children: []core.Node{
		core.View{Class: pageClass, Children: []core.Node{
			core.View{Class: "flex min-w-0 flex-1 flex-col gap-0.5", Children: []core.Node{
				core.Text{TestID: "settings-title", Class: pageTitle, ContentFunc: func() string { return props.Title }},
				core.Text{Class: pageSubtitle, ContentFunc: func() string { return props.Subtitle }},
			}},
			core.View{Class: cardClass, Children: []core.Node{
				core.View{Class: headerClass, Children: []core.Node{
					core.Text{Class: titleClass, ContentFunc: func() string { return props.SectionTitle }},
				}},
				core.View{Children: items},
			}},
		}},
	}}
}
