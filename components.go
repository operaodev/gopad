package main

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// cardClass is the surface used by sections, screens and popover panels.
const cardClass = "rounded border border-[#cfd8e3] dark:border-[#2a475e] bg-white dark:bg-[#1b2838]"

// cardHeaderClass is the header strip above a card's rows.
const cardHeaderClass = "border-b border-[#cfd8e3] dark:border-[#2a475e] px-4 py-3"

func (m *appModel) primaryButton(testID string, label func() string, press func()) core.Node {
	return base.Button{
		TestID:    testID,
		Class:     "rounded bg-[#1a9fff] dark:bg-[#66c0f4] px-3 py-2 text-sm font-semibold text-white dark:text-[#171a21] hover:bg-[#0b74b8] dark:hover:bg-[#7fd0ff] active:bg-[#09639d] dark:active:bg-[#4aa8d8]",
		LabelFunc: label,
		OnPress:   func(core.PressEvent) { press() },
		Children: []core.Node{
			core.Text{ContentFunc: label},
		},
	}
}

func (m *appModel) secondaryButton(testID string, label func() string, press func(), danger bool) core.Node {
	class := "rounded border border-[#cfd8e3] dark:border-[#2a475e] bg-transparent px-3 py-2 text-sm font-medium text-[#1b2838] dark:text-[#c6d4df] hover:bg-[#e4ebf2] dark:hover:bg-[#2a475e]"
	if danger {
		class = "rounded border border-[#d9a3a0] dark:border-[#8f4a45] bg-transparent px-3 py-2 text-sm font-medium text-[#b23b3b] dark:text-[#e17e76] hover:bg-[#fdecec] dark:hover:bg-[#2a1a1c]"
	}
	return base.Button{
		TestID:    testID,
		Class:     class,
		LabelFunc: label,
		OnPress:   func(core.PressEvent) { press() },
		Children: []core.Node{
			core.Text{ContentFunc: label},
		},
	}
}
