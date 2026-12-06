package main

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/services"
)

// deviceConnector is the part of services.DeviceService the app uses, so
// tests can supply a fake without Bluetooth.
type deviceConnector interface {
	SetOnDevicesChanged(func([]services.Device))
	SetOnConnected(func(services.Device))
	SetOnDisconnected(func(services.Device))
	SetOnBluetoothChanged(func(bool))
	StartScan() error
	StopScan() error
	Devices() []services.Device
	Connect(string) error
	CancelConnect()
	Disconnect() error
	OpenProtocol(context.Context) (services.ProtocolSession, error)
	Close() error
}

var _ deviceConnector = (*services.DeviceService)(nil)

// notice is a message shown in the devices panel. Its zero value hides it.
type notice struct {
	Title  string
	Detail string
}

// bluetoothState is what the app knows about the adapter's power state.
type bluetoothState uint8

const (
	bluetoothUnknown bluetoothState = iota
	bluetoothOn
	bluetoothOff
)

// appScreen is the page shown beside the sidebar.
type appScreen uint8

const (
	screenDashboard appScreen = iota
	screenGamepad
	screenConnection
	screenSettings
	screenLanguage
	screenTheme
	screenConfigureJoysticks
	screenConfigureTriggers
	screenConfigureButtons
	screenConfigureVibration
	screenConfigureTurbo
	screenConfigureLights
	screenConfigureMacros
)

// appModel owns the Bluetooth service and the state shared by the dashboard
// and the devices panel.
type appModel struct {
	cx        *core.Scope
	service   deviceConnector
	devices   *core.Collection[string, services.Device]
	scanning  *core.Signal[bool]
	bluetooth *core.Signal[bluetoothState]
	// connecting is the device whose connection is in progress.
	connecting *core.Signal[services.Device]
	// canceling says an in-flight connection was asked to stop.
	canceling   *core.Signal[bool]
	connected   *core.Signal[services.Device]
	notice      *core.Signal[notice]
	accountOpen *core.Signal[bool]
	screen      *core.Signal[appScreen]
	language    *core.Signal[string]
	themeMode   *core.Signal[string]
	sidebarOpen *core.Signal[bool]

	protocol            services.ProtocolSession
	capabilities        *core.Signal[*services.ControllerCapabilities]
	capabilitiesLoading *core.Signal[bool]
	capabilitiesError   *core.Signal[string]
	firmware            *core.Signal[*services.FirmwareStatus]
	firmwareLoading     *core.Signal[bool]
	firmwareError       *core.Signal[string]
	capabilitiesToken   uint64

	// manualDisconnect suppresses the service's disconnected callback while
	// an explicit Disconnect is handled by the button that asked for it.
	manualDisconnect bool
}

