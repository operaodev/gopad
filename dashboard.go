package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/services"
)

func (m *appModel) body() core.Node {
	return core.Show{
		When: func() bool { return hasDevice(m.connected.Get()) },
		Then: func(*core.Scope) core.Node {
			return core.Scroll{Class: "min-h-0 flex-1", Children: []core.Node{
				core.View{Class: "mx-auto flex w-full max-w-5xl flex-col gap-4 px-4 py-6 md:px-6", Children: []core.Node{
					m.connectedHero(),
					m.settingsPlaceholder(),
				}},
			}}
		},
		Else: func(*core.Scope) core.Node {
			return core.View{Class: "flex min-h-0 flex-1 items-center justify-center px-4 py-8", Children: []core.Node{
				m.homeEmptyState(),
			}}
		},
	}
}

func (m *appModel) homeEmptyState() core.Node {
	return core.Show{
		When: func() bool {
			return m.bluetooth.Get() == bluetoothOff && !hasDevice(m.connecting.Get())
		},
		Then: func(*core.Scope) core.Node { return m.bluetoothOffHero() },
		Else: func(*core.Scope) core.Node { return m.noControllerHero() },
	}
}

func (m *appModel) connectedHero() core.Node {
	device := func() services.Device { return m.connected.Get() }
	return core.View{
		TestID: "home-connected",
		Class:  cardClass + " flex flex-col gap-4 p-4 md:flex-row md:items-center md:justify-between",
		Children: []core.Node{
			core.View{Class: "flex min-w-0 items-center gap-3", Children: []core.Node{
				core.Icon{TestID: "connected-gamepad", Class: "size-10 shrink-0 text-[#0b74b8] dark:text-[#66c0f4]", SVG: lucide.Gamepad2()},
				core.View{Class: "flex min-w-0 flex-col gap-1", Children: []core.Node{
					core.Text{
						Class:       "truncate text-xl font-semibold tracking-tight text-[#1b2838] dark:text-[#c6d4df]",
						ContentFunc: func() string { return deviceName(device()) },
					},
					core.Text{
						Class:       "text-sm text-[#5c6a76] dark:text-[#8f98a0]",
						ContentFunc: func() string { return locales.ReadyToConfigure(m.cx) },
					},
				}},
			}},
			core.View{Class: "flex flex-wrap items-center gap-2", Children: []core.Node{
				m.primaryButton("home-manage", func() string { return locales.ManageController(m.cx) }, m.openControllerConfiguration),
				m.secondaryButton("home-disconnect", func() string { return locales.Disconnect(m.cx) }, m.disconnectDevice, true),
			}},
		},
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
					if hasDevice(m.connecting.Get()) {
						return core.Style{Color: core.RGB(0x66c0f4)}
					}
					return core.Style{Color: core.RGB(0x8f98a0)}
				},
				SVGFunc: func() *core.SVG {
					if hasDevice(m.connecting.Get()) {
						return lucide.Gamepad2()
					}
					return gamepadOffIcon()
				},
			},
			core.View{Class: "flex flex-col items-center gap-1", Children: []core.Node{
				core.Text{
					TestID: "home-disconnected-title",
					Class:  "text-xl font-semibold tracking-tight text-[#1b2838] dark:text-[#c6d4df]",
					ContentFunc: func() string {
						if hasDevice(m.connecting.Get()) {
							return locales.ConnectingTo(m.cx, deviceName(m.connecting.Get()))
						}
						return locales.NoControllerTitle(m.cx)
					},
				},
				core.Text{
					TestID: "home-disconnected-body",
					Class:  "max-w-md text-sm text-[#5c6a76] dark:text-[#8f98a0]",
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
				TestID:    "home-bluetooth-off-icon",
				Class:     "size-20",
				StyleFunc: func() core.Style { return core.Style{Color: core.RGB(0xe17e76)} },
				SVG:       lucide.BluetoothOff(),
			},
			core.View{Class: "flex flex-col items-center gap-1", Children: []core.Node{
				core.Text{
					TestID:      "home-bluetooth-off-title",
					Class:       "text-xl font-semibold tracking-tight text-[#1b2838] dark:text-[#c6d4df]",
					ContentFunc: func() string { return locales.BluetoothOff(m.cx) },
				},
				core.Text{
					TestID:      "home-bluetooth-off-body",
					Class:       "max-w-md text-sm text-[#5c6a76] dark:text-[#8f98a0]",
					ContentFunc: func() string { return locales.BluetoothOffDetail(m.cx) },
				},
			}},
			m.primaryButton("home-find", func() string { return locales.ScanAgain(m.cx) }, m.openConnection),
		},
	}
}

func (m *appModel) settingsPlaceholder() core.Node {
	return core.View{
		Class: cardClass + " flex flex-col gap-3 p-4 md:flex-row md:items-center md:justify-between",
		Children: []core.Node{
			core.View{Class: "flex items-start gap-3", Children: []core.Node{
				core.Icon{Class: "mt-0.5 size-5 shrink-0 text-[#5c6a76] dark:text-[#8f98a0]", SVG: lucide.SlidersHorizontal()},
				core.View{Class: "flex flex-col gap-1", Children: []core.Node{
					core.Text{
						Class:       "text-sm font-semibold text-[#1b2838] dark:text-[#c6d4df]",
						ContentFunc: func() string { return locales.SettingsTitle(m.cx) },
					},
					core.Text{
						Class:       "max-w-xl text-sm text-[#5c6a76] dark:text-[#8f98a0]",
						ContentFunc: func() string { return locales.SettingsBody(m.cx) },
					},
				}},
			}},
			core.Text{
				Class:       "self-start text-xs text-[#5c6a76] dark:text-[#8f98a0] md:self-auto",
				ContentFunc: func() string { return locales.ComingSoon(m.cx) },
			},
		},
	}
}
