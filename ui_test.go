package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/operaodev/gopad/services"
)

// fakeDeviceService answers the app without touching Bluetooth.
type fakeDeviceService struct {
	mu                   sync.Mutex
	devices              []services.Device
	scanErr              error
	connectErrs          map[string]error
	protocolCaps         services.ControllerCapabilities
	protocolErr          error
	protocolFirmware     services.FirmwareStatus
	protocolFirmwareErr  error
	protocolFirmwareGate <-chan struct{}
	onDevicesChanged     func([]services.Device)
	onConnected          func(services.Device)
	onDisconnected       func(services.Device)
	onBluetooth          func(bool)
	lastConnect          string
	connected            *services.Device
}

func (f *fakeDeviceService) SetOnDevicesChanged(fn func([]services.Device)) {
	f.mu.Lock()
	f.onDevicesChanged = fn
	f.mu.Unlock()
}

func (f *fakeDeviceService) SetOnConnected(fn func(services.Device)) {
	f.mu.Lock()
	f.onConnected = fn
	f.mu.Unlock()
}

func (f *fakeDeviceService) SetOnDisconnected(fn func(services.Device)) {
	f.mu.Lock()
	f.onDisconnected = fn
	f.mu.Unlock()
}

func (f *fakeDeviceService) SetOnBluetoothChanged(fn func(bool)) {
	f.mu.Lock()
	f.onBluetooth = fn
	f.mu.Unlock()
}

func (f *fakeDeviceService) StartScan() error {
	f.mu.Lock()
	err := f.scanErr
	devices := append([]services.Device(nil), f.devices...)
	onChanged := f.onDevicesChanged
	onBluetooth := f.onBluetooth
	f.mu.Unlock()
	if err != nil {
		if onBluetooth != nil {
			onBluetooth(false)
		}
		return err
	}
	if onBluetooth != nil {
		onBluetooth(true)
	}
	if onChanged != nil {
		onChanged(devices)
	}
	return nil
}

func (f *fakeDeviceService) StopScan() error { return nil }

func (f *fakeDeviceService) Devices() []services.Device {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]services.Device(nil), f.devices...)
}

func (f *fakeDeviceService) Connect(address string) error {
	f.mu.Lock()
	f.lastConnect = address
	err := f.connectErrs[address]
	var device *services.Device
	for i := range f.devices {
		if deviceKey(f.devices[i]) == address {
			found := f.devices[i]
			device = &found
			break
		}
	}
	onConnected := f.onConnected
	f.mu.Unlock()

	if err != nil {
		return err
	}
	if device == nil {
		return fmt.Errorf("%w: %s", services.ErrDeviceNotFound, address)
	}
	f.mu.Lock()
	f.connected = device
	f.mu.Unlock()
	if onConnected != nil {
		onConnected(*device)
	}
	return nil
}

func (f *fakeDeviceService) Disconnect() error {
	f.mu.Lock()
	device := f.connected
	f.connected = nil
	onDisconnected := f.onDisconnected
	f.mu.Unlock()
	if device != nil && onDisconnected != nil {
		onDisconnected(*device)
	}
	return nil
}

func (f *fakeDeviceService) CancelConnect() {}

func (f *fakeDeviceService) OpenProtocol(context.Context) (services.ProtocolSession, error) {
	f.mu.Lock()
	caps := f.protocolCaps
	err := f.protocolErr
	firmware := f.protocolFirmware
	firmwareErr := f.protocolFirmwareErr
	firmwareGate := f.protocolFirmwareGate
	f.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if caps.Protocol == "" {
		caps = defaultControllerCapabilities()
	}
	if firmware.Latest == "" {
		firmware = defaultFirmwareStatus()
	}
	return &fakeProtocolSession{
		capabilities: caps,
		firmware:     firmware,
		firmwareErr:  firmwareErr,
		firmwareGate: firmwareGate,
	}, nil
}

func (f *fakeDeviceService) Close() error { return nil }

// fakeProtocolSession answers the protocol API without a controller.
type fakeProtocolSession struct {
	mu           sync.Mutex
	capabilities services.ControllerCapabilities
	firmware     services.FirmwareStatus
	firmwareErr  error
	firmwareGate <-chan struct{}
	config       *services.ControllerConfig
	applied      []services.ControllerConfig
	closed       bool
}