// newAppModel creates the app state and starts discovery.
func newAppModel(cx *core.Scope, service deviceConnector) *appModel {
	savedLanguage, _ := cx.Storage().GetItem("locale")
	if savedLanguage != "" {
		cx.SetLocale(savedLanguage)
	}
	savedTheme, _ := cx.Storage().GetItem("theme")
	if savedTheme != "light" && savedTheme != "dark" {
		savedTheme = "dark"
	}
	cx.SetAppearance(appearanceFor(savedTheme))

	m := &appModel{
		cx:          cx,
		service:     service,
		devices:     core.NewCollection(cx, deviceKey, []services.Device(nil)),
		scanning:    core.NewSignal(cx, false),
		bluetooth:   core.NewSignal(cx, bluetoothUnknown),
		connecting:  core.NewSignal(cx, services.Device{}),
		canceling:   core.NewSignal(cx, false),
		connected:   core.NewSignal(cx, services.Device{}),
		notice:      core.NewSignal(cx, notice{}),
		accountOpen: core.NewSignal(cx, false),
		screen:      core.NewSignal(cx, screenConnection),
		language:    core.NewSignal(cx, savedLanguage),
		themeMode:   core.NewSignal(cx, savedTheme),
		sidebarOpen: core.NewSignal(cx, true),

		capabilities:        core.NewSignal(cx, &services.ControllerCapabilities{}),
		capabilitiesLoading: core.NewSignal(cx, false),
		capabilitiesError:   core.NewSignal(cx, ""),
		firmware:            core.NewSignal[*services.FirmwareStatus](cx, nil),
		firmwareLoading:     core.NewSignal(cx, false),
		firmwareError:       core.NewSignal(cx, ""),
	}

	service.SetOnDevicesChanged(func(list []services.Device) {
		snapshot := append([]services.Device(nil), list...)
		cx.Post(func() { m.devices.Replace(snapshot) })
	})
	service.SetOnConnected(func(device services.Device) {
		cx.Post(func() {
			if m.canceling.Get() {
				return
			}
			m.connected.Set(device)
			m.connecting.Set(services.Device{})
			m.canceling.Set(false)
			m.scanning.Set(false)
			m.notice.Set(notice{})
			m.loadCapabilities()
		})
	})
	service.SetOnDisconnected(func(device services.Device) {
		cx.Post(func() {
			if m.manualDisconnect || !hasDevice(m.connected.Get()) {
				return
			}
			if deviceKey(device) != deviceKey(m.connected.Get()) {
				return
			}
			m.connected.Set(services.Device{})
			m.connecting.Set(services.Device{})
			m.canceling.Set(false)
			m.resetCapabilities()
			if m.configuringController() {
				m.screen.Set(screenGamepad)
			}
			m.resumeScanning()
		})
	})
	service.SetOnBluetoothChanged(func(enabled bool) {
		cx.Post(func() {
			if enabled {
				m.bluetooth.Set(bluetoothOn)
				m.resumeScanning()
				return
			}
			m.bluetooth.Set(bluetoothOff)
			m.scanning.Set(false)
			m.devices.Replace(nil)
			if !hasDevice(m.connected.Get()) && !hasDevice(m.connecting.Get()) {
				m.notice.Set(notice{
					Title:  locales.ScanFailedTitle(m.cx),
					Detail: locales.BluetoothOffDetail(m.cx),
				})
			}
		})
	})
	cx.Cleanup(func() {
		m.resetCapabilities()
		_ = service.Close()
	})

	m.startScanning()
	return m
}

// view returns the app's root view.
func (m *appModel) view() core.Node { return m.home() }

// startScanning restarts discovery without blocking the engine.
func (m *appModel) startScanning() {
	m.scanning.Set(true)
	go func() {
		_ = m.service.StopScan()
		err := m.service.StartScan()
		if err != nil {
			m.cx.Post(func() {
				m.scanning.Set(false)
				if errors.Is(err, services.ErrBluetoothDisabled) || errors.Is(err, services.ErrNoAdapter) {
					m.bluetooth.Set(bluetoothOff)
					m.devices.Replace(nil)
				}
				m.notice.Set(scanFailure(m.cx, err))
			})
			return
		}
		snapshot := append([]services.Device(nil), m.service.Devices()...)
		m.cx.Post(func() {
			m.bluetooth.Set(bluetoothOn)
			m.devices.Replace(snapshot)
		})
	}()
}

// stopScanning stops discovery without blocking the engine.
func (m *appModel) stopScanning() {
	if !m.scanning.Get() {
		return
	}
	m.scanning.Set(false)
	go func() { _ = m.service.StopScan() }()
}

// loadCapabilities opens the protocol session for the connected controller and
// reads what it supports without blocking the UI.
func (m *appModel) loadCapabilities() {
	m.closeProtocol()
	m.capabilitiesToken++
	token := m.capabilitiesToken
	m.capabilities.Set(&services.ControllerCapabilities{})
	m.capabilitiesError.Set("")
	m.capabilitiesLoading.Set(true)
	m.firmware.Set(nil)
	m.firmwareError.Set("")
	m.firmwareLoading.Set(true)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		session, err := m.service.OpenProtocol(ctx)
		if err != nil {
			m.cx.Post(func() {
				if token != m.capabilitiesToken {
					return
				}
				m.capabilitiesLoading.Set(false)
				m.capabilitiesError.Set(err.Error())
				m.firmwareLoading.Set(false)
			})
			return
		}

		caps, err := session.Capabilities(ctx)
		m.cx.Post(func() {
			if token != m.capabilitiesToken || !hasDevice(m.connected.Get()) {
				_ = session.Close()
				return
			}
			m.capabilitiesLoading.Set(false)
			if err != nil {
				m.capabilitiesError.Set(err.Error())
				m.firmwareLoading.Set(false)
				_ = session.Close()
				return
			}
			m.protocol = session
			m.capabilities.Set(caps)
			m.loadFirmware(session, token)
		})
	}()
}

