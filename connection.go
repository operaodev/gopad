package main

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/services"
)

// connectionButton is the sidebar entry that opens the connection screen.
func (m *appModel) connectionButton() core.Node {
	return m.sidebarItem(
		"devices-trigger",
		func() *core.SVG { return m.bluetoothStateIcon() },
		func() string { return locales.ConnectionSection(m.cx) },
		"sidebar-devices-label",
		func() bool { return m.screen.Get() == screenConnection },
		m.openConnection,
	)
}

// connectionScreen shows the connected controller and nearby devices with the
// same card layout as the settings screen.
func (m *appModel) connectionScreen() core.Node {
	return core.Scroll{TestID: "connection-screen", Class: "min-h-0 flex-1", Children: []core.Node{
		core.View{Class: "mx-auto flex w-full max-w-3xl flex-col gap-4 px-4 py-6 md:px-6", Children: []core.Node{
			m.pageHeader(pageHeader{
				backTestID:  "connection-back",
				back:        m.showDashboard,
				titleTestID: "connection-title",
				title:       func() string { return locales.ConnectionSection(m.cx) },
				subtitle:    func() string { return locales.DevicesPanelSubtitle(m.cx) },
			}),
			m.connectionNotice(),
			m.connectionConnectedCard(),
			m.connectionConnectingCard(),
			m.connectionDevicesCard(),
		}},
	}}
}

func (m *appModel) connectionNotice() core.Node {
	return core.Show{
		When: func() bool { return m.notice.Get().Title != "" },
		Then: func(*core.Scope) core.Node {
			return core.View{
				TestID:     "connect-notice",
				Class:      "flex items-start gap-2 rounded border border-[#e0b4b4] dark:border-[#6b3a3a] bg-[#fff1f1] dark:bg-[#241819] px-4 py-3",
				Role:       core.RoleStatus,
				LiveRegion: core.LiveRegionAssertive,
				Children: []core.Node{
					core.Icon{Class: "mt-0.5 size-4 shrink-0 text-[#b23b3b] dark:text-[#e17e76]", SVG: lucide.CircleAlert()},
					core.View{Class: "flex min-w-0 flex-col gap-0.5", Children: []core.Node{
						core.Text{
							TestID:      "connect-notice-title",
							Class:       "text-sm font-semibold text-[#b23b3b] dark:text-[#e17e76]",
							ContentFunc: func() string { return m.notice.Get().Title },
						},
						core.Text{
							TestID:      "connect-notice-detail",
							Class:       "text-xs text-[#1b2838] dark:text-[#c6d4df]",
							ContentFunc: func() string { return m.notice.Get().Detail },
						},
					}},
				},
			}
		},
	}
}

func (m *appModel) connectionConnectedCard() core.Node {
	return core.Show{
		When: func() bool { return hasDevice(m.connected.Get()) },
		Then: func(*core.Scope) core.Node {
			device := func() services.Device { return m.connected.Get() }
			return core.View{
				TestID: "connected",
				Class:  cardClass,
				Children: []core.Node{
					core.View{Class: cardHeaderClass, Children: []core.Node{
						core.Text{
							Class:       "text-sm font-semibold text-[#1b2838] dark:text-[#c6d4df]",
							ContentFunc: func() string { return locales.YourDevice(m.cx) },
						},
					}},
					core.View{Class: "flex items-center gap-3 px-4 py-3", Children: []core.Node{
						core.Icon{TestID: "connected-gamepad", Class: "size-9 shrink-0 text-[#0b74b8] dark:text-[#66c0f4]", SVG: lucide.Gamepad2()},
						core.View{Class: "flex min-w-0 flex-1 flex-col gap-0.5", Children: []core.Node{
							core.Text{
								Class:       "truncate text-sm font-semibold text-[#1b2838] dark:text-[#c6d4df]",
								ContentFunc: func() string { return deviceName(device()) },
							},
							core.Text{
								TestID:      "connected-detail",
								Class:       "truncate text-xs text-[#5c6a76] dark:text-[#8f98a0]",
								ContentFunc: func() string { return locales.ConnectedDetail(m.cx, deviceName(device())) },
							},
						}},
						base.Button{
							TestID:    "disconnect",
							Class:     "shrink-0 rounded border border-[#d9a3a0] dark:border-[#8f4a45] px-3 py-1.5 text-xs font-medium text-[#b23b3b] dark:text-[#e17e76] hover:bg-[#fdecec] dark:hover:bg-[#2a1a1c]",
							LabelFunc: func() string { return locales.Disconnect(m.cx) },
							OnPress:   func(core.PressEvent) { m.disconnectDevice() },
							Children: []core.Node{
								core.Text{ContentFunc: func() string { return locales.Disconnect(m.cx) }},
							},
						},
					}},
				},
			}
		},
	}
}

