package main

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

func (m *appModel) primaryButton(testID string, label func() string, press func()) core.Node {
	return base.Button{
		TestID:    testID,
		Class:     primaryButtonClass,
		LabelFunc: label,
		OnPress:   func(core.PressEvent) { press() },
		Children: []core.Node{
			core.Text{ContentFunc: label},
		},
	}
}

func (m *appModel) secondaryButton(testID string, label func() string, press func(), danger bool) core.Node {
	class := secondaryButtonClass
	if danger {
		class = dangerButtonClass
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