// loadFirmware checks the vendor service separately so capabilities and the
// rest of the grid render before the network request finishes.
func (m *appModel) loadFirmware(session services.ProtocolSession, token uint64) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		status, err := session.FirmwareStatus(ctx)
		m.cx.Post(func() {
			if token != m.capabilitiesToken {
				return
			}
			m.firmwareLoading.Set(false)
			if err != nil {
				m.firmwareError.Set(err.Error())
				return
			}
			m.firmware.Set(status)
		})
	}()
}

// resetCapabilities closes the protocol session and clears the controller
// feature state.
func (m *appModel) resetCapabilities() {
	m.capabilitiesToken++
	m.closeProtocol()
	m.capabilities.Set(&services.ControllerCapabilities{})
	m.capabilitiesLoading.Set(false)
	m.capabilitiesError.Set("")
	m.firmware.Set(nil)
	m.firmwareLoading.Set(false)
	m.firmwareError.Set("")
}

// closeProtocol closes the active configuration session, if any.
func (m *appModel) closeProtocol() {
	if m.protocol == nil {
		return
	}
	_ = m.protocol.Close()
	m.protocol = nil
}

// resumeScanning scans only while the connection screen is visible, Bluetooth
// is on, and no connection is active or in progress.
func (m *appModel) resumeScanning() {
	if m.screen.Get() != screenConnection || m.bluetooth.Get() == bluetoothOff ||
		hasDevice(m.connected.Get()) || hasDevice(m.connecting.Get()) {
		m.stopScanning()
		return
	}
	if !m.scanning.Get() {
		m.startScanning()
	}
}

// openGamepad shows the gamepad status screen.
func (m *appModel) openGamepad() {
	m.stopScanning()
	m.closeAccount()
	m.screen.Set(screenGamepad)
}

// openConnection shows the connection screen and tries discovery when there is
// no connection. It retries even if Bluetooth was last seen off, since the user
// may have enabled it outside the app.
func (m *appModel) openConnection() {
	m.accountOpen.Set(false)
	m.screen.Set(screenConnection)
	canScan := !hasDevice(m.connected.Get()) && !hasDevice(m.connecting.Get())
	if canScan && !m.scanning.Get() {
		m.startScanning()
	}
}

// openSettings closes the account panel and shows app settings.
func (m *appModel) openSettings() {
	m.stopScanning()
	m.closeAccount()
	m.screen.Set(screenSettings)
}

// showDashboard returns to the controller dashboard.
func (m *appModel) showDashboard() {
	m.stopScanning()
	m.screen.Set(screenDashboard)
}

// openLanguageSettings shows the language options.
func (m *appModel) openLanguageSettings() {
	m.screen.Set(screenLanguage)
}

// openThemeSettings shows the theme options.
func (m *appModel) openThemeSettings() {
	m.screen.Set(screenTheme)
}

// showSettings returns to the settings list.
func (m *appModel) showSettings() {
	m.screen.Set(screenSettings)
}

// openAccount shows the account panel.
func (m *appModel) openAccount() {
	m.accountOpen.Set(true)
}

// closeAccount hides the account panel.
func (m *appModel) closeAccount() {
	m.accountOpen.Set(false)
}

// toggleSidebar expands or collapses the navigation rail.
func (m *appModel) toggleSidebar() {
	m.sidebarOpen.Set(!m.sidebarOpen.Get())
}

// sidebarBreakpoint is the window width below which the sidebar collapses.
const sidebarBreakpoint = core.Points(640)

// sidebarNarrow reports whether the window is too narrow for the full sidebar.
func (m *appModel) sidebarNarrow() bool {
	width := m.cx.Env().Window().Width
	return width > 0 && width < sidebarBreakpoint
}

// sidebarExpanded reports whether the sidebar shows icons and labels: the
// user's choice, only while the window is wide enough.
func (m *appModel) sidebarExpanded() bool {
	return m.sidebarOpen.Get() && !m.sidebarNarrow()
}

// setLanguage changes the app language and remembers the choice.
func (m *appModel) setLanguage(locale string) {
	m.language.Set(locale)
	m.cx.SetLocale(locale)
	if locale == "" {
		m.cx.Storage().RemoveItem("locale")
		return
	}
	_ = m.cx.Storage().SetItem("locale", locale)
}

