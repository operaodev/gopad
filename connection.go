package main

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/services"
	"github.com/operaodev/gopad/ui/screens"
)

// connectionButton is the sidebar entry that opens the connection screen.
func (m *appModel) connectionButton() core.Node {
	return m.sidebarItemHighlight(
		"devices-trigger",
		func() *core.SVG { return m.bluetoothStateIcon() },
		func() string { return locales.ConnectionSection(m.cx) },
		"sidebar-devices-label",
		func() bool { return m.screen.Get() == screenConnection },
		func() bool { return hasDevice(m.connected.Get()) || hasDevice(m.connecting.Get()) },
		m.openConnection,
	)
}

// connectionScreen shows the connected controller and nearby devices with the
// same card layout as the settings screen.
func (m *appModel) connectionScreen() core.Node {
	return screens.Connection(screens.ConnectionProps{
		ScreenTestID: "connection-screen",
		TitleTestID:  "connection-title",
		Title:        locales.ConnectionSection(m.cx),
		Subtitle:     locales.DevicesPanelSubtitle(m.cx),
		Icon:         appGamepadIcon,
		Notice: func() *screens.ConnectionNotice {
			notice := m.notice.Get()
			if notice.Title == "" {
				return nil
			}
			return &screens.ConnectionNotice{Title: notice.Title, Detail: notice.Detail}
		},
		Connected: func() *screens.ConnectedDevice {
			device := m.connected.Get()
			if !hasDevice(device) {
				return nil
			}
			name := deviceName(device)
			return &screens.ConnectedDevice{
				Title:           locales.YourDevice(m.cx),
				Name:            name,
				Detail:          locales.ConnectedDetail(m.cx, name),
				DisconnectLabel: locales.Disconnect(m.cx),
				OnDisconnect:    m.disconnectDevice,
			}
		},
		Connecting: func() *screens.ConnectingDevice {
			device := m.connecting.Get()
			if !hasDevice(device) {
				return nil
			}
			label := locales.CancelConnect(m.cx)
			if m.canceling.Get() {
				label = locales.Canceling(m.cx)
			}
			return &screens.ConnectingDevice{
				Name:        locales.ConnectingTo(m.cx, deviceName(device)),
				CancelLabel: label,
				Busy:        m.canceling.Get,
				OnCancel:    m.cancelConnect,
			}
		},
		DevicesTitle:   locales.NearbyDevices(m.cx),
		ScanAgainLabel: locales.ScanAgain(m.cx),
		Scanning:       m.scanning.Get,
		ScanDisabled: func() bool {
			return hasDevice(m.connecting.Get()) || hasDevice(m.connected.Get())
		},
		OnScan:     m.rescan,
		DeviceList: m.deviceList(),
	})
}

func (m *appModel) deviceList() core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		count := m.devices.Len()
		if count == 0 {
			return core.View{
				TestID:   "devices",
				Class:    "flex min-h-64 items-center justify-center",
				Children: []core.Node{m.emptyState()},
			}
		}
		rows := make([]core.Node, 0, count)
		for index := 0; index < count; index++ {
			rows = append(rows, m.deviceRow(index))
		}
		return core.View{
			TestID:   "devices",
			Class:    "flex flex-col",
			Children: rows,
		}
	})
}

func (m *appModel) emptyState() core.Node {
	return core.View{
		Class: "flex flex-col items-center justify-center gap-2 text-center",
		Children: []core.Node{
			core.Icon{Class: "size-10 text-text-muted", SVG: appGamepadIcon()},
			core.Text{
				Class: rowTitleClass,
				ContentFunc: func() string {
					if m.scanning.Get() {
						return locales.Searching(m.cx)
					}
					return locales.NoDevices(m.cx)
				},
			},
			core.Text{
				Class:       "max-w-xs text-xs text-text-muted",
				ContentFunc: func() string { return locales.NoDevicesHint(m.cx) },
			},
		},
	}
}

func (m *appModel) deviceRow(index int) core.Node {
	current := func() services.Device {
		device, _ := m.devices.At(index)
		return device
	}
	return base.Button{
		Class: "flex w-full items-center gap-3 border-b border-border px-4 py-3 text-left hover:bg-surface-hover disabled:opacity-50",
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
				Class:       "min-w-0 flex-1 truncate text-sm text-text",
				ContentFunc: func() string { return deviceName(current()) },
				MaxLines:    1,
			},
			core.Text{
				ClassFunc: func() string {
					if _, ok := current().GetProtocol(); ok {
						return "shrink-0 text-xs text-accent"
					}
					return "shrink-0 text-xs text-text-muted"
				},
				ContentFunc: func() string {
					if _, ok := current().GetProtocol(); ok {
						return locales.Compatible(m.cx)
					}
					return locales.NotCompatible(m.cx)
				},
			},
			core.Text{
				Class: "shrink-0 text-xs font-medium text-accent",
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
