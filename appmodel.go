package main

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/operaodev/gopad/internal/application/usecases"
	"github.com/operaodev/gopad/internal/domain"
	localstorage "github.com/operaodev/gopad/internal/infrastructure/storage"
	"github.com/operaodev/gopad/locales"
	"github.com/operaodev/gopad/services"
	configui "github.com/operaodev/gopad/ui/screens/configuration"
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

// gamepadInfoStatus is the feedback shown on the controller information
// screen after loading, saving or asking for the manual.
type gamepadInfoStatus uint8

const (
	gamepadInfoNone gamepadInfoStatus = iota
	gamepadInfoMissingFields
	gamepadInfoSaveFailed
	gamepadInfoLoadFailed
)

// appScreen is the page shown beside the sidebar.
type appScreen uint8

const (
	screenConnection appScreen = iota
	screenGamepad
	screenGamepadInformation
	screenGamepadInfo
	screenSettings
	screenLanguage
	screenTheme
	screenAccount
	screenConfigure
)

// appRoute is one page of the main navigation stack. Exported fields keep the
// routes JSON-serializable for NSGo's DevKeepNav development persistence.
type appRoute struct {
	Screen  appScreen
	Section configui.Section
}

func mainRoute(screen appScreen) appRoute {
	return appRoute{Screen: screen}
}

func configRoute(section configui.Section) appRoute {
	return appRoute{Screen: screenConfigure, Section: section}
}

// appModel owns the Bluetooth service and the state shared by the app's
// sections.
type appModel struct {
	cx        *core.Scope
	service   deviceConnector
	input     *services.InputService
	gamepads  *usecases.GamepadUseCases
	devices   *core.Collection[string, services.Device]
	scanning  *core.Signal[bool]
	bluetooth *core.Signal[bluetoothState]
	// connecting is the device whose connection is in progress.
	connecting *core.Signal[services.Device]
	// canceling says an in-flight connection was asked to stop.
	canceling       *core.Signal[bool]
	connected       *core.Signal[services.Device]
	notice          *core.Signal[notice]
	accountEmail    *core.Signal[string]
	accountPassword *core.Signal[string]
	accountConfirm  *core.Signal[string]
	accountCreating *core.Signal[bool]
	nav             *base.Nav[appRoute]
	language        *core.Signal[string]
	themeMode       *core.Signal[string]
	sidebarOpen     *core.Signal[bool]

	protocol            services.ProtocolSession
	capabilities        *core.Signal[*services.ControllerCapabilities]
	capabilitiesLoading *core.Signal[bool]
	capabilitiesError   *core.Signal[string]
	firmware            *core.Signal[*services.FirmwareStatus]
	firmwareLoading     *core.Signal[bool]
	firmwareError       *core.Signal[string]
	capabilitiesToken   uint64

	configuration *configui.Model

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
		cx:              cx,
		service:         service,
		input:           services.NewInputService(),
		gamepads:        usecases.NewGamepadUseCases(localstorage.NewGamepadRepository(cx.Storage())),
		devices:         core.NewCollection(cx, deviceKey, []services.Device(nil)),
		scanning:        core.NewSignal(cx, false),
		bluetooth:       core.NewSignal(cx, bluetoothUnknown),
		connecting:      core.NewSignal(cx, services.Device{}),
		canceling:       core.NewSignal(cx, false),
		connected:       core.NewSignal(cx, services.Device{}),
		notice:          core.NewSignal(cx, notice{}),
		accountEmail:    core.NewSignal(cx, ""),
		accountPassword: core.NewSignal(cx, ""),
		accountConfirm:  core.NewSignal(cx, ""),
		accountCreating: core.NewSignal(cx, false),
		nav:             base.NewNav(cx, mainRoute(screenConnection)),
		language:        core.NewSignal(cx, savedLanguage),
		themeMode:       core.NewSignal(cx, savedTheme),
		sidebarOpen:     core.NewSignal(cx, true),

		capabilities:        core.NewSignal(cx, &services.ControllerCapabilities{}),
		capabilitiesLoading: core.NewSignal(cx, false),
		capabilitiesError:   core.NewSignal(cx, ""),
		firmware:            core.NewSignal[*services.FirmwareStatus](cx, nil),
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

	state := core.NewSignal(cx, configui.NewState())
	m.configuration = configui.NewModel(configui.ModelProps{
		CX:           cx,
		State:        state,
		Protocol:     func() services.ProtocolSession { return m.protocol },
		DeviceName:   func() string { return deviceName(m.connected.Get()) },
		Input:        m.input,
		Capabilities: m.controllerCapabilities,
		Layout:       m.displayControllerLayout,
		Section:      m.configurationSection,
	})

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
			if m.currentScreen() == screenGamepad {
				m.startControllerPreview()
			}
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
				m.resetToGamepadRoute()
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
		m.configuration.StopTracking()
		m.stopControllerPreview()
		m.resetCapabilities()
		m.input.Close()
		_ = service.Close()
	})

	m.startScanning()
	return m
}