func (m *appModel) connectionConnectingCard() core.Node {
	return core.Show{
		When: func() bool { return hasDevice(m.connecting.Get()) },
		Then: func(*core.Scope) core.Node {
			device := func() services.Device { return m.connecting.Get() }
			return core.View{
				TestID: "connecting",
				Class:  cardClass + " flex items-center gap-3 px-4 py-3",
				Children: []core.Node{
					core.Icon{Class: "size-9 shrink-0 text-[#0b74b8] dark:text-[#66c0f4]", SVG: lucide.Gamepad2()},
					core.View{Class: "flex min-w-0 flex-1 flex-col gap-0.5", Children: []core.Node{
						core.Text{
							Class: "truncate text-sm font-semibold text-[#1b2838] dark:text-[#c6d4df]",
							ContentFunc: func() string {
								if m.canceling.Get() {
									return locales.Canceling(m.cx)
								}
								return locales.ConnectingTo(m.cx, deviceName(device()))
							},
						},
					}},
					base.Button{
						TestID: "cancel-connect",
						Class:  "shrink-0 rounded border border-[#cfd8e3] dark:border-[#2a475e] px-3 py-1.5 text-xs font-medium text-[#0b74b8] dark:text-[#66c0f4] hover:bg-[#e4ebf2] dark:hover:bg-[#2a475e] disabled:opacity-50",
						LabelFunc: func() string {
							return locales.CancelConnect(m.cx)
						},
						Disabled: func() bool { return m.canceling.Get() },
						OnPress:  func(core.PressEvent) { m.cancelConnect() },
						Children: []core.Node{
							core.Text{ContentFunc: func() string {
								if m.canceling.Get() {
									return locales.Canceling(m.cx)
								}
								return locales.CancelConnect(m.cx)
							}},
						},
					},
				},
			}
		},
	}
}

func (m *appModel) connectionDevicesCard() core.Node {
	return core.View{
		TestID: "devices-panel",
		Class:  cardClass,
		Children: []core.Node{
			core.View{Class: cardHeaderClass + " flex items-center justify-between gap-3", Children: []core.Node{
				core.Text{
					Class:       "text-sm font-semibold text-[#1b2838] dark:text-[#c6d4df]",
					ContentFunc: func() string { return locales.NearbyDevices(m.cx) },
				},
				base.Button{
					TestID: "scan-again",
					Class:  "flex items-center gap-1.5 rounded px-2 py-1 text-xs font-medium text-[#0b74b8] dark:text-[#66c0f4] hover:bg-[#e4ebf2] dark:hover:bg-[#2a475e] disabled:opacity-40",
					LabelFunc: func() string {
						return locales.ScanAgain(m.cx)
					},
					Disabled: func() bool {
						return hasDevice(m.connecting.Get()) || hasDevice(m.connected.Get())
					},
					OnPress: func(core.PressEvent) { m.rescan() },
					Children: []core.Node{
						core.Icon{
							TestID: "scan-icon",
							Class:  "size-3.5",
							SVG:    lucide.RefreshCw(),
							StyleFunc: func() core.Style {
								if m.scanning.Get() {
									return core.Style{Animation: core.KeyframeAnimation{Keyframes: core.KeyframesSpin}}
								}
								return core.Style{}
							},
						},
						core.Text{ContentFunc: func() string { return locales.ScanAgain(m.cx) }},
					},
				},
			}},
			m.deviceList(),
		},
	}
}