// setTheme changes the app appearance and remembers the choice.
func (m *appModel) setTheme(mode string) {
	if mode != "light" && mode != "dark" {
		mode = "dark"
	}
	m.themeMode.Set(mode)
	m.cx.SetAppearance(appearanceFor(mode))
	_ = m.cx.Storage().SetItem("theme", mode)
}

func appearanceFor(mode string) core.Appearance {
	if mode == "light" {
		return core.AppearanceLight
	}
	return core.AppearanceDark
}

// rescan clears an old message and starts discovery again.
func (m *appModel) rescan() {
	m.notice.Set(notice{})
	m.startScanning()
}

// connectDevice starts a connection and leaves the panel usable. Discovery
// pauses during the attempt and resumes if it fails or is canceled.
func (m *appModel) connectDevice(device services.Device) {
	if hasDevice(m.connected.Get()) || hasDevice(m.connecting.Get()) || m.canceling.Get() {
		return
	}
	m.notice.Set(notice{})
	m.connecting.Set(device)
	m.canceling.Set(false)
	m.scanning.Set(false)

	key := deviceKey(device)
	go func() {
		_ = m.service.StopScan()
		err := m.service.Connect(key)
		m.cx.Post(func() {
			canceled := m.canceling.Get()
			m.connecting.Set(services.Device{})
			m.canceling.Set(false)
			if canceled {
				m.connected.Set(services.Device{})
				if err == nil {
					go func() { _ = m.service.Disconnect() }()
				}
				m.resumeScanning()
				return
			}
			switch {
			case err == nil:
				m.connected.Set(device)
				m.scanning.Set(false)
				m.notice.Set(notice{})
			case errors.Is(err, services.ErrConnectCanceled):
				m.notice.Set(notice{})
				m.resumeScanning()
			case errors.Is(err, services.ErrUnsupportedProtocol):
				m.notice.Set(notice{
					Title:  locales.RejectedTitle(m.cx),
					Detail: locales.RejectedDetail(m.cx, deviceName(device)),
				})
				m.resumeScanning()
			default:
				m.notice.Set(notice{Title: locales.ConnectFailedTitle(m.cx), Detail: err.Error()})
				m.resumeScanning()
			}
		})
	}()
}

// cancelConnect asks the service to abort the in-flight connection.
func (m *appModel) cancelConnect() {
	if !hasDevice(m.connecting.Get()) || m.canceling.Get() {
		return
	}
	m.canceling.Set(true)
	m.service.CancelConnect()
}

// disconnectDevice drops the active connection.
func (m *appModel) disconnectDevice() {
	if !hasDevice(m.connected.Get()) {
		return
	}
	m.manualDisconnect = true
	go func() {
		err := m.service.Disconnect()
		m.cx.Post(func() {
			if err != nil {
				m.manualDisconnect = false
				m.notice.Set(notice{Title: locales.ConnectFailedTitle(m.cx), Detail: err.Error()})
				return
			}
			if !m.manualDisconnect {
				return
			}
			m.manualDisconnect = false
			m.connected.Set(services.Device{})
			m.connecting.Set(services.Device{})
			m.canceling.Set(false)
			m.resetCapabilities()
			if m.configuringController() {
				m.screen.Set(screenGamepad)
			}
			m.resumeScanning()
		})
	}()
}

// scanFailure turns a scan error into the message the panel shows.
func scanFailure(cx *core.Scope, err error) notice {
	if errors.Is(err, services.ErrBluetoothDisabled) || errors.Is(err, services.ErrNoAdapter) {
		return notice{Title: locales.ScanFailedTitle(cx), Detail: locales.BluetoothOffDetail(cx)}
	}
	return notice{Title: locales.ScanFailedTitle(cx), Detail: err.Error()}
}

// deviceKey is the service's key for a device: its address, else its name.
func deviceKey(device services.Device) string {
	if device.Address != "" {
		return device.Address
	}
	return device.Identifier
}

// deviceName is what the app shows for a device.
func deviceName(device services.Device) string {
	if name := strings.TrimSpace(device.Identifier); name != "" {
		return name
	}
	if device.Address != "" {
		return device.Address
	}
	return "?"
}

func hasDevice(device services.Device) bool {
	return device.Address != "" || device.Identifier != ""
}