// view returns the app's root view.
func (m *appModel) view() core.Node { return m.home() }

// currentRoute returns the top route of the navigation stack.
func (m *appModel) currentRoute() appRoute {
	routes := m.nav.Routes()
	if len(routes) == 0 {
		return mainRoute(screenConnection)
	}
	return routes[len(routes)-1]
}

// currentScreen returns the top page of the navigation stack.
func (m *appModel) currentScreen() appScreen {
	return m.currentRoute().Screen
}

// popRoute pops the top page and runs the side effects of revealing the page
// underneath.
func (m *appModel) popRoute() {
	routes := m.nav.Routes()
	if len(routes) <= 1 {
		return
	}
	popped := routes[len(routes)-1]
	m.nav.Pop(1)
	m.afterRoutePopped(popped, m.currentRoute())
}

// afterRoutePopped restores the state of the revealed route when a page is
// popped by a header button or by the platform's back gesture.
func (m *appModel) afterRoutePopped(popped, now appRoute) {
	if popped.Screen == screenConfigure {
		m.configuration.StopStickTracking()
		m.configuration.StopButtonCapture()
	}
	if now.Screen == screenGamepad {
		m.configuration.StopStickTracking()
		m.configuration.StopButtonCapture()
		m.stopScanning()
		m.resumeGamepadRoot()
	}
}

// resumeGamepadRoot starts the preview and prefetch for the Gamepad page.
func (m *appModel) resumeGamepadRoot() {
	m.cx.Post(func() {
		m.startControllerPreview()
		m.prefetchGamepadData()
	})
}

// resetToGamepadRoute returns to the Gamepad root when the controller
// disconnects during configuration.
func (m *appModel) resetToGamepadRoute() {
	m.configuration.StopStickTracking()
	m.configuration.StopButtonCapture()
	m.nav.SetRoutes(mainRoute(screenGamepad))
}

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
	m.configuration.Reset()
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
			if m.configuringController() || m.inGamepadSection() {
				m.configuration.Ensure()
			}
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
	m.configuration.StopStickTracking()
	m.stopControllerPreview()
	m.configuration.Reset()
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
	if m.currentScreen() != screenConnection || m.bluetooth.Get() == bluetoothOff ||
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
	m.configuration.StopStickTracking()
	m.configuration.StopButtonCapture()
	m.stopControllerPreview()
	m.stopScanning()
	m.nav.SetRoutes(mainRoute(screenGamepad))
	// Let the screen change commit before the preview checks it.
	m.resumeGamepadRoot()
}

// prefetchGamepadData asks for the controller capabilities and configuration
// as soon as the gamepad section opens, so its subsections do not wait when
// the user enters them.
func (m *appModel) prefetchGamepadData() {
	if !m.inGamepadSection() || !hasDevice(m.connected.Get()) {
		return
	}
	if m.protocol == nil && !m.capabilitiesLoading.Get() {
		m.loadCapabilities()
	}
	m.configuration.Ensure()
}

// inGamepadSection reports whether the current screen belongs to Gamepad.
func (m *appModel) inGamepadSection() bool {
	switch m.currentScreen() {
	case screenGamepad, screenGamepadInformation, screenGamepadInfo:
		return true
	default:
		return false
	}
}

