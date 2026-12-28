// Shared application model: UI signals, controller session lifecycle,
// capabilities/firmware loading, navigation side effects and preferences.
package ui

import (
	"context"
	"errors"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/operaodev/gopad/internal/controller"
	"github.com/operaodev/gopad/internal/controller/keylinker"
	"github.com/operaodev/gopad/locales"
	"strings"
	"sync/atomic"
	"time"
)

// activeModel lets the process shutdown path close the BLE link before exit
// (for example when nsgo dev restarts the app on a source change).
var activeModel atomic.Pointer[appModel]

// deviceConnector is the part of DeviceService the app uses, so
// tests can supply a fake without Bluetooth.
type deviceConnector interface {
	SetOnDevicesChanged(func([]Device))
	SetOnConnected(func(Device))
	SetOnDisconnected(func(Device))
	SetOnBluetoothChanged(func(bool))
	StartScan() error
	StopScan() error
	Devices() []Device
	Connect(string) error
	CancelConnect()
	Disconnect() error
	OpenSession(context.Context) (controller.Session, error)
	Close() error
}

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

// gamepadInfoStatus is the feedback shown on the controller information
// screen after loading, saving or asking for the manual.
type gamepadInfoStatus uint8

const (
	gamepadInfoNone gamepadInfoStatus = iota
	gamepadInfoMissingFields
	gamepadInfoSaveFailed
	gamepadInfoLoadFailed
)

// appModel owns the Bluetooth service and the state shared by the app's
// sections.
type appModel struct {
	cx            *core.Scope
	connector     deviceConnector
	gamepadManual *core.Persisted[Guide]
	devices       *core.Collection[string, Device]
	scanning      *core.Signal[bool]
	bluetooth     *core.Signal[bluetoothState]
	scan          *connectionScan
	// connecting is the device whose connection is in progress.
	connecting *core.Signal[Device]
	// canceling says an in-flight connection was asked to stop.
	canceling *core.Signal[bool]
	// pendingReconnect waits for a scanned device before connecting.
	pendingReconnect pendingBLEConnect
	// connected is the BLE KeyLinker firmware endpoint, not necessarily the
	// HID device the OS exposes for live input.
	connected     *core.Signal[Device]
	notice        *core.Signal[notice]
	mainTab       *core.Signal[mainTab]
	gamepadNav    *base.Nav[shellRoute]
	connectionNav *base.Nav[shellRoute]
	settingsNav   *base.Nav[shellRoute]
	language      *core.Signal[string]
	themeMode     *core.Signal[string]

	configurationOpen    *core.Signal[bool]
	configurationSection *core.Signal[Section]

	session             controller.Session
	capabilities        *core.Signal[*ControllerCapabilities]
	capabilitiesLoading *core.Signal[bool]
	capabilitiesError   *core.Signal[string]
	firmware            *core.Signal[*FirmwareStatus]
	firmwareLoading     *core.Signal[bool]
	firmwareError       *core.Signal[string]
	capabilitiesToken   uint64

	configuration *Model

	controllerInput  *core.Signal[controllerPreviewState]
	controllerStop   func()
	controllerGameID int
	controllerEpoch  uint64
	gyroOpen         *core.Signal[bool]

	gamepadBrand      *core.Signal[string]
	gamepadModel      *core.Signal[string]
	gamepadInfoStatus *core.Signal[gamepadInfoStatus]
	gamepadEditing    *core.Signal[bool]

	// manualDisconnect suppresses the service's disconnected callback while
	// an explicit Disconnect is handled by the button that asked for it.
	manualDisconnect bool
}

