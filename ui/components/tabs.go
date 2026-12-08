package components

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// Tab is one option in a Tabs bar.
type Tab struct {
	Key      string
	Label    string
	TestID   string
	Selected bool
	Dirty    bool
}

// Tabs renders a compact segmented navigation bar. It owns no state: the
// caller decides what is selected and what a press means.
func Tabs(tabs []Tab, onSelect func(string), class string) core.Node {
	const (
		baseClass    = "flex flex-wrap items-center gap-1 rounded-lg border border-border bg-inset-soft p-1"
		itemBase     = "relative rounded-md border px-3 py-2 text-sm font-medium transition-colors "
		itemIdle     = "border-transparent text-text-muted hover:bg-surface hover:text-text"
		itemSelected = "border-selection-border bg-selected-fill text-accent shadow-sm"
		dirtyClass   = "absolute right-1 top-1 size-1.5 rounded-full bg-[#e1a14b]"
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
		children = append(children, base.Button{
			TestID: tab.TestID,
			Class:  itemClass,
			Label:  tab.Label,
			OnPress: func(core.PressEvent) {
				onSelect(tab.Key)
			},
			Children: []core.Node{
				core.Text{ContentFunc: func() string { return tab.Label }},
				core.Show{When: func() bool { return tab.Dirty }, Then: func(*core.Scope) core.Node {
					return core.View{Class: dirtyClass}
				}},
			},
		})
	}
	return core.View{Class: class, Children: children}
}
