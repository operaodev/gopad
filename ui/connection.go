// Connection screen and BLE scan/connect orchestration. Low-level transport,
// device types, scan filtering and storage live in internal/connection.
package ui

import (
	"errors"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/ble"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/operaodev/gopad/internal/connection"
	"github.com/operaodev/gopad/locales"
	"strings"
	"time"
)

// Device and protocol types live in internal/connection; keep UI aliases for
// screens and the injectable test connector.
type Device = connection.Device
type Protocol = connection.Protocol

const ProtocolKeyLinker = connection.ProtocolKeyLinker

var (
	ErrBluetoothDisabled   = connection.ErrBluetoothDisabled
	ErrNoAdapter           = connection.ErrNoAdapter
	ErrDeviceNotFound      = connection.ErrDeviceNotFound
	ErrUnsupportedProtocol = connection.ErrUnsupportedProtocol
	ErrConnectCanceled     = connection.ErrConnectCanceled
	ErrNotConnected        = connection.ErrNotConnected
)

// connectionScan owns the active NSGo BLE scan.
type connectionScan struct {
	active     *ble.Scan
	conn       *ble.Connection
	connDevice Device
	transport  *connection.Transport
}

// pendingBLEConnect is a connection to start as soon as the target appears in a
// scan. Scanning first avoids asking BlueZ to connect to a controller that is
// off or out of range.
type pendingBLEConnect struct {
	device Device
	quiet  bool
}

const (
	bleBusyRetryLimit             = 4
	bleAlreadyConnectedRetryLimit = 10
	bleBusyRetryDelay             = 300 * time.Millisecond
	bleAlreadyConnectedRetryDelay = 500 * time.Millisecond
)

// startScanning starts an NSGo BLE scan filtered to KeyLinker devices, or
// delegates to an injected connector in tests.
func (m *appModel) startScanning() {
	if m.connector != nil {
		m.startConnectorScanning()
		return
	}
	if m.scan == nil {
		m.scan = &connectionScan{}
	}
	if m.scan.active != nil {
		m.scan.active.Stop()
		m.scan.active = nil
	}
	m.scanning.Set(true)

	var scan *ble.Scan
	var err error
	m.cx.Run(func() {
		scan, err = ble.ReplaceScan(m.cx, connection.ScanOptions(),
			func(result ble.ScanResult) {
				device := connection.DeviceFromScanResult(result)
				m.bluetooth.Set(bluetoothOn)
				m.devices.Set(device)
				m.resumePendingBLEConnect(device)
			},
			func(err error) {
				if m.scan != nil && m.scan.active == scan {
					m.scan.active = nil
				}
				m.scanning.Set(false)
				if err == nil || errors.Is(err, ble.ErrClosed) {
					return
				}
				if errors.Is(err, ble.ErrPoweredOff) {
					m.bluetooth.Set(bluetoothOff)
					m.devices.Replace(nil)
				}
				m.notice.Set(notice{
					Title:  locales.ScanFailedTitle(m.cx),
					Detail: bleScanErrorDetail(m.cx, err),
				})
			},
		)
	})
	if err != nil {
		m.scanning.Set(false)
		if errors.Is(err, ble.ErrPoweredOff) {
			m.bluetooth.Set(bluetoothOff)
			m.devices.Replace(nil)
		}
		m.notice.Set(notice{
			Title:  locales.ScanFailedTitle(m.cx),
			Detail: bleScanErrorDetail(m.cx, err),
		})
		return
	}
	m.scan.active = scan
}

func bleScanErrorDetail(cx *core.Scope, err error) string {
	if errors.Is(err, ble.ErrPoweredOff) {
		return locales.BluetoothOffDetail(cx)
	}
	return err.Error()
}

// stopScanning stops the active NSGo BLE scan.
func (m *appModel) stopScanning() {
	if m.connector != nil {
		if !m.scanning.Get() {
			return
		}
		m.scanning.Set(false)
		go func() { _ = m.connector.StopScan() }()
		return
	}
	if m.scan != nil && m.scan.active != nil {
		scan := m.scan.active
		m.scan.active = nil
		scan.Stop()
	}
	m.scanning.Set(false)
}