// newAppModel creates the app state and starts discovery. A nil service uses
// NSGo's BLE implementation directly; tests inject a fake deviceConnector.
func newAppModel(cx *core.Scope, connector deviceConnector) *appModel {
	registerFonts(cx)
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
		cx:            cx,
		connector:     connector,
		gamepadManual: newGamepadManual(cx),
		devices:       core.NewCollection(cx, deviceKey, []Device(nil)),
		scanning:      core.NewSignal(cx, false),
		bluetooth:     core.NewSignal(cx, bluetoothUnknown),
		connecting:    core.NewSignal(cx, Device{}),
		canceling:     core.NewSignal(cx, false),
		connected:     core.NewSignal(cx, Device{}),
		notice:        core.NewSignal(cx, notice{}),
		mainTab:       core.NewSignal(cx, tabConnection),
		language:      core.NewSignal(cx, savedLanguage),
		themeMode:     core.NewSignal(cx, savedTheme),

		configurationOpen:    core.NewSignal(cx, false),
		configurationSection: core.NewSignal(cx, SectionSticks),

		capabilities:        core.NewSignal(cx, &ControllerCapabilities{}),
		capabilitiesLoading: core.NewSignal(cx, false),
		capabilitiesError:   core.NewSignal(cx, ""),
		firmware:            core.NewSignal[*FirmwareStatus](cx, nil),
		firmwareLoading:     core.NewSignal(cx, false),
		firmwareError:       core.NewSignal(cx, ""),
		controllerInput:     core.NewSignal(cx, controllerPreviewState{}),
		controllerGameID:    -1,
		gyroOpen:            core.NewSignal(cx, false),
		gamepadBrand:        core.NewSignal(cx, ""),
		gamepadModel:        core.NewSignal(cx, ""),
		gamepadInfoStatus:   core.NewSignal(cx, gamepadInfoNone),
		gamepadEditing:      core.NewSignal(cx, false),
	}
	activeModel.Store(m)
	m.gamepadNav = base.NewNav(cx, routeGamepad)
	m.connectionNav = base.NewNav(cx, routeConnection)
	m.settingsNav = base.NewNav(cx, routeSettings)

	state := core.NewSignal(cx, NewState())
	m.configuration = NewModel(ModelProps{
		CX:           cx,
		State:        state,
		Session:      m.currentSession,
		DeviceName:   func() string { return deviceName(m.connected.Get()) },
		Capabilities: m.controllerCapabilities,
		Layout:       m.displayControllerLayout,
		Section:      m.configurationSectionValue,
	})

	if connector != nil {
		connector.SetOnDevicesChanged(func(list []Device) {
			snapshot := append([]Device(nil), list...)
			cx.Post(func() { m.devices.Replace(snapshot) })
		})
		connector.SetOnConnected(func(device Device) {
			cx.Post(func() {
				if m.canceling.Get() {
					return
				}
				m.connected.Set(device)
				m.connecting.Set(Device{})
				m.canceling.Set(false)
				m.scanning.Set(false)
				m.notice.Set(notice{})
				m.loadCapabilities()
				if m.gamepadRootVisible() {
					m.startControllerPreview()
				}
			})
		})
		connector.SetOnDisconnected(func(device Device) {
			cx.Post(func() {
				if m.manualDisconnect || !hasDevice(m.connected.Get()) {
					return
				}
				if deviceKey(device) != deviceKey(m.connected.Get()) {
					return
				}
				m.connected.Set(Device{})
				m.connecting.Set(Device{})
				m.canceling.Set(false)
				m.resetCapabilities()
				if m.configuringController() {
					m.resetToGamepadRoute()
				}
				m.resumeScanning()
			})
		})
		connector.SetOnBluetoothChanged(func(enabled bool) {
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
	}
	cx.Cleanup(func() {
		activeModel.CompareAndSwap(m, nil)
		m.configuration.StopTracking()
		m.stopControllerPreview()
		m.resetCapabilities()
		m.closeBLEConnection(true)
		if connector != nil {
			_ = connector.Close()
		}
	})

	if connector != nil {
		m.startScanning()
	} else {
		m.queueLastBLEDeviceRestore()
	}
	return m
}

// view returns the app's root view.
func (m *appModel) view() core.Node { return m.appShell() }

// setMainTab switches the main section and reconciles side effects.
func (m *appModel) setMainTab(tab mainTab) {
	old := m.mainTab.Get()
	if old == tab {
		return
	}
	if old == tabGamepad && m.configuringController() {
		m.gamepadNav.PopToRoot()
		m.leaveControllerConfiguration()
	}
	m.stopControllerPreview()
	m.configuration.StopTracking()
	m.mainTab.Set(tab)
	switch tab {
	case tabGamepad:
		m.resumeGamepadRoot()
	case tabConnection:
		m.resumeScanning()
	default:
		m.stopScanning()
	}
}

// resumeGamepadRoot starts the preview and prefetch for the Gamepad page.
func (m *appModel) resumeGamepadRoot() {
	m.cx.Post(func() {
		if m.configuringController() {
			m.cx.Post(m.configuration.StartStickTracking)
			m.prefetchGamepadData()
			return
		}
		m.startControllerPreview()
		m.prefetchGamepadData()
	})
}

// resetToGamepadRoute returns to the Gamepad root when the controller
// disconnects during configuration.
func (m *appModel) resetToGamepadRoute() {
	m.gamepadNav.PopToRoot()
	m.leaveControllerConfiguration()
	m.mainTab.Set(tabGamepad)
	m.stopControllerPreview()
	m.resumeGamepadRoot()
}

func (m *appModel) currentSession() controller.Session { return m.session }

func (m *appModel) failCapabilities(err error) {
	if err == nil {
		return
	}
	m.capabilitiesLoading.Set(false)
	m.capabilitiesError.Set(err.Error())
	m.firmwareLoading.Set(false)
	m.notice.Set(notice{
		Title:  locales.CapabilitiesUnavailable(m.cx),
		Detail: err.Error(),
	})
	m.configuration.Update(func(state *State) {
		state.Loading = false
		state.Error = err.Error()
	})
}

// loadCapabilities opens the KeyLinker session for the connected controller
// and reads what it supports without blocking the UI.
func (m *appModel) loadCapabilities() {
	m.closeSession()
	m.configuration.Reset()
	m.capabilitiesToken++
	token := m.capabilitiesToken
	m.capabilities.Set(&ControllerCapabilities{})
	m.capabilitiesError.Set("")
	m.capabilitiesLoading.Set(true)
	m.firmware.Set(nil)
	m.firmwareError.Set("")
	m.firmwareLoading.Set(true)
	transport := m.bleTransport()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		var (
			session controller.Session
			err     error
		)
		switch {
		case m.connector != nil:
			session, err = m.connector.OpenSession(ctx)
		case transport != nil:
			session, err = keylinker.Open(ctx, transport)
		default:
			err = ErrNotConnected
		}
		if err != nil {
			m.cx.Post(func() {
				if token != m.capabilitiesToken {
					return
				}
				m.failCapabilities(err)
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
				_ = session.Close()
				m.failCapabilities(err)
				return
			}
			m.session = session
			m.capabilities.Set(caps)
			m.loadFirmware(session, token)
			if m.configuringController() || m.inGamepadSection() {
				m.configuration.Ensure()
			}
		})
	}()
}