// openGamepadInfo shows the controller characteristics from Information.
func (m *appModel) openGamepadInfo() {
	m.stopControllerPreview()
	m.nav.Push(mainRoute(screenGamepadInfo))
}

// openGamepadInformation shows the brand, model and manual screen, loading the
// information saved for the connected controller.
func (m *appModel) openGamepadInformation() {
	m.stopControllerPreview()
	m.loadGamepadInformation()
	m.nav.Push(mainRoute(screenGamepadInformation))
}

func (m *appModel) loadGamepadInformation() {
	m.gamepadBrand.Set("")
	m.gamepadModel.Set("")
	m.gamepadInfoStatus.Set(gamepadInfoNone)
	m.gamepadEditing.Set(false)
	if address := m.connected.Get().Address; address != "" {
		gamepad, err := m.gamepads.Get(context.Background(), address)
		switch {
		case err == nil:
			m.gamepadBrand.Set(gamepad.Brand)
			m.gamepadModel.Set(gamepad.Model)
		case errors.Is(err, domain.ErrGamepadNotFound):
			// A new controller has nothing saved yet, so start editing.
			m.gamepadEditing.Set(true)
		default:
			m.gamepadInfoStatus.Set(gamepadInfoLoadFailed)
			m.gamepadEditing.Set(true)
		}
	}
}

// saveGamepadInformation creates or updates the brand and model remembered
// for the connected controller.
func (m *appModel) saveGamepadInformation() {
	address := m.connected.Get().Address
	if address == "" {
		return
	}
	gamepad := domain.Gamepad{
		Address: address,
		Brand:   strings.TrimSpace(m.gamepadBrand.Get()),
		Model:   strings.TrimSpace(m.gamepadModel.Get()),
	}
	err := m.gamepads.Update(context.Background(), gamepad)
	if errors.Is(err, domain.ErrGamepadNotFound) {
		err = m.gamepads.Create(context.Background(), gamepad)
	}
	if err != nil {
		m.gamepadInfoStatus.Set(gamepadInfoSaveFailed)
		return
	}
	m.gamepadBrand.Set(gamepad.Brand)
	m.gamepadModel.Set(gamepad.Model)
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
	gamepad := domain.Gamepad{
		Brand: strings.TrimSpace(m.gamepadBrand.Get()),
		Model: strings.TrimSpace(m.gamepadModel.Get()),
	}
	if gamepad.Brand == "" || gamepad.Model == "" {
		m.gamepadInfoStatus.Set(gamepadInfoMissingFields)
		return
	}
	m.cx.OpenURL(gamepad.ManualURL(), nil)
}

// openConnection shows the connection screen and tries discovery when there is
// no connection. It retries even if Bluetooth was last seen off, since the user
// may have enabled it outside the app.
func (m *appModel) openConnection() {
	m.stopControllerPreview()
	m.nav.SetRoutes(mainRoute(screenConnection))
	canScan := !hasDevice(m.connected.Get()) && !hasDevice(m.connecting.Get())
	if canScan && !m.scanning.Get() {
		m.startScanning()
	}
}

// openSettings shows app settings.
func (m *appModel) openSettings() {
	m.stopControllerPreview()
	m.stopScanning()
	m.nav.SetRoutes(mainRoute(screenSettings))
}

// openLanguageSettings shows the language options.
func (m *appModel) openLanguageSettings() {
	m.stopControllerPreview()
	m.nav.Push(mainRoute(screenLanguage))
}

// openThemeSettings shows the theme options.
func (m *appModel) openThemeSettings() {
	m.stopControllerPreview()
	m.nav.Push(mainRoute(screenTheme))
}

// openAccount shows the account screen.
func (m *appModel) openAccount() {
	m.stopControllerPreview()
	m.stopScanning()
	m.accountCreating.Set(false)
	m.accountConfirm.Set("")
	m.nav.SetRoutes(mainRoute(screenAccount))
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
	return !m.configuringController() && m.sidebarOpen.Get() && !m.sidebarNarrow()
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
				m.resetToGamepadRoute()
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
