package main

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/operaodev/gopad/locales"
)

// accountPopover is the sidebar's account entry with its panel.
func (m *appModel) accountPopover() core.Node {
	return base.Popover{
		Open: m.accountOpen.Get,
		OnOpenChange: func(open bool, _ base.Reason) {
			if open {
				m.openAccount()
				return
			}
			m.closeAccount()
		},
		Placement:  core.PlaceRight,
		Align:      core.AlignEnd,
		Offset:     8,
		Margin:     8,
		Class:      "flex h-10 w-full items-center rounded px-1.5 text-[#5c6a76] dark:text-[#8f98a0] hover:bg-[#e4ebf2] dark:hover:bg-[#2a475e] hover:text-[#1b2838] dark:hover:text-[#c6d4df]",
		StyleFunc:  m.accountTriggerStyle,
		PopupClass: cardClass,
		PopupStyleFunc: func() core.Style {
			width := core.Points(260)
			if window := m.cx.Env().Window().Width; window > 0 {
				width = max(min(width, window-72), 200)
			}
			return core.Style{
				Width:    core.Pt(width),
				MaxWidth: core.Pt(width),
				Shadows:  []core.BoxShadow{ui.Shadow(0, 10, 28, -12, core.RGBA(0x000000, 0.75))},
			}
		},
		Trigger: m.sidebarTrigger(
			func() *core.SVG { return lucide.CircleUserRound() },
			func() string { return locales.AccountButton(m.cx) },
			"sidebar-account-label",
		),
		LabelFunc: func() string { return locales.AccountButton(m.cx) },
		TestID:    "account-trigger",
		Children:  []core.Node{m.accountPanel()},
	}
}

func (m *appModel) accountTriggerStyle() core.Style {
	if m.accountOpen.Get() {
		return m.activeSurfaceStyle()
	}
	return core.Style{}
}

func (m *appModel) accountPanel() core.Node {
	return core.View{TestID: "account-panel", Class: "flex flex-col gap-2 p-4", Children: []core.Node{
		core.Text{
			Class:       "text-sm font-semibold text-[#1b2838] dark:text-[#c6d4df]",
			ContentFunc: func() string { return locales.AccountTitle(m.cx) },
		},
		core.Text{
			Class:       "text-sm text-[#5c6a76] dark:text-[#8f98a0]",
			ContentFunc: func() string { return locales.AccountBody(m.cx) },
		},
	}}
}