// loadFirmware checks the vendor service separately so capabilities and the
// rest of the grid render before the network request finishes.
func (m *appModel) loadFirmware(session controller.Session, token uint64) {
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
	m.configuration.StopStickTracking()
	m.stopControllerPreview()
	m.configuration.Reset()
	m.closeSession()
	m.capabilities.Set(&ControllerCapabilities{})
	m.capabilitiesLoading.Set(false)
	m.capabilitiesError.Set("")
	m.firmware.Set(nil)
	m.firmwareLoading.Set(false)
	m.firmwareError.Set("")
}

// closeSession closes the active configuration session, if any.
func (m *appModel) closeSession() {
	if m.session == nil {
		return
	}
	_ = m.session.Close()
	m.session = nil
}

// resumeScanning scans only while the connection screen is visible, Bluetooth
// is on, and no connection is active or in progress. A pending reconnect that
// is waiting for its scanned device is allowed to scan.
func (m *appModel) resumeScanning() {
	waitingForDevice := hasDevice(m.pendingReconnect.device)
	if m.mainTab.Get() != tabConnection || m.bluetooth.Get() == bluetoothOff ||
		hasDevice(m.connected.Get()) ||
		(hasDevice(m.connecting.Get()) && !waitingForDevice) {
		m.stopScanning()
		return
	}
	if !m.scanning.Get() {
		m.startScanning()
	}
}

// openGamepad shows the gamepad status screen.
func (m *appModel) openGamepad() {
	m.setMainTab(tabGamepad)
}

// prefetchGamepadData asks for the controller capabilities and configuration
// as soon as the gamepad section opens, so its subsections do not wait when
// the user enters them.
func (m *appModel) prefetchGamepadData() {
	if !m.inGamepadSection() || !hasDevice(m.connected.Get()) {
		return
	}
	if m.session == nil && !m.capabilitiesLoading.Get() &&
		(m.connector != nil || m.bleTransport() != nil) {
		m.loadCapabilities()
	}
	m.configuration.Ensure()
}