func (s *fakeProtocolSession) Capabilities(context.Context) (*services.ControllerCapabilities, error) {
	caps := s.capabilities
	return &caps, nil
}

func (s *fakeProtocolSession) FirmwareStatus(ctx context.Context) (*services.FirmwareStatus, error) {
	if s.firmwareGate != nil {
		select {
		case <-s.firmwareGate:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if s.firmwareErr != nil {
		return nil, s.firmwareErr
	}
	status := s.firmware
	return &status, nil
}

func (s *fakeProtocolSession) ReadConfig(context.Context) (*services.ControllerConfig, error) {
	if s.config != nil {
		return s.config, nil
	}
	return &services.ControllerConfig{}, nil
}

func (s *fakeProtocolSession) ApplyConfig(_ context.Context, cfg services.ControllerConfig) error {
	s.mu.Lock()
	s.applied = append(s.applied, cfg)
	s.mu.Unlock()
	return nil
}

func (s *fakeProtocolSession) Close() error {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	return nil
}

func defaultControllerCapabilities() services.ControllerCapabilities {
	return services.ControllerCapabilities{
		Protocol:      services.ProtocolKeyLinker,
		VID:           "1006",
		PID:           "2013",
		Model:         6,
		Version:       "1.13",
		JoystickLeft:  true,
		JoystickRight: true,
		Joystick3D:    true,
		TriggerLeft:   true,
		TriggerRight:  true,
		Buttons:       []services.KeyCode{0x01, 0x02, 0x03, 0x04, 0x05},
		ChangeKey:     true,
		MotorCount:    4,
		MacroSlots:    6,
		MacroNames:    []string{"M1", "M2", "M3", "M4", "M5", "M6"},
		LightZones:    1,
		Turbo:         true,
		TurboKeys:     []services.KeyCode{0x01, 0x02},
		Gyroscope:     true,
	}
}

func defaultFirmwareStatus() services.FirmwareStatus {
	return services.FirmwareStatus{Latest: "1.05", Updated: true}
}

func (f *fakeDeviceService) lastConnectAddress() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastConnect
}

// cancelDeviceService blocks Connect until the app cancels it.
type cancelDeviceService struct {
	*fakeDeviceService
	release chan struct{}
	once    sync.Once
	mu      sync.Mutex
	cancels int
}

func (s *cancelDeviceService) Connect(string) error {
	<-s.release
	return services.ErrConnectCanceled
}

func (s *cancelDeviceService) CancelConnect() {
	s.once.Do(func() { close(s.release) })
	s.mu.Lock()
	s.cancels++
	s.mu.Unlock()
}

func (s *cancelDeviceService) cancelCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cancels
}

func startApp(t *testing.T, service deviceConnector, locale string) *nsgotest.App {
	t.Helper()
	return startAppWith(t, service, locale, nsgotest.Size(980, 760))
}

func startAppWith(t *testing.T, service deviceConnector, locale string, opts ...nsgotest.Option) *nsgotest.App {
	t.Helper()
	options := append([]nsgotest.Option{nsgotest.Locale(locale)}, opts...)
	return nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.SetAppearance(core.AppearanceDark)
		cx.SetTheme(steamTheme())
		return newAppModel(cx, service).view()
	}, options...)
}

