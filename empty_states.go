package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
)

func (m *appModel) homeEmptyState() core.Node {
	return core.Show{
		When: func() bool {
			return m.bluetooth.Get() == bluetoothOff && !hasDevice(m.connecting.Get())
		},
		Then: func(*core.Scope) core.Node { return m.bluetoothOffHero() },
		Else: func(*core.Scope) core.Node { return m.noControllerHero() },
	}
}

func (m *appModel) noControllerHero() core.Node {
	return core.View{
		TestID: "home-disconnected",
		Class:  "flex w-full max-w-md flex-col items-center gap-4 text-center",
		Children: []core.Node{
			core.Icon{
				TestID: "home-gamepad-off",
				Class:  "size-20",
				StyleFunc: func() core.Style {
					pal := m.cx.Palette()
					if hasDevice(m.connecting.Get()) {
						return core.Style{Color: pal.Accent}
					}
					return core.Style{Color: pal.TextMuted}
				},
				SVGFunc: func() *core.SVG {
					if hasDevice(m.connecting.Get()) {
						return appGamepadIcon()
					}
					return appGamepadIcon()
				},
			},
			core.View{Class: "flex flex-col items-center gap-1", Children: []core.Node{
				core.Text{
					TestID: "home-disconnected-title",
					Class:  pageTitleClass,
					ContentFunc: func() string {
						if hasDevice(m.connecting.Get()) {
							return locales.ConnectingTo(m.cx, deviceName(m.connecting.Get()))
						}
						return locales.NoControllerTitle(m.cx)
					},
				},
				core.Text{
					TestID: "home-disconnected-body",
					Class:  "max-w-md " + mutedTextClass,
					ContentFunc: func() string {
						if hasDevice(m.connecting.Get()) {
							return locales.ConnectingBody(m.cx)
						}
						return locales.NoControllerBody(m.cx)
					},
				},
			}},
			m.primaryButton("home-find", func() string {
				if hasDevice(m.connecting.Get()) {
					return locales.ManageController(m.cx)
				}
				return locales.FindController(m.cx)
			}, m.openConnection),
		},
	}
}

func (m *appModel) bluetoothOffHero() core.Node {
	return core.View{
		TestID: "home-bluetooth-off",
		Class:  "flex w-full max-w-md flex-col items-center gap-4 text-center",
		Children: []core.Node{
			core.Icon{
				TestID: "home-bluetooth-off-icon",
				Class:  "size-20",
				StyleFunc: func() core.Style {
					pal := m.cx.Palette()
					color, ok := pal.Colors["danger-text"]
					if !ok {
						color = pal.Danger
					}
					return core.Style{Color: color}
				},
				SVG: lucide.BluetoothOff(),
			},
			core.View{Class: "flex flex-col items-center gap-1", Children: []core.Node{
				core.Text{
					TestID:      "home-bluetooth-off-title",
					Class:       pageTitleClass,
					ContentFunc: func() string { return locales.BluetoothOff(m.cx) },
				},
				core.Text{
					TestID:      "home-bluetooth-off-body",
					Class:       "max-w-md " + mutedTextClass,
					ContentFunc: func() string { return locales.BluetoothOffDetail(m.cx) },
				},
			}},
			m.primaryButton("home-find", func() string { return locales.ScanAgain(m.cx) }, m.openConnection),
		},
	}
}