// inGamepadSection reports whether the current main section is Gamepad.
func (m *appModel) inGamepadSection() bool {
	return m.mainTab.Get() == tabGamepad
}

// openGamepadInformation shows the brand, model, characteristics and manual
// screen, loading the information saved for the connected controller.
func (m *appModel) openGamepadInformation() {
	m.stopControllerPreview()
	m.loadGamepadInformation()
	m.gamepadNav.Push(routeGuide)
}

func (m *appModel) loadGamepadInformation() {
	m.gamepadBrand.Set("")
	m.gamepadModel.Set("")
	m.gamepadInfoStatus.Set(gamepadInfoNone)
	m.gamepadEditing.Set(false)
	if err := m.gamepadManual.Err(); err != nil {
		m.gamepadInfoStatus.Set(gamepadInfoLoadFailed)
		m.gamepadEditing.Set(true)
		return
	}
	manual := m.gamepadManual.GetUntracked()
	if manual.Brand == "" && manual.Model == "" {
		m.gamepadEditing.Set(true)
		return
	}
	m.gamepadBrand.Set(manual.Brand)
	m.gamepadModel.Set(manual.Model)
}

// saveGamepadInformation stores the brand and model remembered for the manual.
func (m *appModel) saveGamepadInformation() {
	manual := Guide{
		Brand: strings.TrimSpace(m.gamepadBrand.Get()),
		Model: strings.TrimSpace(m.gamepadModel.Get()),
	}
	if err := m.gamepadManual.Set(manual); err != nil {
		m.gamepadInfoStatus.Set(gamepadInfoSaveFailed)
		return
	}
	m.gamepadBrand.Set(manual.Brand)
	m.gamepadModel.Set(manual.Model)
	m.gamepadInfoStatus.Set(gamepadInfoNone)
	m.gamepadEditing.Set(false)
}

// editGamepadInformation enables the brand and model fields.
func (m *appModel) editGamepadInformation() {
	m.gamepadInfoStatus.Set(gamepadInfoNone)
	m.gamepadEditing.Set(true)
}

// openGamepadManual opens the manuals.plus search for the brand and model.
func (m *appModel) openGamepadManual() {
	manual := Guide{
		Brand: strings.TrimSpace(m.gamepadBrand.Get()),
		Model: strings.TrimSpace(m.gamepadModel.Get()),
	}
	if manual.Brand == "" || manual.Model == "" {
		m.gamepadInfoStatus.Set(gamepadInfoMissingFields)
		return
	}
	m.cx.OpenURL(manual.ManualURL(), nil)
}

// openConnection shows the connection screen and tries discovery when there is
// no connection. It retries even if Bluetooth was last seen off, since the user
// may have enabled it outside the app.
func (m *appModel) openConnection() {
	m.setMainTab(tabConnection)
	m.stopControllerPreview()
	canScan := !hasDevice(m.connected.Get()) &&
		(!hasDevice(m.connecting.Get()) || hasDevice(m.pendingReconnect.device))
	if canScan && !m.scanning.Get() {
		m.startScanning()
	}
}

// openSettings shows app settings.
func (m *appModel) openSettings() {
	m.setMainTab(tabSettings)
}

// openLanguageSettings shows the language options.
func (m *appModel) openLanguageSettings() {
	m.stopControllerPreview()
	m.settingsNav.Push(routeLanguage)
}

// openThemeSettings shows the theme options.
func (m *appModel) openThemeSettings() {
	m.stopControllerPreview()
	m.settingsNav.Push(routeTheme)
}

// Layout breakpoints mirror the adaptive shell: phones use a bottom bar,
// tablets a leading rail and desktop a sidebar.
const (
	phoneBreakpoint   = core.Points(640)
	sidebarBreakpoint = core.Points(900)
)

// phoneLayout reports whether the window is phone sized.
func (m *appModel) phoneLayout() bool {
	width := m.cx.Env().Window().Width
	return width > 0 && width < phoneBreakpoint
}