func TestDevicesPanelOpensAtStartup(t *testing.T) {
	service := &fakeDeviceService{devices: []services.Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: services.ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:connection-screen", time.Second)
	app.Find("id:devices-trigger")
	app.WaitFor("text:KeyLinker Pad", time.Second)
	if title := app.Find("id:connection-title").Text; title != "Connection" {
		t.Fatalf("connection title = %q, want Connection", title)
	}
}

func TestDevicesPanelClosesAndReopens(t *testing.T) {
	service := &fakeDeviceService{devices: []services.Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: services.ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:connection-screen", time.Second)
	app.Press("id:connection-back")
	app.WaitForGone("id:connection-screen", time.Second)
	app.Press("id:home-find")
	app.WaitFor("id:connection-screen", time.Second)
}

func TestGamepadSectionShowsNoController(t *testing.T) {
	service := &fakeDeviceService{devices: []services.Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: services.ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:connection-screen", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-screen", time.Second)
	if height := app.Find("id:gamepad-screen").Bounds().Size.Height; height < 600 {
		t.Fatalf("gamepad screen height = %.0f, want it to fill the content area", height)
	}
	app.WaitFor("id:home-disconnected-title", time.Second)
	if title := app.Find("id:home-disconnected-title").Text; title != "No controller connected" {
		t.Fatalf("gamepad state title = %q, want the no-controller title", title)
	}
}

func TestGamepadSectionShowsBluetoothOff(t *testing.T) {
	service := &fakeDeviceService{scanErr: services.ErrBluetoothDisabled}

	app := startApp(t, service, "en")
	app.WaitFor("id:connect-notice-title", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitFor("id:home-bluetooth-off", time.Second)
	if title := app.Find("id:home-bluetooth-off-title").Text; !strings.Contains(strings.ToLower(title), "bluetooth") {
		t.Fatalf("gamepad Bluetooth title = %q, want Bluetooth", title)
	}
}

func TestGamepadSectionShowsCapabilities(t *testing.T) {
	service := &fakeDeviceService{devices: []services.Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: services.ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)

	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-capabilities", time.Second)
	app.WaitFor("text:1.05", time.Second)
	checks := map[string]string{
		"protocol":        "KeyLinker",
		"vid":             "1006",
		"pid":             "2013",
		"model":           "6",
		"version":         "1.13",
		"firmware-status": "Yes",
		"firmware-latest": "1.05",
		"joysticks":       "L + R + 3D",
		"triggers":        "L + R",
		"buttons":         "5 · remap",
		"motors":          "4",
		"macros":          "6 · M1, M2, M3, M4, M5, M6",
		"turbo":           "Yes",
		"gyroscope":       "Yes",
	}
	for name, want := range checks {
		got := app.Find("id:gamepad-capability-" + name + "-value").Text
		if got != want {
			t.Fatalf("%s capability = %q, want %q", name, got, want)
		}
	}
}

func TestConfigureControllerChangesSidebar(t *testing.T) {
	service := &fakeDeviceService{devices: []services.Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: services.ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-screen", time.Second)
	app.Press("id:home-manage")
	app.WaitFor("id:controller-config-screen", time.Second)

	if app.Exists("id:main-sidebar") {
		t.Fatal("main sidebar remained visible in controller configuration")
	}
	if got := app.Find("id:sidebar-gopad-label").Text; got != "GoPad" {
		t.Fatalf("sidebar home label = %q, want GoPad", got)
	}
	labels := map[string]string{
		"joysticks": "Joysticks",
		"triggers":  "Triggers",
		"buttons":   "Buttons",
		"vibration": "Vibration",
		"turbo":     "Turbo",
		"lights":    "Lights",
		"macros":    "Macros",
	}
	for name, want := range labels {
		if got := app.Find("id:sidebar-config-" + name + "-label").Text; got != want {
			t.Fatalf("%s sidebar label = %q, want %q", name, got, want)
		}
	}

	for _, option := range []struct{ trigger, title string }{
		{"config-triggers-trigger", "Triggers"},
		{"config-buttons-trigger", "Buttons"},
		{"config-vibration-trigger", "Vibration"},
		{"config-turbo-trigger", "Turbo"},
		{"config-lights-trigger", "Lights"},
		{"config-macros-trigger", "Macros"},
		{"config-joysticks-trigger", "Joysticks"},
	} {
		app.Press("id:" + option.trigger)
		if got := app.Find("id:controller-config-title").Text; got != option.title {
			t.Fatalf("configuration title = %q, want %q", got, option.title)
		}
	}

	app.Press("id:sidebar-gopad")
	app.WaitFor("id:gamepad-screen", time.Second)
	app.WaitForGone("id:controller-config-screen", time.Second)
	if !app.Exists("id:main-sidebar") || app.Exists("id:sidebar-gopad") {
		t.Fatal("GoPad did not restore the main sidebar")
	}
	if got := app.Find("id:sidebar-gopad-main-label").Text; got != "GoPad" {
		t.Fatalf("main sidebar GoPad label = %q, want GoPad", got)
	}
	app.Press("id:sidebar-gopad-main")
	app.WaitFor("id:home-connected", time.Second)
}

func TestGamepadRendersGridBeforeFirmware(t *testing.T) {
	firmwareGate := make(chan struct{})
	service := &fakeDeviceService{
		devices: []services.Device{
			{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: services.ProtocolKeyLinker},
		},
		protocolFirmwareGate: firmwareGate,
	}

	app := startApp(t, service, "en")
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-capabilities", time.Second)

	if got := app.Find("id:gamepad-capability-vid-value").Text; got != "1006" {
		t.Fatalf("VID while firmware loads = %q, want 1006", got)
	}
	if got := app.Find("id:gamepad-capability-firmware-status-value").Text; got != "Checking…" {
		t.Fatalf("firmware status while loading = %q, want Checking…", got)
	}

	close(firmwareGate)
	app.WaitFor("text:1.05", time.Second)
	if got := app.Find("id:gamepad-capability-firmware-status-value").Text; got != "Yes" {
		t.Fatalf("firmware status after load = %q, want Yes", got)
	}
}

func TestSettingsButtonOpensScreen(t *testing.T) {
	service := &fakeDeviceService{devices: []services.Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: services.ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:devices-panel", time.Second)
	app.Press("id:settings-trigger")
	app.WaitFor("id:settings-screen", time.Second)
	app.WaitForGone("id:devices-panel", time.Second)
	if title := app.Find("id:settings-title").Text; title != "Settings" {
		t.Fatalf("settings title = %q, want Settings", title)
	}
	app.Find("id:settings-language")
	app.Find("id:settings-theme")
	app.Press("id:settings-back")
	app.WaitForGone("id:settings-screen", time.Second)
}

func TestLanguageSwitchUpdatesApp(t *testing.T) {
	service := &fakeDeviceService{devices: []services.Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: services.ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:devices-panel", time.Second)
	app.Press("id:settings-trigger")
	app.WaitFor("id:settings-screen", time.Second)
	app.Press("id:settings-language")
	app.WaitFor("id:language-screen", time.Second)
	app.Press("id:language-es")
	app.WaitFor("id:language-title", time.Second)
	if title := app.Find("id:language-title").Text; title != "Idioma" {
		t.Fatalf("language title = %q, want Idioma", title)
	}
	app.Press("id:language-system")
	if title := app.Find("id:language-title").Text; title != "Language" {
		t.Fatalf("language title = %q after system, want Language", title)
	}
}

func TestThemeSwitchChangesAppearance(t *testing.T) {
	service := &fakeDeviceService{devices: []services.Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: services.ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:devices-panel", time.Second)
	darkBackground := app.Find("id:app").Style.Background

	app.Press("id:settings-trigger")
	app.WaitFor("id:settings-screen", time.Second)
	app.Press("id:settings-theme")
	app.WaitFor("id:theme-screen", time.Second)
	app.Press("id:theme-light")
	if !app.Find("id:theme-light").Props.Selected {
		t.Fatal("the light theme was not selected")
	}

	lightBackground := app.Find("id:app").Style.Background
	if lightBackground == darkBackground {
		t.Fatal("switching theme left the app background unchanged")
	}
}

func TestAccountButtonOpensPanel(t *testing.T) {
	service := &fakeDeviceService{devices: []services.Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: services.ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:devices-panel", time.Second)
	app.Press("id:account-trigger")
	app.WaitFor("id:account-panel", time.Second)
}

func TestScanIconSpinsWhileScanning(t *testing.T) {
	service := &fakeDeviceService{devices: []services.Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: services.ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:scan-icon", time.Second)
	if keyframes := app.Find("id:scan-icon").Style.Animation.Keyframes; keyframes != core.KeyframesSpin {
		t.Fatalf("scan icon keyframes = %v, want spin", keyframes)
	}

	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)
	if keyframes := app.Find("id:scan-icon").Style.Animation.Keyframes; keyframes == core.KeyframesSpin {
		t.Fatal("scan icon kept spinning after connecting")
	}
}

func TestSidebarCollapsesOnNarrowWindow(t *testing.T) {
	service := &fakeDeviceService{devices: []services.Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: services.ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:sidebar-devices-label", time.Second)

	app.Resize(480, 720)
	app.WaitForGone("id:sidebar-devices-label", time.Second)
	if width := app.Find("id:sidebar").Bounds().Size.Width; width > 100 {
		t.Fatalf("narrow sidebar width = %.0f, want 56", width)
	}
	if app.Exists("id:sidebar-toggle") {
		t.Fatal("the sidebar toggle showed while the window was narrow")
	}

	app.Resize(980, 760)
	app.WaitFor("id:sidebar-devices-label", time.Second)
	if width := app.Find("id:sidebar").Bounds().Size.Width; width < 150 {
		t.Fatalf("wide sidebar width = %.0f, want 224", width)
	}
	app.Find("id:sidebar-toggle")
}

func TestSidebarToggles(t *testing.T) {
	service := &fakeDeviceService{devices: []services.Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: services.ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:sidebar-devices-label", time.Second)
	app.Press("id:sidebar-toggle")
	app.WaitForGone("id:sidebar-devices-label", time.Second)
	if width := app.Find("id:sidebar").Bounds().Size.Width; width > 100 {
		t.Fatalf("collapsed sidebar width = %.0f, want 56", width)
	}
	app.Press("id:sidebar-toggle")
	app.WaitFor("id:sidebar-devices-label", time.Second)
	if width := app.Find("id:sidebar").Bounds().Size.Width; width < 150 {
		t.Fatalf("expanded sidebar width = %.0f, want 224", width)
	}
}

func TestDevicesPanelRejectsDeviceWithoutProtocol(t *testing.T) {
	service := &fakeDeviceService{
		devices: []services.Device{
			{Identifier: "Unknown Pad", Address: "unknown", RSSI: -42},
			{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -60, Protocol: services.ProtocolKeyLinker},
		},
		connectErrs: map[string]error{
			"unknown": fmt.Errorf("%w: unknown", services.ErrUnsupportedProtocol),
		},
	}

	app := startApp(t, service, "en")
	app.WaitFor("text:Unknown Pad", time.Second)
	app.Find("text:Compatible")
	app.Find("text:Not compatible")
	app.Press("label:Connect to Unknown Pad")
	app.WaitFor("id:connect-notice-detail", time.Second)

	detail := app.Find("id:connect-notice-detail").Text
	if !strings.Contains(detail, "Unknown Pad") || !strings.Contains(strings.ToLower(detail), "compatible") {
		t.Fatalf("rejection notice = %q, want the device name and compatibility", detail)
	}
	if address := service.lastConnectAddress(); address != "unknown" {
		t.Fatalf("connected address = %q, want unknown", address)
	}
}

func TestDevicesPanelConnectsSupportedDevice(t *testing.T) {
	service := &fakeDeviceService{devices: []services.Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: services.ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)
	app.Find("id:connected-gamepad")
	if title := app.Find("id:connection-title").Text; title != "Connection" {
		t.Fatalf("connection title = %q, want Connection", title)
	}

	if detail := app.Find("id:connected-detail").Text; !strings.Contains(detail, "KeyLinker Pad") {
		t.Fatalf("connected detail = %q, want the device name", detail)
	}

	app.Press("id:connection-back")
	app.WaitFor("id:home-connected", time.Second)

	app.Press("id:devices-trigger")
	app.WaitFor("id:connected", time.Second)
	app.Press("id:disconnect")
	app.WaitForGone("id:connected", time.Second)
}

func TestDevicesPanelCancelsConnection(t *testing.T) {
	service := &cancelDeviceService{
		fakeDeviceService: &fakeDeviceService{devices: []services.Device{
			{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: services.ProtocolKeyLinker},
		}},
		release: make(chan struct{}),
	}

	app := startApp(t, service, "en")
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connecting", time.Second)
	app.Find("id:devices")
	app.Find("id:devices >> text:KeyLinker Pad")
	app.Press("id:cancel-connect")
	app.WaitForGone("id:connecting", time.Second)

	if got := service.cancelCount(); got != 1 {
		t.Fatalf("CancelConnect calls = %d, want 1", got)
	}
	if app.Exists("id:connected") {
		t.Fatal("a canceled connection reported connected")
	}
}

func TestDevicesPanelShowsScanFailure(t *testing.T) {
	service := &fakeDeviceService{scanErr: services.ErrBluetoothDisabled}

	app := startApp(t, service, "en")
	app.WaitFor("id:connect-notice-title", time.Second)
	if title := app.Find("id:connect-notice-title").Text; !strings.Contains(title, "Bluetooth") {
		t.Fatalf("scan failure title = %q, want Bluetooth", title)
	}
}

func TestHomeShowsGamepadOffWithoutController(t *testing.T) {
	service := &fakeDeviceService{devices: []services.Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: services.ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:devices-panel", time.Second)
	app.Press("id:connection-back")
	app.WaitForGone("id:devices-panel", time.Second)

	app.WaitFor("id:home-gamepad-off", time.Second)
	if title := app.Find("id:home-disconnected-title").Text; title != "No controller connected" {
		t.Fatalf("home title = %q, want the no-controller title", title)
	}
	if app.Exists("id:home-bluetooth-off") {
		t.Fatal("the Bluetooth state showed while Bluetooth was on")
	}

	app.Press("id:home-find")
	app.WaitFor("id:devices-panel", time.Second)
}

func TestHomeShowsBluetoothOffState(t *testing.T) {
	service := &fakeDeviceService{scanErr: services.ErrBluetoothDisabled}

	app := startApp(t, service, "en")
	app.WaitFor("id:connect-notice-title", time.Second)
	app.Press("id:connection-back")
	app.WaitForGone("id:devices-panel", time.Second)

	app.WaitFor("id:home-bluetooth-off", time.Second)
	app.Find("id:home-bluetooth-off-icon")
	if title := app.Find("id:home-bluetooth-off-title").Text; !strings.Contains(strings.ToLower(title), "bluetooth") {
		t.Fatalf("Bluetooth home title = %q, want Bluetooth", title)
	}
	if body := app.Find("id:home-bluetooth-off-body").Text; !strings.Contains(strings.ToLower(body), "turn on") {
		t.Fatalf("Bluetooth home body = %q, want the turn-on hint", body)
	}
	if app.Exists("id:home-disconnected") {
		t.Fatal("the gamepad state showed while Bluetooth was off")
	}
}

func TestDevicesPanelSpeaksSpanish(t *testing.T) {
	service := &fakeDeviceService{
		devices: []services.Device{{Identifier: "Control raro", Address: "raro", RSSI: -50}},
		connectErrs: map[string]error{
			"raro": fmt.Errorf("%w: raro", services.ErrUnsupportedProtocol),
		},
	}

	app := startApp(t, service, "es")
	app.WaitFor("text:Control raro", time.Second)
	app.Press("label:Conectar a Control raro")
	app.WaitFor("id:connect-notice-title", time.Second)

	if title := app.Find("id:connect-notice-title").Text; !strings.Contains(title, "rechazada") {
		t.Fatalf("rejection title = %q, want a Spanish rejection", title)
	}
	if detail := app.Find("id:connect-notice-detail").Text; !strings.Contains(strings.ToLower(detail), "compatible") {
		t.Fatalf("rejection detail = %q, want the Spanish compatibility message", detail)
	}
}

// TestScreenshots saves the panel for visual review under nsgo test -target.
func TestScreenshots(t *testing.T) {
	service := &fakeDeviceService{devices: []services.Device{
		{Identifier: "Gamepad2", Address: "AA:BB:CC:DD:EE:FF", RSSI: -55, Protocol: services.ProtocolKeyLinker},
		{Identifier: "Unknown Pad", Address: "11:22:33:44:55:66", RSSI: -72},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:connection-screen", time.Second)
	app.Screenshot("en/connection")

	app.Press("id:connection-back")
	app.WaitForGone("id:connection-screen", time.Second)
	app.Screenshot("en/home")

	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-screen", time.Second)
	app.Screenshot("en/gamepad")

	app.Press("id:devices-trigger")
	app.WaitFor("id:connection-screen", time.Second)
	app.Press("label:Connect to Gamepad2")
	app.WaitFor("id:connected", time.Second)
	app.Screenshot("en/connection-connected")

	app.Press("id:connection-back")
	app.WaitFor("id:home-connected", time.Second)
	app.Screenshot("en/connected-home")

	app.Press("id:settings-trigger")
	app.WaitFor("id:settings-screen", time.Second)
	app.Screenshot("en/settings")

	app.Press("id:settings-theme")
	app.WaitFor("id:theme-screen", time.Second)
	app.Screenshot("en/theme")
	app.Press("id:theme-light")
	app.Screenshot("en/theme-light")
	app.Press("id:theme-dark")
	app.Press("id:theme-back")
	app.WaitFor("id:settings-screen", time.Second)

	app.Press("id:settings-language")
	app.WaitFor("id:language-screen", time.Second)
	app.Screenshot("en/language")

	app.Press("id:language-es")
	app.WaitFor("id:language-title", time.Second)
	if title := app.Find("id:language-title").Text; title != "Idioma" {
		t.Fatalf("language title = %q after switching language, want Idioma", title)
	}
	app.Screenshot("es/language")

	app.Press("id:language-back")
	app.WaitFor("id:settings-screen", time.Second)
	app.Screenshot("es/settings")

	app.Press("id:devices-trigger")
	app.WaitFor("id:connection-screen", time.Second)
	app.Screenshot("es/connection")

	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-screen", time.Second)
	app.Screenshot("es/gamepad")
}

// TestScreenshotNarrow saves the connection screen at a phone-sized window.
func TestScreenshotNarrow(t *testing.T) {
	service := &fakeDeviceService{devices: []services.Device{
		{Identifier: "Gamepad2", Address: "AA:BB:CC:DD:EE:FF", RSSI: -55, Protocol: services.ProtocolKeyLinker},
		{Identifier: "Unknown Pad", Address: "11:22:33:44:55:66", RSSI: -72},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:sidebar-devices-label", time.Second)
	app.Resize(390, 844)
	app.WaitForGone("id:sidebar-devices-label", time.Second)
	app.Screenshot("en/connection-narrow")
}

// TestScreenshotGamepadConnected saves the feature grid wide and narrow.
func TestScreenshotGamepadConnected(t *testing.T) {
	service := &fakeDeviceService{devices: []services.Device{
		{Identifier: "Gamepad2", Address: "AA:BB:CC:DD:EE:FF", RSSI: -55, Protocol: services.ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("text:Gamepad2", time.Second)
	app.Press("label:Connect to Gamepad2")
	app.WaitFor("id:connected", time.Second)

	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-capabilities", time.Second)
	app.Screenshot("en/gamepad-connected")

	app.Press("id:home-manage")
	app.WaitFor("id:controller-config-screen", time.Second)
	app.Screenshot("en/gamepad-configuration")
	app.Press("id:sidebar-gopad")
	app.WaitFor("id:gamepad-capabilities", time.Second)

	app.Resize(700, 760)
	app.WaitFor("id:gamepad-capabilities", time.Second)
	app.Screenshot("en/gamepad-connected-medium")

	app.Resize(390, 844)
	app.WaitFor("id:gamepad-capabilities", time.Second)
	app.Screenshot("en/gamepad-connected-narrow")
}

// TestScreenshotBluetoothOff saves the connection screen with Bluetooth off.
func TestScreenshotBluetoothOff(t *testing.T) {
	service := &fakeDeviceService{scanErr: services.ErrBluetoothDisabled}

	app := startApp(t, service, "en")
	app.WaitFor("id:connect-notice-title", time.Second)
	app.Screenshot("en/connection-bluetooth-off")

	app.Press("id:gamepad-trigger")
	app.WaitFor("id:home-bluetooth-off", time.Second)
	app.Screenshot("en/gamepad-bluetooth-off")
}

// TestScreenshotHomeBluetoothOff saves the dashboard with Bluetooth disabled.
func TestScreenshotHomeBluetoothOff(t *testing.T) {
	service := &fakeDeviceService{scanErr: services.ErrBluetoothDisabled}

	app := startApp(t, service, "en")
	app.WaitFor("id:connect-notice-title", time.Second)
	app.Press("id:connection-back")
	app.WaitForGone("id:connection-screen", time.Second)
	app.WaitFor("id:home-bluetooth-off", time.Second)
	app.Screenshot("en/home-bluetooth-off")
}