func (m *appModel) startConnectorScanning() {
	m.scanning.Set(true)
	go func() {
		_ = m.connector.StopScan()
		err := m.connector.StartScan()
		if err != nil {
			m.cx.Post(func() {
				m.scanning.Set(false)
				if errors.Is(err, ErrBluetoothDisabled) || errors.Is(err, ErrNoAdapter) {
					m.bluetooth.Set(bluetoothOff)
					m.devices.Replace(nil)
				}
				m.notice.Set(scanFailure(m.cx, err))
			})
			return
		}
		snapshot := append([]Device(nil), m.connector.Devices()...)
		m.cx.Post(func() {
			m.bluetooth.Set(bluetoothOn)
			m.devices.Replace(snapshot)
		})
	}()
}

// rescan clears an old message and starts discovery again.
func (m *appModel) rescan() {
	m.notice.Set(notice{})
	m.stopScanning()
	m.startScanning()
}

// connectionScreen shows the connected controller and the nearby devices.
func (m *appModel) connectionScreen() core.Node {
	const (
		pageClass    = "mx-auto flex w-full max-w-3xl flex-col gap-5 px-4 py-5 md:px-8 md:py-7"
		pageSubtitle = "text-sm text-text-muted"
		pageHint     = "max-w-xl text-xs leading-relaxed text-text-muted"
		rowClass     = "flex min-h-16 items-center gap-3 px-4 py-3"
		statusStrip  = "flex min-h-16 items-center gap-3 rounded-xl border border-line bg-surface px-4 py-3"
		titleClass   = "truncate text-sm font-semibold text-text"
		detailClass  = "truncate text-xs text-text-muted"
		actionClass  = "inline-flex min-h-9 shrink-0 items-center rounded-lg border border-border px-3 py-1.5 text-xs font-medium text-text transition-colors hover:bg-surface-hover disabled:opacity-50"
		dangerClass  = "inline-flex min-h-9 shrink-0 items-center rounded-lg border border-danger-border px-3 py-1.5 text-xs font-medium text-danger-text transition-colors hover:bg-danger-hover"
		noticeClass  = "flex items-start gap-2.5 rounded-xl border border-danger-notice-border bg-danger-surface px-4 py-3"
		sectionClass = "flex items-center justify-between gap-3 px-1"
		listClass    = "overflow-hidden rounded-xl border border-line bg-surface"
		linkClass    = "flex min-h-9 items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-medium transition-colors"
	)
	icon := lucide.Bluetooth()
	connectionHint := core.View{
		TestID: "connection-hint",
		Class:  pageHint,
		Children: []core.Node{core.Text{
			TestID:      "connection-hint-body",
			Class:       "text-xs leading-relaxed text-text-muted",
			ContentFunc: func() string { return locales.ConnectionHintBody(m.cx) },
		}},
	}
	notice := core.Show{
		When: func() bool { return m.notice.Get().Title != "" },
		Then: func(*core.Scope) core.Node {
			return core.View{
				TestID:     "connect-notice",
				Class:      noticeClass,
				Role:       core.RoleStatus,
				LiveRegion: core.LiveRegionAssertive,
				Children: []core.Node{
					core.Icon{Class: "mt-0.5 size-4 shrink-0 text-danger-text", SVG: lucide.CircleAlert()},
					core.View{Class: "flex min-w-0 flex-1 flex-col gap-0.5", Children: []core.Node{
						core.Text{TestID: "connect-notice-title", Class: "break-words text-sm font-semibold text-danger-text", ContentFunc: func() string {
							return m.notice.Get().Title
						}},
						core.Text{TestID: "connect-notice-detail", Class: "break-words text-xs text-text", ContentFunc: func() string {
							return m.notice.Get().Detail
						}},
					}},
				},
			}
		},
	}
	connected := core.Show{
		When: func() bool { return hasDevice(m.connected.Get()) },
		Then: func(*core.Scope) core.Node {
			return core.View{TestID: "connected", Class: statusStrip, Children: []core.Node{
				core.Icon{TestID: "connected-gamepad", Class: "size-5 shrink-0 text-text-muted", SVG: icon},
				core.View{Class: "flex min-w-0 flex-1 flex-col gap-0.5", Children: []core.Node{
					core.Text{Class: titleClass, ContentFunc: func() string { return deviceName(m.connected.Get()) }},
					core.Text{TestID: "connected-detail", Class: detailClass, ContentFunc: func() string {
						return locales.ConnectedDetail(m.cx, deviceName(m.connected.Get()))
					}},
				}},
				core.Icon{
					Class: "size-4 shrink-0 text-text-muted",
					SVGFunc: func() *core.SVG {
						return signalIcon(m.connected.Get().RSSI)
					},
				},
				base.Button{
					TestID:    "disconnect",
					Class:     dangerClass,
					LabelFunc: func() string { return locales.Disconnect(m.cx) },
					OnPress:   func(core.PressEvent) { m.disconnectDevice() },
					Children: []core.Node{core.Text{ContentFunc: func() string {
						return locales.Disconnect(m.cx)
					}}},
				},
			}}
		},
	}
	connecting := core.Show{
		When: func() bool { return hasDevice(m.connecting.Get()) },
		Then: func(*core.Scope) core.Node {
			return core.View{TestID: "connecting", Class: statusStrip, Children: []core.Node{
				core.View{Class: "size-2 shrink-0 rounded-full bg-[#e7a84e]"},
				core.Icon{Class: "size-5 shrink-0 text-text-muted", SVG: icon},
				core.View{Class: "flex min-w-0 flex-1 flex-col gap-0.5", Children: []core.Node{
					core.Text{Class: titleClass, ContentFunc: func() string {
						return locales.ConnectingTo(m.cx, deviceName(m.connecting.Get()))
					}},
					core.Text{Class: detailClass, ContentFunc: func() string { return locales.ConnectingBody(m.cx) }},
				}},
				base.Button{
					TestID: "cancel-connect",
					Class:  actionClass,
					LabelFunc: func() string {
						if m.canceling.Get() {
							return locales.Canceling(m.cx)
						}
						return locales.CancelConnect(m.cx)
					},
					Disabled: func() bool { return m.canceling.Get() },
					OnPress:  func(core.PressEvent) { m.cancelConnect() },
					Children: []core.Node{core.Text{ContentFunc: func() string {
						if m.canceling.Get() {
							return locales.Canceling(m.cx)
						}
						return locales.CancelConnect(m.cx)
					}}},
				},
			}}
		},
	}
	devices := core.View{TestID: "devices-panel", Class: "flex flex-col gap-2", Children: []core.Node{
		core.View{Class: sectionClass, Children: []core.Node{
			core.Text{Class: sectionLabelClass, ContentFunc: func() string { return locales.NearbyDevices(m.cx) }},
			core.View{Class: "flex items-center gap-1", Children: []core.Node{
				core.Show{
					When: m.scanning.Get,
					Then: func(*core.Scope) core.Node {
						return base.Button{
							TestID:    "stop-scan",
							Class:     linkClass + " text-danger-text hover:bg-danger-hover",
							LabelFunc: func() string { return locales.StopScan(m.cx) },
							OnPress:   func(core.PressEvent) { m.stopScanning() },
							Children: []core.Node{
								core.Icon{Class: "size-3.5", SVG: lucide.Square()},
								core.Text{ContentFunc: func() string { return locales.StopScan(m.cx) }},
							},
						}
					},
				},
				base.Button{
					TestID: "scan-again",
					Class:  linkClass + " text-text-muted hover:bg-surface-hover hover:text-text disabled:opacity-40",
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
		}},
		core.View{Class: listClass, Children: []core.Node{m.deviceList()}},
	}}
	return core.Scroll{TestID: "connection-screen", Class: "min-h-0 flex-1", Children: []core.Node{
		core.View{Class: pageClass, Children: []core.Node{
			core.View{Class: "flex flex-col gap-1.5", Children: []core.Node{
				core.Text{Class: pageSubtitle, ContentFunc: func() string { return locales.DevicesPanelSubtitle(m.cx) }},
				connectionHint,
			}},
			notice,
			connected,
			connecting,
			devices,
		}},
	}}
}

// signalIcon maps a device's RSSI to a signal strength icon.
func signalIcon(rssi int16) *core.SVG {
	switch {
	case rssi >= -55:
		return lucide.SignalHigh()
	case rssi >= -70:
		return lucide.SignalMedium()
	case rssi >= -85:
		return lucide.SignalLow()
	default:
		return lucide.SignalZero()
	}
}

func (m *appModel) deviceList() core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		count := m.devices.Len()
		rows := make([]core.Node, 0, count)
		for index := 0; index < count; index++ {
			device, _ := m.devices.At(index)
			if m.deviceHiddenFromList(device) {
				continue
			}
			rows = append(rows, m.deviceRow(index))
		}
		if len(rows) == 0 {
			return core.View{
				TestID:   "devices",
				Class:    "flex min-h-56 items-center justify-center",
				Children: []core.Node{m.emptyState()},
			}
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
		Class: "flex flex-col items-center justify-center gap-2 px-4 py-12 text-center",
		Children: []core.Node{
			core.Icon{Class: "size-8 text-text-muted", SVG: lucide.Bluetooth()},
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
	current := func() Device {
		device, _ := m.devices.At(index)
		return device
	}
	compatible := func() bool {
		_, ok := current().GetProtocol()
		return ok
	}
	busy := func() bool {
		return hasDevice(m.connecting.Get()) && deviceKey(m.connecting.Get()) == deviceKey(current())
	}
	return base.Button{
		Class: "flex min-h-14 w-full items-center gap-3 border-b border-line px-4 py-3 text-left transition-colors last:border-b-0 hover:bg-surface-hover disabled:opacity-50",
		LabelFunc: func() string {
			if busy() {
				return locales.ConnectingTo(m.cx, deviceName(current()))
			}
			return locales.ConnectTo(m.cx, deviceName(current()))
		},
		Disabled: func() bool {
			return hasDevice(m.connecting.Get()) || hasDevice(m.connected.Get())
		},
		OnPress: func(core.PressEvent) { m.connectDevice(current()) },
		Children: []core.Node{
			core.Icon{
				Class: "size-4 shrink-0",
				SVGFunc: func() *core.SVG {
					return signalIcon(current().RSSI)
				},
				StyleFunc: func() core.Style {
					if compatible() {
						return core.Style{Color: m.cx.Palette().Accent}
					}
					return core.Style{Color: m.cx.Palette().TextMuted}
				},
			},
			core.Text{
				ClassFunc: func() string {
					if compatible() {
						return "min-w-0 flex-1 truncate text-sm font-medium text-text"
					}
					return "min-w-0 flex-1 truncate text-sm font-medium text-text-muted"
				},
				ContentFunc: func() string { return deviceName(current()) },
				MaxLines:    1,
			},
			core.Text{
				TestID: "device-status-" + deviceKey(current()),
				Class:  "shrink-0 text-xs text-text-muted",
				ContentFunc: func() string {
					if compatible() {
						return locales.Compatible(m.cx)
					}
					return locales.NotCompatible(m.cx)
				},
			},
			core.Show{
				When: func() bool { return compatible() || busy() },
				Then: func(*core.Scope) core.Node {
					return core.Text{
						Class: "shrink-0 text-xs font-semibold text-accent",
						ContentFunc: func() string {
							if busy() {
								if m.canceling.Get() {
									return locales.Canceling(m.cx)
								}
								return locales.Connecting(m.cx)
							}
							return locales.Connect(m.cx)
						},
					}
				},
			},
		},
	}
}

const (
	lastBLEDeviceAddressKey = "bleLastDeviceAddress"
	lastBLEDeviceNameKey    = "bleLastDeviceName"
)

func rememberBLEDevice(cx *core.Scope, device Device) { connection.RememberDevice(cx, device) }

func forgetBLEDevice(cx *core.Scope) { connection.ForgetDevice(cx) }

func lastBLEDevice(cx *core.Scope) (Device, bool) { return connection.LastDevice(cx) }

// activeBLEConnection returns the connected NSGo BLE handle to reuse as a
// transport instead of creating a second connection.
func (m *appModel) activeBLEConnection() *ble.Connection {
	if m.scan == nil || m.scan.conn == nil {
		return nil
	}
	if m.scan.conn.State() != ble.ConnectionConnected {
		return nil
	}
	return m.scan.conn
}

// bleTransport returns the KeyLinker transport for the active connection.
func (m *appModel) bleTransport() *connection.Transport {
	if m.scan == nil {
		return nil
	}
	return m.scan.transport
}

func (m *appModel) setupKeyLinkerTransport(conn *ble.Connection) {
	if m.scan == nil {
		return
	}
	if old := m.scan.transport; old != nil {
		_ = old.Close()
		m.scan.transport = nil
	}
	connection.NewTransport(m.cx, conn, func(transport *connection.Transport, err error) {
		if m.scan == nil || m.scan.conn != conn {
			if transport != nil {
				_ = transport.Close()
			}
			return
		}
		if err != nil {
			m.failCapabilities(err)
			return
		}
		m.scan.transport = transport
		m.loadCapabilities()
	})
}

// queueLastBLEDeviceRestore waits for the remembered controller to appear in
// a scan before connecting. Connecting blindly while the controller is off
// makes BlueZ 5.88 leave its Bearer.Connect request stuck in progress.
func (m *appModel) queueLastBLEDeviceRestore() {
	if device, ok := lastBLEDevice(m.cx); ok &&
		!hasDevice(m.connected.Get()) && !hasDevice(m.connecting.Get()) {
		m.pendingReconnect = pendingBLEConnect{
			device: device,
			quiet:  true,
		}
	}
	m.startScanning()
}

// resumePendingBLEConnect starts a queued connection once its device is
// visible to the scan.
func (m *appModel) resumePendingBLEConnect(device Device) {
	pending := m.pendingReconnect
	if !hasDevice(pending.device) || !hasDevice(device) ||
		deviceKey(pending.device) != deviceKey(device) ||
		hasDevice(m.connected.Get()) {
		return
	}
	m.pendingReconnect = pendingBLEConnect{}
	m.connectBLEDeviceAttempt(device, pending.quiet, 0)
}

func (m *appModel) deviceHiddenFromList(device Device) bool {
	if connected := m.connected.Get(); hasDevice(connected) {
		return deviceKey(connected) == deviceKey(device) ||
			strings.EqualFold(deviceName(connected), deviceName(device))
	}
	return false
}

func bleAlreadyConnected(err error) bool { return connection.BLEAlreadyConnected(err) }

func bleBusy(err error) bool { return connection.BLEBusy(err) }

func (m *appModel) connectBLEDevice(device Device, quiet bool) {
	m.connectBLEDeviceAttempt(device, quiet, 0)
}

func (m *appModel) connectBLEDeviceAttempt(device Device, quiet bool, attempt int) {
	if m.scan == nil {
		m.scan = &connectionScan{}
	}
	if m.scan.conn != nil && m.scan.conn.State() == ble.ConnectionConnected &&
		deviceKey(m.scan.connDevice) == deviceKey(device) {
		m.connected.Set(device)
		m.connecting.Set(Device{})
		return
	}
	m.stopScanning()
	m.notice.Set(notice{})
	m.connecting.Set(device)
	m.canceling.Set(false)
	m.scanning.Set(false)

	m.cx.Run(func() {
		m.cx.AfterFunc(200*time.Millisecond, func() {
			if !hasDevice(m.connecting.Get()) ||
				deviceKey(m.connecting.Get()) != deviceKey(device) {
				return
			}
			m.performBLEConnect(device, quiet, attempt)
		})
	})
}

func (m *appModel) performBLEConnect(device Device, quiet bool, attempt int) {
	timeout := 20 * time.Second
	if quiet {
		timeout = 5 * time.Second
	}
	var conn *ble.Connection
	var err error
	m.cx.Run(func() {
		conn, err = ble.Connect(m.cx, ble.DeviceID(device.Address), ble.ConnectionOptions{
			Transport: ble.TransportLE,
			Timeout:   timeout,
			OnState: func(state ble.ConnectionState, stateErr error) {
				if m.scan == nil || (m.scan.conn != nil && m.scan.conn != conn) {
					return
				}
				switch state {
				case ble.ConnectionConnected:
					if m.canceling.Get() {
						conn.Close()
						return
					}
					if m.scan.conn == nil {
						m.scan.conn = conn
					}
					if m.scan.conn != conn {
						conn.Close()
						return
					}
					m.scan.connDevice = device
					m.pendingReconnect = pendingBLEConnect{}
					rememberBLEDevice(m.cx, device)
					m.connected.Set(device)
					m.connecting.Set(Device{})
					m.canceling.Set(false)
					m.scanning.Set(false)
					m.notice.Set(notice{})
					m.setupKeyLinkerTransport(conn)
				case ble.ConnectionDisconnected:
					if m.scan.conn == conn {
						m.scan.conn = nil
						m.scan.connDevice = Device{}
					}
					if m.scan.transport != nil {
						_ = m.scan.transport.Close()
						m.scan.transport = nil
					}
					canceled := m.canceling.Get()
					wasConnected := hasDevice(m.connected.Get())
					retry := func(delay time.Duration, nextAttempt int) {
						m.cx.Run(func() {
							m.cx.AfterFunc(delay, func() {
								if hasDevice(m.connecting.Get()) &&
									deviceKey(m.connecting.Get()) == deviceKey(device) {
									m.performBLEConnect(device, quiet, nextAttempt)
								}
							})
						})
					}
					if !wasConnected && !canceled && bleAlreadyConnected(stateErr) &&
						attempt < bleAlreadyConnectedRetryLimit {
						// The previous link may still be finishing its disconnect
						// (for example after an app reload). Retry until it clears.
						retry(bleAlreadyConnectedRetryDelay, attempt+1)
						return
					}
					if !wasConnected && !canceled && bleBusy(stateErr) && attempt < bleBusyRetryLimit {
						// BlueZ may still be stopping discovery; retry briefly.
						retry(bleBusyRetryDelay, attempt+1)
						return
					}
					m.pendingReconnect = pendingBLEConnect{}
					m.connecting.Set(Device{})
					m.canceling.Set(false)
					if canceled || errors.Is(stateErr, ble.ErrClosed) {
						m.notice.Set(notice{})
					}
					if wasConnected && m.scan.conn == nil && !m.manualDisconnect {
						m.connected.Set(Device{})
						m.resetCapabilities()
						if m.configuringController() {
							m.resetToGamepadRoute()
						}
					}
					actionable := bleAlreadyConnected(stateErr) || bleBusy(stateErr)
					if !canceled && !wasConnected && stateErr != nil &&
						!errors.Is(stateErr, ble.ErrClosed) && (!quiet || actionable) {
						m.notice.Set(notice{
							Title:  locales.ConnectFailedTitle(m.cx),
							Detail: bleConnectErrorDetail(m.cx, stateErr),
						})
					}
					m.manualDisconnect = false
					m.resumeScanning()
				}
			},
		})
	})
	if err != nil {
		m.connecting.Set(Device{})
		m.canceling.Set(false)
		if !quiet {
			m.notice.Set(notice{
				Title:  locales.ConnectFailedTitle(m.cx),
				Detail: bleConnectErrorDetail(m.cx, err),
			})
		}
		m.resumeScanning()
		return
	}
	m.scan.conn = conn
}

func bleConnectErrorDetail(cx *core.Scope, err error) string {
	switch {
	case bleAlreadyConnected(err):
		return locales.BluetoothAlreadyConnectedDetail(cx)
	case bleBusy(err):
		return locales.BluetoothBusyDetail(cx)
	default:
		return locales.ConnectFailedDetail(cx)
	}
}

func (m *appModel) cancelBLEConnect() {
	m.canceling.Set(true)
	m.pendingReconnect = pendingBLEConnect{}
	if m.scan != nil && m.scan.conn != nil {
		conn := m.scan.conn
		m.scan.conn = nil
		m.scan.connDevice = Device{}
		conn.Close()
	}
	m.connecting.Set(Device{})
	m.canceling.Set(false)
	m.notice.Set(notice{})
	m.resumeScanning()
}

func (m *appModel) disconnectBLE() {
	m.manualDisconnect = true
	m.pendingReconnect = pendingBLEConnect{}
	forgetBLEDevice(m.cx)
	m.closeBLEConnection(false)
	m.manualDisconnect = false
	m.connected.Set(Device{})
	m.connecting.Set(Device{})
	m.canceling.Set(false)
	m.resetCapabilities()
	if m.configuringController() {
		m.resetToGamepadRoute()
	}
	m.resumeScanning()
}

// closeBLEConnection releases the active BLE link without touching UI state or
// the remembered device. It also runs during app cleanup so the controller is
// disconnected from BlueZ before the process exits.
func (m *appModel) closeBLEConnection(waitForDisconnect bool) {
	if m.scan == nil {
		return
	}
	hadConnection := m.scan.conn != nil || m.scan.transport != nil
	if m.scan.transport != nil {
		_ = m.scan.transport.Close()
		m.scan.transport = nil
	}
	if m.scan.conn != nil {
		conn := m.scan.conn
		m.scan.conn = nil
		m.scan.connDevice = Device{}
		conn.Close()
	}
	if waitForDisconnect && hadConnection {
		// NSGo sends BlueZ's Disconnect from a goroutine; give it a moment to
		// issue the request before the application process exits.
		time.Sleep(300 * time.Millisecond)
	}
}