func (m *appModel) deviceList() core.Node {
	return core.List{
		TestID:        "devices",
		Count:         m.devices.Len,
		Key:           func(i int) any { return m.devices.KeyAt(i) },
		EstimatedSize: 52,
		StyleFunc: func() core.Style {
			rows := m.devices.Len()
			height := core.Points(168)
			if rows > 0 {
				height = core.Points(rows) * 52
			}
			return core.Style{Height: core.Pt(height)}
		},
		Empty: m.emptyState(),
		Row:   func(_ *core.Scope, row core.ListRow) core.Node { return m.deviceRow(row) },
	}
}

func (m *appModel) emptyState() core.Node {
	return core.View{
		Class: "flex h-full flex-col items-center justify-center gap-2 text-center",
		Children: []core.Node{
			core.Icon{Class: "size-10 text-[#5c6a76] dark:text-[#8f98a0]", SVG: lucide.Gamepad2()},
			core.Text{
				Class: "text-sm font-medium text-[#1b2838] dark:text-[#c6d4df]",
				ContentFunc: func() string {
					if m.scanning.Get() {
						return locales.Searching(m.cx)
					}
					return locales.NoDevices(m.cx)
				},
			},
			core.Text{
				Class:       "max-w-xs text-xs text-[#5c6a76] dark:text-[#8f98a0]",
				ContentFunc: func() string { return locales.NoDevicesHint(m.cx) },
			},
		},
	}
}

func (m *appModel) deviceRow(row core.ListRow) core.Node {
	current := func() services.Device {
		device, _ := m.devices.At(row.Index())
		return device
	}
	return base.Button{
		Class: "flex w-full items-center gap-3 border-b border-[#cfd8e3] dark:border-[#2a475e] px-4 py-3 text-left hover:bg-[#e4ebf2] dark:hover:bg-[#2a475e] disabled:opacity-50",
		LabelFunc: func() string {
			if hasDevice(m.connecting.Get()) && deviceKey(m.connecting.Get()) == deviceKey(current()) {
				return locales.ConnectingTo(m.cx, deviceName(current()))
			}
			return locales.ConnectTo(m.cx, deviceName(current()))
		},
		Disabled: func() bool {
			return hasDevice(m.connecting.Get()) || hasDevice(m.connected.Get())
		},
		OnPress: func(core.PressEvent) { m.connectDevice(current()) },
		Children: []core.Node{
			core.Text{
				Class:       "min-w-0 flex-1 truncate text-sm text-[#1b2838] dark:text-[#c6d4df]",
				ContentFunc: func() string { return deviceName(current()) },
				MaxLines:    1,
			},
			core.Text{
				ClassFunc: func() string {
					if _, ok := current().GetProtocol(); ok {
						return "shrink-0 text-xs text-[#0b74b8] dark:text-[#66c0f4]"
					}
					return "shrink-0 text-xs text-[#5c6a76] dark:text-[#8f98a0]"
				},
				ContentFunc: func() string {
					if _, ok := current().GetProtocol(); ok {
						return locales.Compatible(m.cx)
					}
					return locales.NotCompatible(m.cx)
				},
			},
			core.Text{
				Class: "shrink-0 text-xs font-medium text-[#0b74b8] dark:text-[#66c0f4]",
				ContentFunc: func() string {
					if hasDevice(m.connecting.Get()) && deviceKey(m.connecting.Get()) == deviceKey(current()) {
						if m.canceling.Get() {
							return locales.Canceling(m.cx)
						}
						return locales.Connecting(m.cx)
					}
					return locales.Connect(m.cx)
				},
			},
		},
	}
}

func (m *appModel) bluetoothStateIcon() *core.SVG {
	switch {
	case m.bluetooth.Get() == bluetoothOff:
		return lucide.BluetoothOff()
	case hasDevice(m.connected.Get()):
		return lucide.BluetoothConnected()
	case hasDevice(m.connecting.Get()) || m.scanning.Get():
		return lucide.BluetoothSearching()
	default:
		return lucide.Bluetooth()
	}
}