// sidebarLayout reports whether the window is wide enough for the sidebar.
func (m *appModel) sidebarLayout() bool {
	width := m.cx.Env().Window().Width
	return width == 0 || width >= sidebarBreakpoint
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

// connectDevice starts a connection and leaves the panel usable. Discovery
// pauses during the attempt and resumes if it fails or is canceled.
func (m *appModel) connectDevice(device Device) {
	if hasDevice(m.connected.Get()) || hasDevice(m.connecting.Get()) || m.canceling.Get() {
		return
	}
	m.pendingReconnect = pendingBLEConnect{}
	if m.connector != nil {
		m.connectConnectorDevice(device)
		return
	}
	m.connectBLEDevice(device, false)
}

// cancelConnect asks the transport to abort the in-flight connection.
func (m *appModel) cancelConnect() {
	if !hasDevice(m.connecting.Get()) || m.canceling.Get() {
		return
	}
	if m.connector != nil {
		m.canceling.Set(true)
		m.connector.CancelConnect()
		return
	}
	m.cancelBLEConnect()
}

// disconnectDevice drops the active connection.
func (m *appModel) disconnectDevice() {
	if !hasDevice(m.connected.Get()) {
		return
	}
	if m.connector != nil {
		m.disconnectConnector()
		return
	}
	m.disconnectBLE()
}

func (m *appModel) connectConnectorDevice(device Device) {
	m.notice.Set(notice{})
	m.connecting.Set(device)
	m.canceling.Set(false)
	m.scanning.Set(false)

	key := deviceKey(device)
	go func() {
		_ = m.connector.StopScan()
		err := m.connector.Connect(key)
		m.cx.Post(func() {
			canceled := m.canceling.Get()
			m.connecting.Set(Device{})
			m.canceling.Set(false)
			if canceled {
				m.connected.Set(Device{})
				if err == nil {
					go func() { _ = m.connector.Disconnect() }()
				}
				m.resumeScanning()
				return
			}
			switch {
			case err == nil:
				m.connected.Set(device)
				m.scanning.Set(false)
				m.notice.Set(notice{})
			case errors.Is(err, ErrConnectCanceled):
				m.notice.Set(notice{})
				m.resumeScanning()
			case errors.Is(err, ErrUnsupportedProtocol):
				m.notice.Set(notice{
					Title:  locales.RejectedTitle(m.cx),
					Detail: locales.RejectedDetail(m.cx, deviceName(device)),
				})
				m.resumeScanning()
			default:
				m.notice.Set(notice{Title: locales.ConnectFailedTitle(m.cx), Detail: locales.ConnectFailedDetail(m.cx)})
				m.resumeScanning()
			}
		})
	}()
}

func (m *appModel) disconnectConnector() {
	m.manualDisconnect = true
	go func() {
		err := m.connector.Disconnect()
		m.cx.Post(func() {
			if err != nil {
				m.manualDisconnect = false
				m.notice.Set(notice{Title: locales.ConnectFailedTitle(m.cx), Detail: locales.ConnectFailedDetail(m.cx)})
				return
			}
			if !m.manualDisconnect {
				return
			}
			m.manualDisconnect = false
			m.connected.Set(Device{})
			m.connecting.Set(Device{})
			m.canceling.Set(false)
			m.resetCapabilities()
			if m.configuringController() {
				m.resetToGamepadRoute()
			}
			m.resumeScanning()
		})
	}()
}

// scanFailure turns a scan error into the message the panel shows.
func scanFailure(cx *core.Scope, err error) notice {
	if errors.Is(err, ErrBluetoothDisabled) || errors.Is(err, ErrNoAdapter) {
		return notice{Title: locales.ScanFailedTitle(cx), Detail: locales.BluetoothOffDetail(cx)}
	}
	return notice{Title: locales.ScanFailedTitle(cx), Detail: err.Error()}
}

// deviceKey is the service's key for a device: its address, else its name.
func deviceKey(device Device) string {
	if device.Address != "" {
		return device.Address
	}
	return device.Identifier
}

// deviceName is what the app shows for a device.
func deviceName(device Device) string {
	if name := strings.TrimSpace(device.Identifier); name != "" {
		return name
	}
	if device.Address != "" {
		return device.Address
	}
	return "?"
}

func hasDevice(device Device) bool {
	return device.Address != "" || device.Identifier != ""
}
