package ui

import (
	"context"
	"errors"
	"fmt"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/operaodev/gopad/internal/controller"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeDeviceService answers the app without touching Bluetooth.
type fakeDeviceService struct {
	mu                   sync.Mutex
	devices              []Device
	scanErr              error
	connectErrs          map[string]error
	protocolCaps         ControllerCapabilities
	protocolErr          error
	protocolFirmware     FirmwareStatus
	protocolFirmwareErr  error
	protocolFirmwareGate <-chan struct{}
	protocolConfig       *ControllerConfig
	lastSession          *fakeProtocolSession
	onDevicesChanged     func([]Device)
	onConnected          func(Device)
	onDisconnected       func(Device)
	onBluetooth          func(bool)
	lastConnect          string
	connected            *Device
}

func (f *fakeDeviceService) SetOnDevicesChanged(fn func([]Device)) {
	f.mu.Lock()
	f.onDevicesChanged = fn
	f.mu.Unlock()
}

func (f *fakeDeviceService) SetOnConnected(fn func(Device)) {
	f.mu.Lock()
	f.onConnected = fn
	f.mu.Unlock()
}

func (f *fakeDeviceService) SetOnDisconnected(fn func(Device)) {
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
	devices := append([]Device(nil), f.devices...)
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

func (f *fakeDeviceService) Devices() []Device {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Device(nil), f.devices...)
}

func (f *fakeDeviceService) Connect(address string) error {
	f.mu.Lock()
	f.lastConnect = address
	err := f.connectErrs[address]
	var device *Device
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
		return fmt.Errorf("%w: %s", ErrDeviceNotFound, address)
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

func (f *fakeDeviceService) OpenSession(context.Context) (controller.Session, error) {
	f.mu.Lock()
	caps := f.protocolCaps
	err := f.protocolErr
	firmware := f.protocolFirmware
	firmwareErr := f.protocolFirmwareErr
	firmwareGate := f.protocolFirmwareGate
	config := f.protocolConfig
	f.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if caps.VID == "" {
		caps = defaultControllerCapabilities()
	}
	if firmware.LatestVersion == "" {
		firmware = defaultFirmwareStatus()
	}
	if config == nil {
		config = defaultControllerConfig()
	}
	session := &fakeProtocolSession{
		capabilities: caps,
		firmware:     firmware,
		firmwareErr:  firmwareErr,
		firmwareGate: firmwareGate,
		config:       config,
	}
	f.mu.Lock()
	f.lastSession = session
	f.mu.Unlock()
	return session, nil
}

func (f *fakeDeviceService) configReads() int {
	f.mu.Lock()
	session := f.lastSession
	f.mu.Unlock()
	if session == nil {
		return 0
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	return session.configReads
}

// ControllerConfig is a test-only aggregate that mirrors the old grouped
// config shape so assertions can inspect the section a save touched.
type ControllerConfig struct {
	Buttons   *ButtonMapping
	Sticks    *Joysticks
	Triggers  *Triggers
	Vibration *Vibration
	Turbo     *TurboMapping
	Lights    []Lighting
	Macros    []MacroSlot
}

func valuesFromTestConfig(config *ControllerConfig) []Value {
	if config == nil {
		return nil
	}
	values := make([]Value, 0, 7)
	if config.Buttons != nil {
		values = append(values, config.Buttons.Clone())
	}
	if config.Sticks != nil {
		values = append(values, config.Sticks.Clone())
	}
	if config.Triggers != nil {
		values = append(values, config.Triggers.Clone())
	}
	if config.Vibration != nil {
		values = append(values, config.Vibration.Clone())
	}
	if config.Turbo != nil {
		values = append(values, config.Turbo.Clone())
	}
	if len(config.Lights) > 0 {
		values = append(values, (&LightingZones{Entries: append([]Lighting(nil), config.Lights...)}).Clone())
	}
	if len(config.Macros) > 0 {
		entries := make([]MacroSlot, len(config.Macros))
		for i, entry := range config.Macros {
			entries[i] = *entry.Clone().(*MacroSlot)
		}
		values = append(values, &Macros{Entries: entries})
	}
	return values
}

func testConfigFromValues(values []Value) ControllerConfig {
	var config ControllerConfig
	for _, value := range values {
		switch typed := value.(type) {
		case *ButtonMapping:
			config.Buttons = typed
		case *Joysticks:
			config.Sticks = typed
		case *Triggers:
			config.Triggers = typed
		case *Vibration:
			config.Vibration = typed
		case *TurboMapping:
			config.Turbo = typed
		case *LightingZones:
			config.Lights = append([]Lighting(nil), typed.Entries...)
		case *MacroSlot:
			config.Macros = append(config.Macros, *typed)
		case *Macros:
			config.Macros = append(config.Macros, typed.Entries...)
		}
	}
	return config
}

func (f *fakeDeviceService) appliedConfigs() []ControllerConfig {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.lastSession == nil {
		return nil
	}
	f.lastSession.mu.Lock()
	defer f.lastSession.mu.Unlock()
	out := make([]ControllerConfig, 0, len(f.lastSession.applied))
	for _, value := range f.lastSession.applied {
		out = append(out, testConfigFromValues([]Value{value}))
	}
	return out
}

func (f *fakeDeviceService) Close() error { return nil }

// fakeProtocolSession answers the protocol API without a controller.
type fakeProtocolSession struct {
	mu           sync.Mutex
	capabilities ControllerCapabilities
	firmware     FirmwareStatus
	firmwareErr  error
	firmwareGate <-chan struct{}
	config       *ControllerConfig
	configReads  int
	applied      []Value
	closed       bool
}

func (s *fakeProtocolSession) Capabilities(context.Context) (*ControllerCapabilities, error) {
	caps := s.capabilities
	return &caps, nil
}

func (s *fakeProtocolSession) FirmwareStatus(ctx context.Context) (*FirmwareStatus, error) {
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

func (s *fakeProtocolSession) Info(context.Context) (ControllerInfo, error) {
	return ControllerInfo{
		VID:     s.capabilities.VID,
		PID:     s.capabilities.PID,
		Model:   s.capabilities.Model,
		Version: s.capabilities.Version,
		Sensor:  s.capabilities.Gyroscope,
	}, nil
}

func (s *fakeProtocolSession) ReadSections(context.Context, []controller.SectionID) ([]Value, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.configReads++
	if s.config != nil {
		return valuesFromTestConfig(s.config), nil
	}
	return valuesFromTestConfig(defaultControllerConfig()), nil
}

func (s *fakeProtocolSession) Write(_ context.Context, value Value) error {
	s.mu.Lock()
	s.applied = append(s.applied, value.Clone())
	s.mu.Unlock()
	return nil
}

func (s *fakeProtocolSession) Close() error {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	return nil
}

func defaultControllerCapabilities() ControllerCapabilities {
	return ControllerCapabilities{
		VID:           "1006",
		PID:           "2013",
		Model:         6,
		Version:       "1.13",
		JoystickLeft:  true,
		JoystickRight: true,
		Joystick3D:    true,
		TriggerLeft:   true,
		TriggerRight:  true,
		Buttons:       []Button{ButtonA, ButtonB, ButtonX, ButtonY, ButtonL1},
		ChangeKey:     true,
		MotorCount:    4,
		MacroSlots:    6,
		MacroSlotIDs:  []int{0, 1, 2, 3, 4, 5},
		MacroNames:    []string{"M1", "M2", "M3", "M4", "M5", "M6"},
		MacroInfos: []MacroSlotInfo{
			{ID: 0, Name: "M1", Button: ButtonA, Writable: true},
			{ID: 1, Name: "M2", Button: ButtonB, Writable: true},
			{ID: 2, Name: "M3", Button: ButtonX, Writable: true},
			{ID: 3, Name: "M4", Button: ButtonY, Writable: true},
			{ID: 4, Name: "M5"},
			{ID: 5, Name: "M6"},
		},
		LightZones: 1,
		Turbo:      true,
		TurboKeys:  []Button{ButtonA, ButtonB},
		Gyroscope:  true,
	}
}

func defaultFirmwareStatus() FirmwareStatus {
	return FirmwareStatus{LatestVersion: "1.05", Updated: true}
}

func defaultControllerConfig() *ControllerConfig {
	physical := []Button{
		ButtonA, ButtonB, ButtonX, ButtonY,
		ButtonL1, ButtonR1, ButtonL2, ButtonR2,
		ButtonMinus, ButtonPlus, ButtonL3, ButtonR3,
		ButtonUp, ButtonDown, ButtonLeft, ButtonRight,
	}
	entries := make([]ButtonMappingEntry, len(physical))
	for i, key := range physical {
		entries[i] = ButtonMappingEntry{Input: key, Output: key}
	}
	motors := Vibration{
		Motors: []Motor{
			{Percent: 180.0 / 255.0},
			{Percent: 180.0 / 255.0},
			{Percent: 120.0 / 255.0},
			{Percent: 120.0 / 255.0},
		},
		ShutdownAfter: 5 * time.Minute,
	}
	macro := Macro{
		Loop:   true,
		Repeat: 100 * time.Millisecond,
		Steps: []MacroStep{
			{Duration: 20 * time.Millisecond, Pause: 20 * time.Millisecond, Buttons: []Button{ButtonA}},
			{Duration: 50 * time.Millisecond, Pause: 30 * time.Millisecond, Buttons: []Button{ButtonB}},
		},
	}
	return &ControllerConfig{
		Buttons: &ButtonMapping{Entries: entries},
		Sticks: &Joysticks{
			Left:  JoystickSide{Center: 15, Range: 15, Curve: AnalogCurve{85, 85, 170, 170}},
			Right: JoystickSide{Center: 15, Range: 15, Curve: AnalogCurve{85, 85, 170, 170}},
		},
		Triggers: &Triggers{
			Left:  TriggerSide{Center: 1, Range: 1, Curve: AnalogCurve{142, 142, 220, 157}},
			Right: TriggerSide{Center: 1, Range: 1, Curve: AnalogCurve{142, 142, 220, 157}},
		},
		Vibration: &motors,
		Turbo: &TurboMapping{
			Speed: TurboSpeedQuick,
			Entries: []TurboMappingEntry{
				{Button: ButtonA, Mode: TurboModeManual},
				{Button: ButtonB, Mode: TurboModeAuto},
				{Button: ButtonX, Mode: TurboModeOff},
				{Button: ButtonL1, Mode: TurboModeOff},
			},
		},
		Lights: []Lighting{
			{Color: RGB{R: 52, G: 120, B: 255}, Brightness: 200, Speed: 12},
			{Color: RGB{R: 255, G: 54, B: 54}, Brightness: 120},
		},
		Macros: []MacroSlot{{Slot: 0, Button: ButtonA, Macro: macro}},
	}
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
	return ErrConnectCanceled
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
		cx.SetTheme(Theme())
		return newAppModel(cx, service).view()
	}, options...)
}

func TestDevicesPanelOpensAtStartup(t *testing.T) {
	service := &fakeDeviceService{devices: []Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:connection-screen", time.Second)
	app.Find("id:devices-trigger")
	app.WaitFor("text:Connect and disconnect the controller only from GoPad", time.Second)
	app.WaitFor("text:KeyLinker Pad", time.Second)
	if title := app.Find("id:connection-page").Props.Label; title != "Connection" {
		t.Fatalf("connection title = %q, want Connection", title)
	}
}

func TestDevicesPanelClosesAndReopens(t *testing.T) {
	service := &fakeDeviceService{devices: []Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:connection-screen", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitForGone("id:connection-screen", time.Second)
	app.Press("id:devices-trigger")
	app.WaitFor("id:connection-screen", time.Second)
}

func TestMainSectionsHideBackButton(t *testing.T) {
	app := startApp(t, connectedFakeService(), "en")
	app.WaitFor("id:connection-screen", time.Second)
	if app.Exists("label:Back") {
		t.Fatal("Connection is a main section and shows a back button")
	}

	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-options", time.Second)
	if app.Exists("label:Back") {
		t.Fatal("Gamepad is a main section and shows a back button")
	}
	app.Press("id:gamepad-information")
	app.WaitFor("id:gamepad-information-screen", time.Second)
	app.Find("label:Back")
	app.Back()
	app.WaitFor("id:gamepad-options", time.Second)

	app.Press("id:settings-trigger")
	app.WaitFor("id:settings-screen", time.Second)
	if app.Exists("label:Back") {
		t.Fatal("Settings is a main section and shows a back button")
	}
	app.Press("id:settings-language")
	app.WaitFor("id:language-screen", time.Second)
	app.Find("label:Back")

	// Account is disabled for the first release.
	// app.Press("id:account-trigger")
	// app.WaitFor("id:account-screen", time.Second)
	// if app.Exists("label:Back") {
	// 	t.Fatal("Account is a main section and shows a back button")
	// }
}

func TestControllerPreviewKeepsPadding(t *testing.T) {
	app := startApp(t, connectedFakeService(), "en")
	openGamepadScreen(t, app)
	app.WaitFor("id:controller-preview", time.Second)

	for _, size := range [][2]int{{980, 760}, {390, 844}} {
		app.Resize(core.Points(size[0]), core.Points(size[1]))
		app.WaitFor("id:controller-preview", time.Second)
		stage := app.Find("id:controller-preview-stage").Bounds()
		canvas := app.Find("id:controller-preview").Bounds()
		left := canvas.Origin.X - stage.Origin.X
		top := canvas.Origin.Y - stage.Origin.Y
		right := stage.Origin.X + stage.Size.Width - (canvas.Origin.X + canvas.Size.Width)
		bottom := stage.Origin.Y + stage.Size.Height - (canvas.Origin.Y + canvas.Size.Height)
		if left < 8 || top < 8 || right < 8 || bottom < 8 {
			t.Fatalf("preview padding at %dx%d = %.0f/%.0f/%.0f/%.0f, want at least 8 on every side", size[0], size[1], left, top, right, bottom)
		}
	}
}

func TestNavHeaderBackButtonPopsPage(t *testing.T) {
	app := startApp(t, connectedFakeService(), "en")
	openGamepadScreen(t, app)

	app.Press("id:gamepad-information")
	app.WaitFor("id:gamepad-information-screen", time.Second)
	app.Press("label:Back")
	app.WaitFor("id:gamepad-options", time.Second)
	app.WaitForGone("id:gamepad-information-screen", time.Second)
	if got := app.Find("id:gamepad-page").Props.Label; got != "Gamepad" {
		t.Fatalf("page title after header back = %q, want Gamepad", got)
	}

	app.Press("id:gamepad-configure-mapping")
	app.WaitFor("id:controller-config-screen", time.Second)
	app.Press("label:Back")
	app.WaitFor("id:gamepad-options", time.Second)
	app.WaitForGone("id:controller-config-screen", time.Second)
	app.Find("id:tab-sidebar")
	app.Find("id:gamepad-trigger")
}

func TestConfigurationOptionSwitchReplacesPage(t *testing.T) {
	app := startApp(t, connectedFakeService(), "en")
	openGamepadScreen(t, app)

	app.Press("id:gamepad-configure-mapping")
	app.WaitFor("id:controller-config-screen", time.Second)
	app.Press("id:config-buttons-trigger")
	app.WaitFor("id:config-buttons-editor", time.Second)
	// Special sections are in a separate configuration group.
	app.Back()
	app.WaitFor("id:gamepad-options", time.Second)
	app.Press("id:gamepad-configure-turbo")
	app.WaitFor("id:controller-config-screen", time.Second)
	app.WaitFor("id:config-turbo-editor", time.Second)

	app.Back()
	app.WaitFor("id:gamepad-options", time.Second)
	app.WaitForGone("id:controller-config-screen", time.Second)
	if got := app.Find("id:gamepad-page").Props.Label; got != "Gamepad" {
		t.Fatalf("page title after configuration back = %q, want Gamepad", got)
	}
}

func TestGamepadSectionShowsNoController(t *testing.T) {
	service := &fakeDeviceService{devices: []Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: ProtocolKeyLinker},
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
	service := &fakeDeviceService{scanErr: ErrBluetoothDisabled}

	app := startApp(t, service, "en")
	app.WaitFor("id:connect-notice-title", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitFor("id:home-bluetooth-off", time.Second)
	if title := app.Find("id:home-bluetooth-off-title").Text; !strings.Contains(strings.ToLower(title), "bluetooth") {
		t.Fatalf("gamepad Bluetooth title = %q, want Bluetooth", title)
	}
}

func TestGamepadSectionShowsCapabilities(t *testing.T) {
	service := &fakeDeviceService{devices: []Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)

	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-options", time.Second)
	app.Press("id:gamepad-information")
	app.WaitFor("id:gamepad-information-screen", time.Second)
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

func TestGamepadDisconnectOption(t *testing.T) {
	app := startApp(t, connectedFakeService(), "en")
	openGamepadScreen(t, app)
	app.WaitFor("id:gamepad-options", time.Second)
	app.Press("id:gamepad-disconnect")
	app.WaitForGone("id:gamepad-options", time.Second)
	app.WaitFor("id:home-disconnected-title", time.Second)
}

func TestOpeningGamepadPrefetchesConfiguration(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openGamepadScreen(t, app)

	app.WaitUntil(time.Second, func() bool { return service.configReads() == 1 })
	if got := service.configReads(); got != 1 {
		t.Fatalf("configuration reads = %d, want 1", got)
	}

	app.Press("id:gamepad-configure-mapping")
	app.WaitFor("id:config-sticks-editor", time.Second)
	if got := service.configReads(); got != 1 {
		t.Fatalf("configuration reads after opening settings = %d, want 1", got)
	}
}

func TestGamepadInformationSavesBrandModelAndOpensManual(t *testing.T) {
	app := startApp(t, connectedFakeService(), "en")
	openGamepadScreen(t, app)

	app.Press("id:gamepad-information")
	app.WaitFor("id:gamepad-information-screen", time.Second)
	if app.Exists("id:gamepad-info-address") {
		t.Fatal("the information screen still shows the Bluetooth address")
	}
	app.Type("id:gamepad-info-brand", "Machenike")
	app.Type("id:gamepad-info-model", "G6")
	app.Press("id:gamepad-info-save")
	app.WaitFor("id:gamepad-info-edit", time.Second)

	app.Press("id:gamepad-info-manual")
	wantURL := "https://manuals.plus/deep-search?query=Machenike+G6&manuals_search_submitted=1"
	if len(app.OpenedURLs) != 1 || app.OpenedURLs[0] != wantURL {
		t.Fatalf("opened URLs = %v, want %q", app.OpenedURLs, wantURL)
	}

	app.Back()
	app.WaitFor("id:gamepad-options", time.Second)
	app.Press("id:gamepad-information")
	app.WaitFor("id:gamepad-information-screen", time.Second)
	if got := app.Find("id:gamepad-info-brand").Text; got != "Machenike" {
		t.Fatalf("brand = %q, want Machenike", got)
	}
	if got := app.Find("id:gamepad-info-model").Text; got != "G6" {
		t.Fatalf("model = %q, want G6", got)
	}
	app.Find("id:gamepad-info-edit")

	app.Press("id:gamepad-info-edit")
	app.Clear("id:gamepad-info-model")
	app.Type("id:gamepad-info-model", "G6 Pro")
	app.Press("id:gamepad-info-save")
	app.WaitFor("id:gamepad-info-edit", time.Second)
	app.Back()
	app.WaitFor("id:gamepad-options", time.Second)
	app.Press("id:gamepad-information")
	app.WaitFor("id:gamepad-information-screen", time.Second)
	if got := app.Find("id:gamepad-info-model").Text; got != "G6 Pro" {
		t.Fatalf("model after update = %q, want G6 Pro", got)
	}
}

func TestGamepadInformationIncludesCharacteristics(t *testing.T) {
	app := startApp(t, connectedFakeService(), "en")
	openGamepadScreen(t, app)

	if app.Exists("id:gamepad-guide-characteristics") {
		t.Fatal("characteristics should be integrated into information")
	}
	app.Press("id:gamepad-information")
	app.WaitFor("id:gamepad-information-screen", time.Second)
	app.WaitFor("id:gamepad-capabilities", time.Second)
	app.Find("id:gamepad-info-brand")
	app.Find("id:gamepad-info-manual")
	app.Press("id:gamepad-info-manual")
	app.WaitFor("text:Fill in the brand and model to open the manual.", time.Second)
}

func TestGamepadManualNeedsBrandAndModel(t *testing.T) {
	app := startApp(t, connectedFakeService(), "en")
	openGamepadScreen(t, app)

	app.Press("id:gamepad-information")
	app.WaitFor("id:gamepad-information-screen", time.Second)
	app.Press("id:gamepad-info-manual")
	app.WaitFor("text:Fill in the brand and model to open the manual.", time.Second)
	if len(app.OpenedURLs) != 0 {
		t.Fatalf("opened URLs = %v, want none", app.OpenedURLs)
	}
}

func TestConfigureControllerNavigation(t *testing.T) {
	service := &fakeDeviceService{devices: []Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-screen", time.Second)
	app.WaitFor("text:Button mapping", time.Second)
	app.WaitFor("id:gamepad-configure-macros", time.Second)
	app.Press("id:gamepad-configure-mapping")
	app.WaitFor("id:controller-config-screen", time.Second)

	if app.Exists("id:controller-config-sidebar") {
		t.Fatal("the configuration screen still shows a second sidebar")
	}
	app.Find("id:tab-sidebar")
	checkTabs := func(labels map[string]string, absent []string) {
		t.Helper()
		for name, want := range labels {
			if got := app.Find("id:sidebar-config-" + name + "-label").Text; got != want {
				t.Fatalf("%s tab label = %q, want %q", name, got, want)
			}
		}
		for _, name := range absent {
			if app.Exists("id:sidebar-config-" + name + "-label") {
				t.Fatalf("unexpected configuration tab %s", name)
			}
		}
	}
	checkTabs(map[string]string{
		"joysticks": "Joysticks",
		"triggers":  "Triggers",
		"buttons":   "Button mapping",
	}, []string{"lights", "vibration", "turbo", "macros"})

	for _, option := range []struct{ trigger, title string }{
		{"config-triggers-trigger", "Triggers"},
		{"config-buttons-trigger", "Button mapping"},
		{"config-joysticks-trigger", "Joysticks"},
	} {
		app.Press("id:" + option.trigger)
		if got := app.Find("id:configure-page").Props.Label; got != option.title {
			t.Fatalf("configuration title = %q, want %q", got, option.title)
		}
	}

	for _, option := range []struct{ id, title string }{
		{"gamepad-configure-lights", "Lights"},
		{"gamepad-configure-vibration", "Vibration"},
		{"gamepad-configure-turbo", "Turbo mode"},
		{"gamepad-configure-macros", "Macros"},
	} {
		app.Back()
		app.WaitFor("id:gamepad-options", time.Second)
		app.Press("id:" + option.id)
		app.WaitFor("id:controller-config-screen", time.Second)
		if got := app.Find("id:configure-page").Props.Label; got != option.title {
			t.Fatalf("configuration title = %q, want %q", got, option.title)
		}
		if app.Exists("id:controller-config-sidebar") {
			t.Fatalf("special function %s still shows a configuration sidebar", option.id)
		}
		if app.Exists("id:config-joysticks-trigger") {
			t.Fatalf("special function %s still shows Button mapping tabs", option.id)
		}
		app.Find("id:tab-sidebar")
	}

	app.Back()
	app.WaitFor("id:gamepad-screen", time.Second)
	app.WaitForGone("id:controller-config-screen", time.Second)
	app.Find("id:tab-sidebar")
	app.Find("id:gamepad-trigger")
}

func TestSpecialFunctionsOnlyOfferSupportedSections(t *testing.T) {
	service := connectedFakeService()
	caps := defaultControllerCapabilities()
	caps.LightZones = 1
	caps.MotorCount = 0
	caps.Turbo = false
	caps.TurboKeys = nil
	caps.MacroSlots = 0
	caps.MacroNames = nil
	caps.MacroSlotIDs = nil
	caps.MacroInfos = nil
	service.protocolCaps = caps

	app := startApp(t, service, "en")
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-options", time.Second)
	app.WaitFor("id:gamepad-configure-lights", time.Second)
	for _, id := range []string{
		"gamepad-configure-vibration",
		"gamepad-configure-turbo",
		"gamepad-configure-macros",
	} {
		if app.Exists("id:" + id) {
			t.Fatalf("unsupported option %s is visible", id)
		}
	}

	app.Press("id:gamepad-configure-lights")
	app.WaitFor("id:controller-config-screen", time.Second)
	app.WaitFor("id:config-lights-editor", time.Second)
	if app.Exists("id:controller-config-sidebar") {
		t.Fatal("special functions should not show the configuration sidebar")
	}
	for _, name := range []string{"lights", "vibration", "turbo", "macros"} {
		if app.Exists("id:sidebar-config-" + name + "-label") {
			t.Fatalf("unexpected sidebar section %s", name)
		}
	}
}

func TestGamepadRendersCharacteristicsBeforeFirmware(t *testing.T) {
	firmwareGate := make(chan struct{})
	service := &fakeDeviceService{
		devices: []Device{
			{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: ProtocolKeyLinker},
		},
		protocolFirmwareGate: firmwareGate,
	}

	app := startApp(t, service, "en")
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-options", time.Second)
	app.Press("id:gamepad-information")
	app.WaitFor("id:gamepad-information-screen", time.Second)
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

func connectedFakeService() *fakeDeviceService {
	return &fakeDeviceService{devices: []Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: ProtocolKeyLinker},
	}}
}

func openControllerConfiguration(t *testing.T, app *nsgotest.App) {
	t.Helper()
	openControllerConfigurationGroup(t, app, "gamepad-configure-mapping")
}

func openControllerConfigurationGroup(t *testing.T, app *nsgotest.App, option string) {
	t.Helper()
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-options", time.Second)
	app.Press("id:" + option)
	app.WaitFor("id:controller-config-screen", time.Second)
}

func switchToControllerConfiguration(t *testing.T, app *nsgotest.App, option string) {
	t.Helper()
	app.Back()
	app.WaitFor("id:gamepad-options", time.Second)
	app.Press("id:" + option)
	app.WaitFor("id:controller-config-screen", time.Second)
}

func TestMobileKeepsMainNavAndShowsMappingSubnav(t *testing.T) {
	app := startApp(t, connectedFakeService(), "en")
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Resize(390, 844)
	app.WaitFor("id:tab-bar", time.Second)
	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-options", time.Second)
	app.Press("id:gamepad-configure-mapping")
	app.WaitFor("id:config-sticks-editor", time.Second)

	app.Find("id:tab-bar")
	app.Find("id:controller-config-subnav")
	if app.Exists("id:controller-config-tabs") {
		t.Fatal("the phone layout still shows the top mapping tabs")
	}
	subnav := app.Find("id:controller-config-subnav").Bounds()
	tabbar := app.Find("id:tab-bar").Bounds()
	if bottom := subnav.Origin.Y + subnav.Size.Height; bottom > tabbar.Origin.Y+1 {
		t.Fatalf("sub-nav bottom = %.0f, want above the main tab bar top %.0f", bottom, tabbar.Origin.Y)
	}

	app.Press("id:config-buttons-trigger")
	app.WaitFor("id:config-buttons-editor", time.Second)
	app.Find("id:tab-bar")
	app.Find("id:controller-config-subnav")
	if got := app.Find("id:configure-page").Props.Label; got != "Button mapping" {
		t.Fatalf("mapping sub-nav title = %q, want Button mapping", got)
	}

	app.Back()
	app.WaitFor("id:gamepad-options", time.Second)
	app.Press("id:gamepad-configure-lights")
	app.WaitFor("id:config-lights-editor", time.Second)
	app.Find("id:tab-bar")
	if app.Exists("id:controller-config-subnav") {
		t.Fatal("special functions should not show the mapping sub-nav")
	}

	app.Resize(980, 760)
	app.WaitFor("id:tab-sidebar", time.Second)
	if app.Exists("id:controller-config-subnav") {
		t.Fatal("the phone sub-nav stayed visible on desktop")
	}
}

func TestConfigurationEditorsRender(t *testing.T) {
	app := startApp(t, connectedFakeService(), "en")
	openControllerConfiguration(t, app)

	app.WaitFor("id:config-sticks-editor", time.Second)
	app.Press("id:config-buttons-trigger")
	app.WaitFor("id:config-buttons-editor", time.Second)
	app.Press("id:config-triggers-trigger")
	app.WaitFor("id:config-triggers-editor", time.Second)
	app.Find("id:config-footer")

	switchToControllerConfiguration(t, app, "gamepad-configure-lights")
	app.WaitFor("id:config-lights-editor", time.Second)
	if app.Exists("id:controller-config-sidebar") {
		t.Fatal("lights should not show the configuration sidebar")
	}
	app.Find("id:config-footer")

	switchToControllerConfiguration(t, app, "gamepad-configure-vibration")
	app.WaitFor("id:config-vibration-editor", time.Second)
	if app.Exists("id:controller-config-sidebar") {
		t.Fatal("vibration should not show the configuration sidebar")
	}
	switchToControllerConfiguration(t, app, "gamepad-configure-turbo")
	app.WaitFor("id:config-turbo-editor", time.Second)
	if app.Exists("id:controller-config-sidebar") {
		t.Fatal("turbo should not show the configuration sidebar")
	}
	switchToControllerConfiguration(t, app, "gamepad-configure-macros")
	app.WaitFor("id:config-macros-editor", time.Second)
	if app.Exists("id:controller-config-sidebar") {
		t.Fatal("macros should not show the configuration sidebar")
	}
	app.Find("id:config-footer")
}

func TestButtonRemapSavesOnlyButtons(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfiguration(t, app)
	app.WaitFor("id:config-sticks-editor", time.Second)

	app.Press("id:config-buttons-trigger")
	app.WaitFor("id:config-buttons-editor", time.Second)
	app.Press("id:config-source-0")
	app.WaitFor("id:config-button-capture", time.Second)
	app.Press("id:config-button-capture-list")
	app.WaitFor("id:config-button-capture-gamepad-2", time.Second)
	if app.Exists("text:Keyboard") {
		t.Fatal("the button palette still offers keyboard outputs")
	}
	if app.Exists("id:config-button-capture-gamepad-18") || app.Exists("id:config-button-capture-gamepad-19") {
		t.Fatal("the button palette still offers joystick axes as outputs")
	}
	app.Press("id:config-button-capture-gamepad-2")
	app.WaitForGone("id:config-button-capture", time.Second)
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 {
		t.Fatalf("applied configs = %d, want 1", len(applied))
	}
	if applied[0].Buttons == nil || applied[0].Buttons.Entries[0].Output != ButtonB {
		t.Fatalf("saved output = %#v, want B", applied[0].Buttons)
	}
	if applied[0].Sticks != nil || applied[0].Vibration != nil || applied[0].Macros != nil {
		t.Fatal("button save wrote unrelated sections")
	}
}

func TestButtonRemapCapturesControllerPress(t *testing.T) {
	service := connectedFakeService()
	app := startAppWith(t, service, "en",
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Gamepads: true}),
		nsgotest.ManualFrames(),
	)
	app.ConnectGamepad(0, "KeyLinker Pad")
	openControllerConfiguration(t, app)
	app.WaitFor("id:config-sticks-editor", time.Second)

	app.Press("id:config-buttons-trigger")
	app.WaitFor("id:config-buttons-editor", time.Second)
	app.Press("id:config-source-0")
	app.WaitFor("id:config-button-capture", time.Second)
	app.SetGamepadButton(0, gamepad.ButtonWest, 1)
	app.Advance(16 * time.Millisecond)
	app.Advance(16 * time.Millisecond)
	app.WaitForGone("id:config-button-capture", time.Second)
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || applied[0].Buttons == nil {
		t.Fatalf("applied configs = %#v, want one button save", applied)
	}
	if got := applied[0].Buttons.Entries[0].Output; got != ButtonX {
		t.Fatalf("captured output = %v, want X", got)
	}
}

func TestConfigurationResetDiscardsChanges(t *testing.T) {
	app := startApp(t, connectedFakeService(), "en")
	openControllerConfiguration(t, app)
	app.WaitFor("id:config-sticks-editor", time.Second)

	app.Press("id:config-buttons-trigger")
	app.WaitFor("id:config-buttons-editor", time.Second)
	app.Press("id:config-source-0")
	app.WaitFor("id:config-button-capture", time.Second)
	app.Press("id:config-button-capture-list")
	app.WaitFor("id:config-button-capture-gamepad-2", time.Second)
	app.Press("id:config-button-capture-gamepad-2")
	app.WaitFor("text:Unsaved changes", time.Second)
	app.Press("id:config-reset")
	app.WaitForGone("text:Unsaved changes", time.Second)
	if app.Exists("text:Saved") {
		t.Fatal("reset saved the discarded change")
	}
}

func TestConfigurationSectionsSaveOnlyTheirSection(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfiguration(t, app)
	app.WaitFor("id:config-sticks-editor", time.Second)

	app.Press("id:config-swap-sticks")
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	app.Press("id:config-triggers-trigger")
	app.WaitFor("id:config-triggers-editor", time.Second)
	app.Press("id:config-swap-triggers")
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	switchToControllerConfiguration(t, app, "gamepad-configure-vibration")
	app.WaitFor("id:config-vibration-editor", time.Second)
	finger := app.Touch("id:config-vibration-left-thumb", core.Point{X: 5, Y: 5})
	finger.Move(core.Point{X: 25, Y: 5})
	finger.Lift()
	app.WaitFor("text:Unsaved changes", time.Second)
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	switchToControllerConfiguration(t, app, "gamepad-configure-turbo")
	app.WaitFor("id:config-turbo-editor", time.Second)
	app.Press("id:config-turbo-key-1")
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	switchToControllerConfiguration(t, app, "gamepad-configure-lights")
	app.WaitFor("id:config-lights-editor", time.Second)
	app.Press("id:config-light-preset-Green")
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 5 {
		t.Fatalf("applied configs = %d, want 5", len(applied))
	}
	if applied[0].Sticks == nil || !applied[0].Sticks.Exchange {
		t.Fatalf("stick save = %#v, want exchange", applied[0].Sticks)
	}
	if applied[1].Triggers == nil || !applied[1].Triggers.Exchange {
		t.Fatalf("trigger save = %#v, want exchange", applied[1].Triggers)
	}
	if applied[2].Vibration == nil {
		t.Fatal("vibration save did not include motors")
	}
	if applied[3].Turbo == nil || TurboModeOf(applied[3].Turbo.Entries, ButtonA) != TurboModeAuto {
		t.Fatalf("turbo save = %#v, want automatic A", applied[3].Turbo)
	}
	if len(applied[4].Lights) != 2 || applied[4].Lights[0].Color.G != 210 {
		t.Fatalf("light save = %#v, want the green preset", applied[4].Lights)
	}
	for i, cfg := range applied {
		sections := 0
		if cfg.Buttons != nil {
			sections++
		}
		if cfg.Sticks != nil {
			sections++
		}
		if cfg.Triggers != nil {
			sections++
		}
		if cfg.Vibration != nil {
			sections++
		}
		if cfg.Turbo != nil {
			sections++
		}
		if len(cfg.Lights) > 0 {
			sections++
		}
		if len(cfg.Macros) > 0 {
			sections++
		}
		if sections != 1 {
			t.Fatalf("save %d wrote %d sections", i, sections)
		}
	}
}

func TestTurboEditorUsesIconsWithoutGlobalKeys(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-turbo")
	app.WaitFor("id:config-turbo-editor", time.Second)
	if app.Exists("id:config-turbo-global-0") {
		t.Fatal("the turbo editor still shows global keys")
	}
	if got := app.Find("id:config-turbo-key-1").Props.Label; got != "A: Manual" {
		t.Fatalf("turbo key label = %q, want A: Manual", got)
	}
	app.Press("id:config-turbo-key-1")
	app.WaitFor("text:Unsaved changes", time.Second)
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || applied[0].Turbo == nil {
		t.Fatalf("applied configs = %#v, want one turbo save", applied)
	}
	if got := TurboModeOf(applied[0].Turbo.Entries, ButtonA); got != TurboModeAuto {
		t.Fatalf("turbo A mode = %v, want automatic", got)
	}
	if got := applied[0].Turbo.Speed; got != TurboSpeedQuick {
		t.Fatalf("turbo speed = %v, want %v", got, TurboSpeedQuick)
	}
}

func TestLightsSingleZoneHidesZonePicker(t *testing.T) {
	service := connectedFakeService()
	config := defaultControllerConfig()
	config.Lights = config.Lights[:1]
	service.protocolConfig = config

	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-lights")
	app.WaitFor("id:config-lights-editor", time.Second)

	if app.Exists("id:config-light-zone-0") {
		t.Fatal("a single lighting zone still shows a zone picker")
	}
	if app.Exists("id:config-light-apply-all") {
		t.Fatal("a single lighting zone still offers apply to all zones")
	}
	app.Find("id:config-light-sv")
	app.Find("id:config-light-hue")
}

func TestLightColorAreaChangesRGB(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-lights")
	app.WaitFor("id:config-lights-editor", time.Second)

	app.DragAt("id:config-light-sv", core.Point{X: 30, Y: 30})
	app.WaitFor("text:Unsaved changes", time.Second)
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || len(applied[0].Lights) == 0 {
		t.Fatalf("applied configs = %#v, want one lighting save", applied)
	}
	light := applied[0].Lights[0]
	if light.Color.R == 52 && light.Color.G == 120 && light.Color.B == 255 {
		t.Fatalf("color area press left the color unchanged: %d, %d, %d", light.Color.R, light.Color.G, light.Color.B)
	}
}

func TestLightColorAreaDragChangesRGB(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-lights")
	app.WaitFor("id:config-lights-editor", time.Second)

	app.Drag("id:config-light-sv", core.Point{X: -60, Y: -60}, core.Point{X: 60, Y: 60})
	app.WaitFor("text:Unsaved changes", time.Second)
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || len(applied[0].Lights) == 0 {
		t.Fatalf("applied configs = %#v, want one lighting save", applied)
	}
	light := applied[0].Lights[0]
	if light.Color.R == 52 && light.Color.G == 120 && light.Color.B == 255 {
		t.Fatalf("color area drag left the color unchanged: %d, %d, %d", light.Color.R, light.Color.G, light.Color.B)
	}
}

func TestLightHueChangesRGB(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-lights")
	app.WaitFor("id:config-lights-editor", time.Second)

	app.Drag("id:config-light-hue", core.Point{X: -40, Y: 0}, core.Point{X: 40, Y: 0})
	app.WaitFor("text:Unsaved changes", time.Second)
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || len(applied[0].Lights) == 0 {
		t.Fatalf("applied configs = %#v, want one lighting save", applied)
	}
	light := applied[0].Lights[0]
	if light.Color.R == 52 && light.Color.G == 120 && light.Color.B == 255 {
		t.Fatalf("hue drag left the color unchanged: %d, %d, %d", light.Color.R, light.Color.G, light.Color.B)
	}
}

func TestStickTrackingShowsLivePosition(t *testing.T) {
	app := startAppWith(t, connectedFakeService(), "en",
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Gamepads: true}),
		nsgotest.ManualFrames(),
	)
	app.ConnectGamepad(0, "KeyLinker Pad")
	app.SetGamepadAxis(0, gamepad.AxisLeftX, 0.75)
	app.SetGamepadAxis(0, gamepad.AxisLeftY, -0.5)
	openControllerConfiguration(t, app)
	app.WaitFor("id:config-sticks-editor", time.Second)
	app.Advance(16 * time.Millisecond)
	app.Advance(16 * time.Millisecond)

	value := app.Find("id:config-stick-left-live-value").Text
	if !strings.Contains(value, "+0.75") || !strings.Contains(value, "-0.50") {
		t.Fatalf("left stick coordinates = %q, want X +0.75 and Y -0.50", value)
	}
	app.Find("id:config-stick-left-tracker")
}

func TestButtonSectionShowsLivePress(t *testing.T) {
	app := startAppWith(t, connectedFakeService(), "en",
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Gamepads: true}),
		nsgotest.ManualFrames(),
	)
	app.ConnectGamepad(0, "KeyLinker Pad")
	openControllerConfiguration(t, app)
	app.WaitFor("id:config-sticks-editor", time.Second)
	app.Press("id:config-buttons-trigger")
	app.WaitFor("id:config-buttons-editor", time.Second)
	app.Advance(16 * time.Millisecond)

	if app.Find("id:config-source-key-0").Props.Pressed {
		t.Fatal("the A row shows a press before the controller sends one")
	}

	app.SetGamepadButton(0, gamepad.ButtonSouth, 1)
	app.Advance(16 * time.Millisecond)
	app.Advance(16 * time.Millisecond)

	if !app.Find("id:config-source-key-0").Props.Pressed {
		t.Fatal("the A row did not follow the live controller press")
	}
}

func TestControllerPreviewUsesXboxFamily(t *testing.T) {
	app := startAppWith(t, connectedFakeService(), "en",
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Gamepads: true}),
		nsgotest.ManualFrames(),
	)
	app.ConnectGamepad(0, "KeyLinker Pad")
	app.SetGamepadInfo(0, gamepad.FamilyXbox, 0x045e, 0x02fd, true)
	openGamepadScreen(t, app)
	app.Advance(16 * time.Millisecond)
	app.Advance(16 * time.Millisecond)

	if got := app.Find("id:controller-preview-layout").Text; got != "Xbox layout" {
		t.Fatalf("layout = %q, want Xbox layout", got)
	}
	if app.Exists("id:controller-preview-gyro") {
		t.Fatal("gyroscope rows are visible for an Xbox controller")
	}
	app.SetGamepadButton(0, gamepad.ButtonSouth, 1)
	app.SetGamepadAxis(0, gamepad.AxisLeftX, -0.75)
	app.Advance(16 * time.Millisecond)
	if got := app.Find("id:controller-preview").Props.Label; !strings.Contains(got, "A") {
		t.Fatalf("summary = %q, want pressed A", got)
	}
	if got := app.Find("id:controller-preview-left-stick-value").Text; !strings.Contains(got, "-24575") {
		t.Fatalf("left stick = %q, want -24575", got)
	}
	app.Find("id:controller-preview")
}

func TestControllerPreviewUsesBluetoothNameForLayout(t *testing.T) {
	service := connectedFakeService()
	service.devices[0].Identifier = "Pro Controller"

	app := startAppWith(t, service, "en",
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Gamepads: true}),
		nsgotest.ManualFrames(),
	)
	app.WaitFor("text:Pro Controller", time.Second)
	app.Press("label:Connect to Pro Controller")
	app.WaitFor("id:connected", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitFor("id:controller-preview", time.Second)

	// Windows reports every XInput device as Xbox, even when the connected BLE
	// controller is a Switch Pro. The Bluetooth name must win.
	app.ConnectGamepad(0, "XInput Controller 1")
	app.SetGamepadInfo(0, gamepad.FamilyXbox, 0, 0, true)
	app.Advance(16 * time.Millisecond)
	app.Advance(16 * time.Millisecond)

	if got := app.Find("id:controller-preview-layout").Text; got != "Nintendo layout" {
		t.Fatalf("layout = %q, want Nintendo layout from the Bluetooth name", got)
	}
}

func TestControllerPreviewShowsConnectedOSGamepad(t *testing.T) {
	app := startAppWith(t, &fakeDeviceService{}, "en",
		nsgotest.Environment(core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop, Gamepads: true}),
		nsgotest.ManualFrames(),
	)
	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-screen", time.Second)
	app.ConnectGamepad(0, "Pro Controller")
	app.SetGamepadInfo(0, gamepad.FamilyNintendo, 0x057e, 0x2009, true)
	app.Advance(16 * time.Millisecond)
	app.Advance(16 * time.Millisecond)
	app.WaitFor("id:controller-preview", time.Second)

	if got := app.Find("id:controller-preview-layout").Text; got != "Nintendo layout" {
		t.Fatalf("layout = %q, want Nintendo layout", got)
	}
	if app.Exists("id:gamepad-options") {
		t.Fatal("KeyLinker options are visible without a KeyLinker connection")
	}

	app.SetGamepadButton(0, gamepad.ButtonSouth, 1)
	app.Advance(16 * time.Millisecond)
	if got := app.Find("id:controller-preview").Props.Label; !strings.Contains(got, "B") {
		t.Fatalf("summary = %q, want pressed B", got)
	}
}

func TestControllerPreviewResumesAfterLeavingGamepadSection(t *testing.T) {
	app := startAppWith(t, connectedFakeService(), "en",
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Gamepads: true}),
		nsgotest.ManualFrames(),
	)
	app.ConnectGamepad(0, "KeyLinker Pad")
	app.SetGamepadInfo(0, gamepad.FamilyXbox, 0x045e, 0x02fd, true)
	openGamepadScreen(t, app)
	app.Advance(16 * time.Millisecond)
	app.Advance(16 * time.Millisecond)

	app.Press("id:gamepad-information")
	app.WaitFor("id:gamepad-information-screen", time.Second)
	app.Back()
	app.WaitFor("id:controller-preview", time.Second)

	app.SetGamepadButton(0, gamepad.ButtonSouth, 1)
	app.Advance(16 * time.Millisecond)
	if got := app.Find("id:controller-preview").Props.Label; !strings.Contains(got, "A") {
		t.Fatalf("summary after returning = %q, want pressed A", got)
	}
}

func TestControllerPreviewUsesNintendoFamily(t *testing.T) {
	app := startAppWith(t, connectedFakeService(), "en",
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Gamepads: true}),
		nsgotest.ManualFrames(),
	)
	app.ConnectGamepad(0, "KeyLinker Pad")
	app.SetGamepadInfo(0, gamepad.FamilyNintendo, 0x057e, 0x2009, true)
	openGamepadScreen(t, app)
	app.Advance(16 * time.Millisecond)
	app.Advance(16 * time.Millisecond)

	if got := app.Find("id:controller-preview-layout").Text; got != "Nintendo layout" {
		t.Fatalf("layout = %q, want Nintendo layout", got)
	}
	app.WaitFor("id:controller-gyro-toggle", time.Second)
	if app.Exists("id:controller-preview-gyro") {
		t.Fatal("gyroscope details are expanded by default")
	}
	app.Press("id:controller-gyro-toggle")
	app.WaitFor("id:controller-preview-gyro", time.Second)
	for _, axis := range []string{"x", "y", "z"} {
		app.Find("id:controller-gyro-" + axis + "-value")
	}
	app.SetGamepadButton(0, gamepad.ButtonSouth, 1)
	app.Advance(16 * time.Millisecond)
	if got := app.Find("id:controller-preview").Props.Label; !strings.Contains(got, "B") {
		t.Fatalf("summary = %q, want pressed B", got)
	}
}

func TestControllerPreviewFallsBackToKeyLinkerVIDPID(t *testing.T) {
	service := connectedFakeService()
	caps := defaultControllerCapabilities()
	caps.VID = "057e"
	caps.PID = "2009"
	service.protocolCaps = caps

	app := startAppWith(t, service, "en",
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Gamepads: true}),
		nsgotest.ManualFrames(),
	)
	openGamepadScreen(t, app)
	app.Advance(16 * time.Millisecond)

	if got := app.Find("id:controller-preview-layout").Text; got != "Nintendo layout" {
		t.Fatalf("layout = %q, want Nintendo layout from KeyLinker VID/PID", got)
	}
	if got := app.Find("id:controller-preview").Props.Label; got != "Waiting for controller input" {
		t.Fatalf("summary = %q, want waiting", got)
	}
}

func openGamepadScreen(t *testing.T, app *nsgotest.App) {
	t.Helper()
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitFor("id:controller-preview", time.Second)
}

func TestCurveGraphDragUpdatesCurve(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfiguration(t, app)
	app.WaitFor("id:config-stick-left-curve", time.Second)

	app.DragAt(
		"id:config-stick-left-curve",
		core.Point{X: 85, Y: 118},
		core.Point{X: 0, Y: -40},
		core.Point{X: 0, Y: -40},
	)
	app.WaitFor("text:Unsaved changes", time.Second)
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || applied[0].Sticks == nil {
		t.Fatalf("applied config = %#v, want sticks", applied)
	}
	if got := applied[0].Sticks.Left.Curve[1]; got <= 80 {
		t.Fatalf("left curve point = %d, want it dragged above 80", got)
	}
}

func TestCurvePresetSelectionUpdatesCurve(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfiguration(t, app)
	app.WaitFor("id:config-stick-left-curve-preset", time.Second)

	app.ScrollIntoView("id:config-stick-left-curve-preset")
	app.Press("id:config-stick-left-curve-preset")
	app.Press("id:config-stick-left-curve-preset-smooth")
	app.WaitFor("text:Unsaved changes", time.Second)
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || applied[0].Sticks == nil {
		t.Fatalf("applied config = %#v, want sticks", applied)
	}
	want, _ := AnalogCurvePresetSmooth.Preset()
	if got := applied[0].Sticks.Left.Curve; got != want {
		t.Fatalf("left curve = %v, want %v", got, want)
	}
}

func TestCurvePresetRoundTrip(t *testing.T) {
	want := map[AnalogCurvePreset]AnalogCurve{
		AnalogCurvePresetDefault: {85, 85, 170, 170},
		AnalogCurvePresetQuick:   {35, 35, 136, 204},
		AnalogCurvePresetSlow:    {35, 35, 219, 145},
		AnalogCurvePresetSmooth:  {142, 142, 220, 157},
		AnalogCurvePresetFine:    {67, 67, 72, 106},
	}
	for preset, expected := range want {
		values, ok := preset.Preset()
		if !ok || values != expected {
			t.Fatalf("preset %d = %v, %v; want %v, true", preset, values, ok, expected)
		}
		if got := AnalogCurvePresetOf(values); got != preset {
			t.Fatalf("curve %v reads as preset %d, want %d", values, got, preset)
		}
	}
	if _, ok := AnalogCurvePresetCustom.Preset(); ok {
		t.Fatal("custom must not have fixed values")
	}
}

func TestRightStickAdjustmentsStayOnTheRight(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfiguration(t, app)
	app.WaitFor("id:config-stick-right-range-low", time.Second)

	app.Drag(
		"id:config-stick-right-range-low",
		core.Point{X: 40},
		core.Point{X: 40},
	)
	app.WaitFor("text:Unsaved changes", time.Second)

	app.ScrollIntoView("id:config-stick-right-curve-preset")
	app.Press("id:config-stick-right-curve-preset")
	app.Press("id:config-stick-right-curve-preset-quick")

	app.Press("id:config-stick-right-invert-x")
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || applied[0].Sticks == nil {
		t.Fatalf("applied config = %#v, want sticks", applied)
	}
	sticks := applied[0].Sticks
	defaultCurve := AnalogCurve{85, 85, 170, 170}
	if sticks.Left.Center != 15 || sticks.Left.Range != 15 || sticks.Left.Curve != defaultCurve || sticks.Left.ReverseX {
		t.Fatalf("left stick changed with the right: %#v", sticks.Left)
	}
	quick, _ := AnalogCurvePresetQuick.Preset()
	if sticks.Right.Center <= 15 {
		t.Fatalf("right center = %d, want it dragged above 15", sticks.Right.Center)
	}
	if sticks.Right.Curve != quick {
		t.Fatalf("right curve = %v, want %v", sticks.Right.Curve, quick)
	}
	if !sticks.Right.ReverseX {
		t.Fatal("right reverse X = false, want true")
	}
}

func TestRangeSliderHighHandleMapsToRange(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfiguration(t, app)
	app.WaitFor("id:config-stick-left-range-high", time.Second)

	app.Drag(
		"id:config-stick-left-range-high",
		core.Point{X: -20},
		core.Point{X: -20},
	)
	app.WaitFor("text:Unsaved changes", time.Second)
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || applied[0].Sticks == nil {
		t.Fatalf("applied config = %#v, want sticks", applied)
	}
	sticks := applied[0].Sticks
	if sticks.Left.Center != 15 {
		t.Fatalf("center = %d, want the low handle to stay at 15", sticks.Left.Center)
	}
	if sticks.Left.Range <= 15 {
		t.Fatalf("range = %d, want the high handle to raise it above 15", sticks.Left.Range)
	}
}

func TestConfigurationAdjustmentKeepsScroll(t *testing.T) {
	app := startApp(t, connectedFakeService(), "en")
	openControllerConfiguration(t, app)
	app.WaitFor("id:controller-config-scroll", time.Second)

	app.Scroll("id:controller-config-scroll", 200)
	before := app.Find("id:controller-config-scroll").Offset
	if before.Y == 0 {
		t.Fatal("the configuration scroll did not move")
	}

	app.Press("id:config-stick-left-curve-preset")
	app.Press("id:config-stick-left-curve-preset-smooth")
	app.WaitFor("text:Unsaved changes", time.Second)

	after := app.Find("id:controller-config-scroll").Offset
	if after.Y != before.Y {
		t.Fatalf("scroll offset changed from %v to %v after an adjustment", before, after)
	}
}

func TestVibrationLabelsAreLocalized(t *testing.T) {
	app := startApp(t, connectedFakeService(), "es")
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Press("label:Conectar a KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-options", time.Second)
	app.Press("id:gamepad-configure-vibration")
	app.WaitFor("id:controller-config-screen", time.Second)
	app.WaitFor("id:config-vibration-editor", time.Second)
	if len(app.Query("text:Shock izquierdo")) == 0 {
		t.Fatal("the left shock label is missing")
	}
	if len(app.Query("text:Shock derecho")) == 0 {
		t.Fatal("the right shock label is missing")
	}
}

func TestVibrationMotorClickRumbles(t *testing.T) {
	app := startAppWith(t, connectedFakeService(), "en",
		nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Gamepads: true}),
	)
	app.ConnectGamepad(0, "KeyLinker Pad")
	app.SetGamepadInfo(0, gamepad.FamilyXbox, 0x045e, 0x02fd, true)
	openControllerConfigurationGroup(t, app, "gamepad-configure-vibration")
	app.WaitFor("id:config-vibration-editor", time.Second)
	app.Press("id:config-vibration-left-motor")

	rumbles := app.GamepadRumbles()
	if len(rumbles) == 0 {
		t.Fatal("clicking the left motor did not rumble")
	}
	last := rumbles[len(rumbles)-1]
	if last.ID != 0 || last.LowFreq == 0 || last.HighFreq != 0 {
		t.Fatalf("rumble = %#v, want the left channel", last)
	}
}

func TestConfigurationSliderDragContinues(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-vibration")
	app.WaitFor("id:config-vibration-editor", time.Second)
	app.Drag("id:config-vibration-left-thumb", core.Point{X: 40}, core.Point{X: 51})
	app.WaitFor("text:Unsaved changes", time.Second)
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || applied[0].Vibration == nil || len(applied[0].Vibration.Motors) == 0 {
		t.Fatalf("applied config = %#v, want motors", applied)
	}
	if applied[0].Vibration.Motors[0].Percent <= 200.0/255.0 {
		t.Fatalf("dragged vibration = %f, want a value from the whole drag above 200/255", applied[0].Vibration.Motors[0].Percent)
	}
}

func TestConfigurationSliderDragSurvivesHold(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-vibration")
	app.WaitFor("id:config-vibration-editor", time.Second)

	finger := app.Touch("id:config-vibration-left-thumb", core.Point{X: 5, Y: 5})
	finger.Move(core.Point{X: 25, Y: 5})
	// Keep the finger still past the old commit debounce while still held.
	time.Sleep(200 * time.Millisecond)
	finger.Move(core.Point{X: 95, Y: 5})
	finger.Lift()
	app.WaitFor("text:Unsaved changes", time.Second)
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || applied[0].Vibration == nil || len(applied[0].Vibration.Motors) == 0 {
		t.Fatalf("applied config = %#v, want motors", applied)
	}
	if applied[0].Vibration.Motors[0].Percent <= 200.0/255.0 {
		t.Fatalf("held drag vibration = %f, want movement after the hold above 200/255", applied[0].Vibration.Motors[0].Percent)
	}
}

func TestMacroPreviewShowsStepsAndTimings(t *testing.T) {
	app := startApp(t, connectedFakeService(), "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-macros")
	app.WaitFor("id:config-macro-preview", time.Second)
	app.Find("id:config-macro-preview-step-0")
	app.Find("id:config-macro-preview-step-1")
	if got := app.Find("id:config-macro-preview-step-0-number").Text; got != "1" {
		t.Fatalf("preview step 0 number = %q, want 1", got)
	}
	if got := app.Find("id:config-macro-preview-step-1-number").Text; got != "2" {
		t.Fatalf("preview step 1 number = %q, want 2", got)
	}
	if got := app.Find("id:config-macro-preview-step-0-hold").Text; got != "20 ms" {
		t.Fatalf("preview hold = %q, want 20 ms", got)
	}
	if got := app.Find("id:config-macro-preview-step-1-pause").Text; got != "30 ms" {
		t.Fatalf("preview pause = %q, want 30 ms", got)
	}
}

func TestMacroPreviewScrollsHorizontally(t *testing.T) {
	service := connectedFakeService()
	config := defaultControllerConfig()
	steps := make([]MacroStep, 16)
	for i := range steps {
		steps[i] = MacroStep{Duration: 20 * time.Millisecond, Pause: 20 * time.Millisecond, Buttons: []Button{ButtonA}}
	}
	config.Macros[0].Macro = Macro{Steps: steps}
	service.protocolConfig = config

	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-macros")
	app.WaitFor("id:config-macro-preview-scroll", time.Second)
	if app.Enabled("id:config-macro-preview-left") {
		t.Fatal("preview left button is enabled at the first step")
	}
	app.Press("id:config-macro-preview-right")
	if got := app.Find("id:config-macro-preview-scroll").Offset.X; got != 150 {
		t.Fatalf("preview offset.X after one step = %v, want 150", got)
	}
	for range 20 {
		if !app.Enabled("id:config-macro-preview-right") {
			break
		}
		app.Press("id:config-macro-preview-right")
	}
	maxOffset := app.Find("id:config-macro-preview-scroll").Offset.X
	if maxOffset <= 150 {
		t.Fatalf("preview offset.X after scrolling right = %v, want > 150", maxOffset)
	}
	if app.Enabled("id:config-macro-preview-right") {
		t.Fatal("preview right button is enabled at the last step")
	}
	for range 20 {
		if !app.Enabled("id:config-macro-preview-left") {
			break
		}
		app.Press("id:config-macro-preview-left")
	}
	if got := app.Find("id:config-macro-preview-scroll").Offset.X; got != 0 {
		t.Fatalf("preview offset.X after scrolling left = %v, want 0", got)
	}
	if app.Enabled("id:config-macro-preview-left") {
		t.Fatal("preview left button is enabled at the first step after scrolling back")
	}
}

func TestMacroEditorAddsStepAndSaves(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-macros")
	app.WaitFor("id:config-macros-editor", time.Second)
	app.Press("id:config-macro-step-1")
	app.WaitFor("id:config-macro-step-dialog", time.Second)
	app.Press("id:config-macro-step-1-key-3")
	app.Press("id:config-macro-step-done")
	app.WaitForGone("id:config-macro-step-dialog", time.Second)
	app.Press("id:config-macro-add-step")
	app.WaitFor("id:config-macro-step-2", time.Second)
	app.WaitFor("id:config-macro-step-dialog", time.Second)
	app.Press("id:config-macro-step-2-up")
	app.Press("id:config-macro-step-2-key-3")
	app.Press("id:config-macro-step-done")
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || len(applied[0].Macros) != 1 {
		t.Fatalf("applied macros = %#v, want one macro", applied)
	}
	slot := applied[0].Macros[0]
	if slot.Button != ButtonA || len(slot.Macro.Steps) != 3 {
		t.Fatalf("saved macro = %q, %d steps; want A, 3 steps", slot.Button, len(slot.Macro.Steps))
	}
	if slot.Macro.Steps[2].Duration != 25*time.Millisecond {
		t.Fatalf("new step duration = %s, want 25ms", slot.Macro.Steps[2].Duration)
	}
	if slot.Macro.Steps[2].Pause != 20*time.Millisecond {
		t.Fatalf("new step pause = %s, want its 20ms release", slot.Macro.Steps[2].Pause)
	}
	if !slot.Macro.Loop || slot.Macro.Repeat != 100*time.Millisecond {
		t.Fatalf("saved macro loop = %v / %s, want preserved repeat of 100ms", slot.Macro.Loop, slot.Macro.Repeat)
	}
}

func TestMacroStepAcceptsStickAndDPadDirections(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-macros")
	app.WaitFor("id:config-macros-editor", time.Second)
	app.Press("id:config-macro-step-0")
	app.WaitFor("id:config-macro-step-dialog", time.Second)
	app.Press("id:config-macro-step-0-left-stick-up-right")
	app.Press("id:config-macro-step-0-dpad-down-right")
	app.Press("id:config-macro-step-done")
	app.WaitForGone("id:config-macro-step-dialog", time.Second)
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || len(applied[0].Macros) != 1 {
		t.Fatalf("applied macros = %#v, want one macro", applied)
	}
	step := applied[0].Macros[0].Macro.Steps[0]
	if step.LeftStick != StickUpRight {
		t.Fatalf("left stick = %v, want up-right", step.LeftStick)
	}
	if !containsMacroKey(step.Buttons, ButtonDown) ||
		!containsMacroKey(step.Buttons, ButtonRight) {
		t.Fatalf("d-pad buttons = %#v, want down and right", step.Buttons)
	}
}

func containsMacroKey(keys []Button, key Button) bool {
	for _, candidate := range keys {
		if candidate == key {
			return true
		}
	}
	return false
}

func TestMacroStepClosesOnCloseAndBackdrop(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-macros")
	app.WaitFor("id:config-macros-editor", time.Second)
	app.Press("id:config-macro-step-0")
	app.WaitFor("id:config-macro-step-dialog", time.Second)
	app.Press("id:config-macro-step-0-close")
	app.WaitForGone("id:config-macro-step-dialog", time.Second)

	app.Press("id:config-macro-step-0")
	app.WaitFor("id:config-macro-step-dialog", time.Second)
	app.Press("id:config-macro-step-backdrop")
	app.WaitForGone("id:config-macro-step-dialog", time.Second)
}

func TestMacroDeleteStepAsksForConfirmation(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-macros")
	app.WaitFor("id:config-macros-editor", time.Second)
	app.Press("id:config-macro-step-0")
	app.WaitFor("id:config-macro-step-dialog", time.Second)

	app.Press("id:config-macro-step-0-delete")
	app.WaitFor("id:config-macro-delete-dialog", time.Second)
	app.Press("id:config-macro-delete-backdrop")
	app.WaitForGone("id:config-macro-delete-dialog", time.Second)
	app.WaitFor("id:config-macro-step-dialog", time.Second)

	app.Press("id:config-macro-step-0-delete")
	app.WaitFor("id:config-macro-delete-dialog", time.Second)
	app.Press("id:config-macro-delete-confirm")
	app.WaitForGone("id:config-macro-delete-dialog", time.Second)
	app.Press("id:config-macro-step-done")
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || len(applied[0].Macros) != 1 {
		t.Fatalf("applied macros = %#v, want one macro", applied)
	}
	if got := len(applied[0].Macros[0].Macro.Steps); got != 1 {
		t.Fatalf("saved steps = %d, want 1 after deleting one", got)
	}
}

func TestMacroStepRowDeleteAsksForConfirmation(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-macros")
	app.WaitFor("id:config-macros-editor", time.Second)
	app.Press("id:config-macro-step-0-row-delete")
	app.WaitFor("id:config-macro-delete-dialog", time.Second)
	app.Press("id:config-macro-delete-confirm")
	app.WaitForGone("id:config-macro-delete-dialog", time.Second)
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || len(applied[0].Macros) != 1 {
		t.Fatalf("applied macros = %#v, want one macro", applied)
	}
	if got := len(applied[0].Macros[0].Macro.Steps); got != 1 {
		t.Fatalf("saved steps = %d, want 1 after row delete", got)
	}
}

func TestMacroPauseStepperStopsAtTwentyMilliseconds(t *testing.T) {
	service := connectedFakeService()
	config := defaultControllerConfig()
	config.Macros[0].Macro.Steps[0] = MacroStep{Duration: 20 * time.Millisecond}
	service.protocolConfig = config

	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-macros")
	app.WaitFor("id:config-macros-editor", time.Second)
	app.Press("id:config-macro-step-0")
	app.WaitFor("id:config-macro-step-dialog", time.Second)

	if app.Enabled("id:config-macro-step-0-down") {
		t.Fatal("hold minus is enabled at its 20 ms minimum")
	}
	if app.Enabled("id:config-macro-step-0-pause-down") {
		t.Fatal("pause minus is enabled at its 20 ms minimum")
	}
	if !app.Enabled("id:config-macro-step-0-pause-up") {
		t.Fatal("pause plus is disabled at 20 ms")
	}

	app.Press("id:config-macro-step-0-pause-up")
	if !app.Enabled("id:config-macro-step-0-pause-down") {
		t.Fatal("pause minus stayed disabled after raising the pause")
	}
	app.Press("id:config-macro-step-0-pause-down")
	if app.Enabled("id:config-macro-step-0-pause-down") {
		t.Fatal("pause minus is enabled at 20 ms after lowering it")
	}

	app.Press("id:config-macro-step-0-key-1")
	app.Press("id:config-macro-step-done")
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || len(applied[0].Macros) != 1 {
		t.Fatalf("applied macros = %#v, want one macro", applied)
	}
	if got := applied[0].Macros[0].Macro.Steps[0].Pause; got != 20*time.Millisecond {
		t.Fatalf("saved pause = %s, want 20ms", got)
	}
}

func TestMacroDoneAddsAnotherStepWhenEnabled(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-macros")
	app.WaitFor("id:config-macros-editor", time.Second)
	app.Press("id:config-macro-step-0")
	app.WaitFor("id:config-macro-step-dialog", time.Second)

	app.Press("id:config-macro-step-add-another")
	app.Press("id:config-macro-step-done")
	app.WaitFor("id:config-macro-step-2-close", time.Second)
	app.Find("id:config-macro-step-dialog")

	app.Press("id:config-macro-step-add-another")
	app.Press("id:config-macro-step-done")
	app.WaitForGone("id:config-macro-step-dialog", time.Second)
	app.WaitFor("id:config-macro-step-2", time.Second)
}

func TestMacroRepeatControlsSave(t *testing.T) {
	service := connectedFakeService()
	config := defaultControllerConfig()
	config.Macros[0].Macro.Loop = false
	config.Macros[0].Macro.Repeat = 0
	service.protocolConfig = config

	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-macros")
	app.WaitFor("id:config-macros-editor", time.Second)
	if app.Exists("id:config-macro-repeat") {
		t.Fatal("repeat interval is visible while the macro does not repeat")
	}
	app.Press("id:config-macro-loop")
	app.WaitFor("id:config-macro-repeat-up", time.Second)
	app.Press("id:config-macro-repeat-up")
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || len(applied[0].Macros) != 1 {
		t.Fatalf("applied macros = %#v, want one macro", applied)
	}
	macro := applied[0].Macros[0].Macro
	if !macro.Loop || macro.Repeat != 505*time.Millisecond {
		t.Fatalf("saved macro repeat = %v / %s, want loop 505ms", macro.Loop, macro.Repeat)
	}
}

func TestMacroSlotsSwitch(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-macros")
	app.WaitFor("id:config-macros-editor", time.Second)
	app.Press("id:config-macro-slot-1")
	app.WaitFor("text:Macro M2", time.Second)
	app.Press("id:config-macro-slot-0")
	app.WaitFor("text:Macro M1", time.Second)
}

func TestMacroSaveFiltersTrailingEmptySteps(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-macros")
	app.WaitFor("id:config-macros-editor", time.Second)
	app.Press("id:config-macro-add-step")
	app.WaitFor("id:config-macro-step-dialog", time.Second)
	app.Press("id:config-macro-step-done")
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || len(applied[0].Macros) != 1 {
		t.Fatalf("applied macros = %#v", applied)
	}
	if got := len(applied[0].Macros[0].Macro.Steps); got != 2 {
		t.Fatalf("saved steps = %d, want the two button frames", got)
	}
}

func TestMacroClearAsksAndResetsToDefault(t *testing.T) {
	service := connectedFakeService()
	app := startApp(t, service, "en")
	openControllerConfigurationGroup(t, app, "gamepad-configure-macros")
	app.WaitFor("id:config-macros-editor", time.Second)
	app.Press("id:config-macro-add-step")
	app.WaitFor("id:config-macro-step-2", time.Second)
	app.Press("id:config-macro-step-done")

	app.Press("id:config-macro-clear")
	app.WaitFor("id:config-macro-clear-dialog", time.Second)
	app.Press("id:config-macro-clear-cancel")
	app.WaitForGone("id:config-macro-clear-dialog", time.Second)
	app.Find("id:config-macro-step-2")

	app.Press("id:config-macro-clear")
	app.WaitFor("id:config-macro-clear-dialog", time.Second)
	app.Press("id:config-macro-clear-confirm")
	app.WaitForGone("id:config-macro-clear-dialog", time.Second)
	app.WaitForGone("id:config-macro-step-2", time.Second)
	app.WaitFor("text:Unsaved changes", time.Second)
	app.Press("id:config-save")
	app.WaitFor("text:Saved", time.Second)

	applied := service.appliedConfigs()
	if len(applied) != 1 || len(applied[0].Macros) != 1 {
		t.Fatalf("applied macros = %#v, want one macro", applied)
	}
	macro := applied[0].Macros[0].Macro
	if macro.Loop || macro.Repeat != 0 {
		t.Fatalf("cleared macro repeat = %v / %s, want disabled", macro.Loop, macro.Repeat)
	}
	if len(macro.Steps) != 1 || len(macro.Steps[0].Buttons) != 1 || macro.Steps[0].Buttons[0] != ButtonA {
		t.Fatalf("cleared macro steps = %#v, want one default A step", macro.Steps)
	}
	if macro.Steps[0].Duration != 100*time.Millisecond || macro.Steps[0].Pause != 20*time.Millisecond {
		t.Fatalf("default macro timing = %s / %s, want 100ms / 20ms", macro.Steps[0].Duration, macro.Steps[0].Pause)
	}
}

func TestSettingsButtonOpensScreen(t *testing.T) {
	service := &fakeDeviceService{devices: []Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:devices-panel", time.Second)
	app.Press("id:settings-trigger")
	app.WaitFor("id:settings-screen", time.Second)
	app.WaitForGone("id:devices-panel", time.Second)
	if title := app.Find("id:settings-page").Props.Label; title != "Settings" {
		t.Fatalf("settings title = %q, want Settings", title)
	}
	app.Find("id:settings-language")
	app.Find("id:settings-theme")
	app.Press("id:gamepad-trigger")
	app.WaitForGone("id:settings-screen", time.Second)
	app.WaitFor("id:gamepad-screen", time.Second)
}

func TestLanguageSwitchUpdatesApp(t *testing.T) {
	service := &fakeDeviceService{devices: []Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:devices-panel", time.Second)
	app.Press("id:settings-trigger")
	app.WaitFor("id:settings-screen", time.Second)
	app.Press("id:settings-language")
	app.WaitFor("id:language-screen", time.Second)
	app.Press("id:language-es")
	app.WaitUntil(time.Second, func() bool {
		return app.Find("id:language-page").Props.Label == "Idioma"
	})
	if title := app.Find("id:language-page").Props.Label; title != "Idioma" {
		t.Fatalf("language title = %q, want Idioma", title)
	}
	app.Press("id:language-system")
	app.WaitUntil(time.Second, func() bool {
		return app.Find("id:language-page").Props.Label == "Language"
	})
	if title := app.Find("id:language-page").Props.Label; title != "Language" {
		t.Fatalf("language title = %q after system, want Language", title)
	}
}

func TestSettingsLabelsFollowLocaleSwitch(t *testing.T) {
	service := &fakeDeviceService{devices: []Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)
	app.Press("id:settings-trigger")
	app.WaitFor("id:settings-screen", time.Second)
	app.WaitFor("text:Manage your app preferences.", time.Second)
	app.Press("id:settings-language")
	app.WaitFor("id:language-screen", time.Second)
	app.Press("id:language-es")
	app.WaitFor("text:Elige el idioma que usa GoPad.", time.Second)

	app.Back()
	app.WaitFor("id:settings-screen", time.Second)
	app.WaitFor("text:Gestiona las preferencias de la app.", time.Second)
	app.Find("text:Idioma")
	app.Find("text:Tema")

	app.Press("id:devices-trigger")
	app.WaitFor("text:Busca y conecta un mando compatible.", time.Second)
	app.WaitFor("text:Conecta y desconecta el mando solo desde GoPad", time.Second)
	app.WaitFor("text:Dispositivos cercanos", time.Second)

	app.Press("id:gamepad-trigger")
	app.WaitFor("text:Revisa el estado y la conexión de tu mando.", time.Second)
}

func TestThemeSwitchChangesAppearance(t *testing.T) {
	service := &fakeDeviceService{devices: []Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: ProtocolKeyLinker},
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
	if app.Find("id:theme-dark").Props.Selected {
		t.Fatal("the dark theme stayed selected after choosing light")
	}

	lightBackground := app.Find("id:app").Style.Background
	if lightBackground == darkBackground {
		t.Fatal("switching theme left the app background unchanged")
	}

	app.Press("id:theme-dark")
	if !app.Find("id:theme-dark").Props.Selected || app.Find("id:theme-light").Props.Selected {
		t.Fatal("switching back to dark did not move the selection")
	}
}

// Account is disabled for the first release.
// func TestAccountButtonOpensScreen(t *testing.T) {
// 	service := &fakeDeviceService{devices: []Device{
// 		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: ProtocolKeyLinker},
// 	}}
//
// 	app := startApp(t, service, "en")
// 	app.WaitFor("id:devices-panel", time.Second)
// 	app.Press("id:account-trigger")
// 	app.WaitFor("id:account-screen", time.Second)
// 	app.Find("id:account-title")
// 	app.Find("id:account-email")
// 	app.Find("id:account-password")
// 	app.Find("id:account-sign-in")
// 	app.Find("id:account-create")
// }
//
// func TestAccountCreateFormShowsConfirmation(t *testing.T) {
// 	app := startApp(t, connectedFakeService(), "en")
// 	app.WaitFor("id:devices-panel", time.Second)
// 	app.Press("id:account-trigger")
// 	app.WaitFor("id:account-screen", time.Second)
//
// 	app.Press("id:account-create")
// 	app.WaitFor("id:account-confirm-password", time.Second)
// 	app.Find("id:account-password")
// 	app.Press("id:account-back-to-sign-in")
// 	app.WaitFor("id:account-email", time.Second)
// }

func TestScanIconSpinsWhileScanning(t *testing.T) {
	service := &fakeDeviceService{devices: []Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: ProtocolKeyLinker},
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

func TestShellAdaptsToWindowWidth(t *testing.T) {
	service := &fakeDeviceService{devices: []Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.Find("id:tab-sidebar")

	// Tablets get a leading icon rail.
	app.Resize(700, 760)
	app.WaitForGone("id:tab-sidebar", time.Second)
	app.Find("id:main-tabs >> id:tab-bar")
	app.Find("id:devices-trigger")

	// Phones get the bottom bar and lose the sidebar entirely.
	app.Resize(390, 844)
	app.WaitForGone("id:tab-sidebar", time.Second)
	app.Find("id:tab-bar")
	if bar := app.Find("id:tab-bar").Bounds(); bar.Size.Width < 300 {
		t.Fatalf("bottom bar width = %.0f, want full width", bar.Size.Width)
	}

	app.Resize(980, 760)
	app.WaitFor("id:tab-sidebar", time.Second)
	if app.Exists("id:sidebar") {
		t.Fatal("the legacy sidebar is still rendered")
	}
}

func TestDevicesPanelRejectsDeviceWithoutProtocol(t *testing.T) {
	service := &fakeDeviceService{
		devices: []Device{
			{Identifier: "Unknown Pad", Address: "unknown", RSSI: -42},
			{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -60, Protocol: ProtocolKeyLinker},
		},
		connectErrs: map[string]error{
			"unknown": fmt.Errorf("%w: unknown", ErrUnsupportedProtocol),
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

func TestDevicesPanelShowsReadableConnectFailure(t *testing.T) {
	service := &fakeDeviceService{
		devices: []Device{{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -60, Protocol: ProtocolKeyLinker}},
		connectErrs: map[string]error{
			"supported": errors.New(`ble: service or characteristic not found: Method "Get" with signature "ss" on interface "org.freedesktop.DBus.Properties"`),
		},
	}

	app := startApp(t, service, "es")
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Press("label:Conectar a KeyLinker Pad")
	app.WaitFor("id:connect-notice-detail", time.Second)

	detail := app.Find("id:connect-notice-detail")
	if strings.Contains(detail.Text, "org.freedesktop") {
		t.Fatalf("connection detail leaked raw D-Bus error: %q", detail.Text)
	}
	if !strings.Contains(detail.Text, "controlador") {
		t.Fatalf("connection detail = %q, want a readable Spanish message", detail.Text)
	}
	notice := app.Find("id:connect-notice").Bounds()
	width := detail.Bounds().Size.Width
	if width > notice.Size.Width {
		t.Fatalf("connection detail width = %v, want <= notice width %v", width, notice.Size.Width)
	}
}

func TestDevicesPanelUpdatesCompatibilityAfterRescan(t *testing.T) {
	service := &fakeDeviceService{devices: []Device{
		{Identifier: "Late Pad", Address: "late", RSSI: -42},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("text:Late Pad", time.Second)
	app.Find("text:Not compatible")

	// The controller advertises its configuration service later; a rescan
	// delivers the updated protocol snapshot.
	service.mu.Lock()
	service.devices[0].Protocol = ProtocolKeyLinker
	snapshot := append([]Device(nil), service.devices...)
	onChanged := service.onDevicesChanged
	service.mu.Unlock()
	if onChanged == nil {
		t.Fatal("device service has no change callback")
	}
	onChanged(snapshot)
	app.WaitFor("text:Compatible", time.Second)
}

func TestDevicesPanelConnectsSupportedDevice(t *testing.T) {
	service := &fakeDeviceService{devices: []Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)
	app.Find("id:connected-gamepad")
	if title := app.Find("id:connection-page").Props.Label; title != "Connection" {
		t.Fatalf("connection title = %q, want Connection", title)
	}

	if detail := app.Find("id:connected-detail").Text; !strings.Contains(detail, "KeyLinker Pad") {
		t.Fatalf("connected detail = %q, want the device name", detail)
	}

	app.Press("id:gamepad-trigger")
	app.WaitFor("id:controller-preview", time.Second)

	app.Press("id:devices-trigger")
	app.WaitFor("id:connected", time.Second)
	app.Press("id:disconnect")
	app.WaitForGone("id:connected", time.Second)
}

func TestDevicesPanelCancelsConnection(t *testing.T) {
	service := &cancelDeviceService{
		fakeDeviceService: &fakeDeviceService{devices: []Device{
			{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: ProtocolKeyLinker},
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
	service := &fakeDeviceService{scanErr: ErrBluetoothDisabled}

	app := startApp(t, service, "en")
	app.WaitFor("id:connect-notice-title", time.Second)
	if title := app.Find("id:connect-notice-title").Text; !strings.Contains(title, "Bluetooth") {
		t.Fatalf("scan failure title = %q, want Bluetooth", title)
	}
}

func TestGamepadShowsGamepadOffWithoutController(t *testing.T) {
	service := &fakeDeviceService{devices: []Device{
		{Identifier: "KeyLinker Pad", Address: "supported", RSSI: -55, Protocol: ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:devices-panel", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitForGone("id:devices-panel", time.Second)

	app.WaitFor("id:home-gamepad-off", time.Second)
	if title := app.Find("id:home-disconnected-title").Text; title != "No controller connected" {
		t.Fatalf("gamepad title = %q, want the no-controller title", title)
	}
	if app.Exists("id:home-bluetooth-off") {
		t.Fatal("the Bluetooth state showed while Bluetooth was on")
	}

	app.Press("id:home-find")
	app.WaitFor("id:devices-panel", time.Second)
}

func TestGamepadShowsBluetoothOffState(t *testing.T) {
	service := &fakeDeviceService{scanErr: ErrBluetoothDisabled}

	app := startApp(t, service, "en")
	app.WaitFor("id:connect-notice-title", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitForGone("id:devices-panel", time.Second)

	app.WaitFor("id:home-bluetooth-off", time.Second)
	app.Find("id:home-bluetooth-off-icon")
	if title := app.Find("id:home-bluetooth-off-title").Text; !strings.Contains(strings.ToLower(title), "bluetooth") {
		t.Fatalf("Bluetooth gamepad title = %q, want Bluetooth", title)
	}
	if body := app.Find("id:home-bluetooth-off-body").Text; !strings.Contains(strings.ToLower(body), "turn on") {
		t.Fatalf("Bluetooth gamepad body = %q, want the turn-on hint", body)
	}
	if app.Exists("id:home-disconnected") {
		t.Fatal("the controller state showed while Bluetooth was off")
	}
}

func TestDevicesPanelSpeaksSpanish(t *testing.T) {
	service := &fakeDeviceService{
		devices: []Device{{Identifier: "Control raro", Address: "raro", RSSI: -50}},
		connectErrs: map[string]error{
			"raro": fmt.Errorf("%w: raro", ErrUnsupportedProtocol),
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
	service := &fakeDeviceService{devices: []Device{
		{Identifier: "Gamepad2", Address: "AA:BB:CC:DD:EE:FF", RSSI: -55, Protocol: ProtocolKeyLinker},
		{Identifier: "Unknown Pad", Address: "11:22:33:44:55:66", RSSI: -72},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:connection-screen", time.Second)
	app.Screenshot("en/connection")

	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-screen", time.Second)
	app.Screenshot("en/gamepad")

	app.Press("id:devices-trigger")
	app.WaitFor("id:connection-screen", time.Second)
	app.Press("label:Connect to Gamepad2")
	app.WaitFor("id:connected", time.Second)
	app.Screenshot("en/connection-connected")

	// Account is disabled for the first release.
	// app.Press("id:account-trigger")
	// app.WaitFor("id:account-screen", time.Second)
	// app.Screenshot("en/account")
	// app.Press("id:account-create")
	// app.WaitFor("id:account-confirm-password", time.Second)
	// app.Screenshot("en/account-create")

	app.Press("id:settings-trigger")
	app.WaitFor("id:settings-screen", time.Second)
	app.Screenshot("en/settings")

	app.Press("id:settings-theme")
	app.WaitFor("id:theme-screen", time.Second)
	app.Screenshot("en/theme")
	app.Press("id:theme-light")
	app.Screenshot("en/theme-light")
	app.Press("id:theme-dark")
	app.Back()
	app.WaitFor("id:settings-screen", time.Second)

	app.Press("id:settings-language")
	app.WaitFor("id:language-screen", time.Second)
	app.Screenshot("en/language")

	app.Press("id:language-es")
	app.WaitUntil(time.Second, func() bool {
		return app.Find("id:language-page").Props.Label == "Idioma"
	})
	if title := app.Find("id:language-page").Props.Label; title != "Idioma" {
		t.Fatalf("language title = %q after switching language, want Idioma", title)
	}
	app.Screenshot("es/language")

	app.Back()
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
	service := &fakeDeviceService{devices: []Device{
		{Identifier: "Gamepad2", Address: "AA:BB:CC:DD:EE:FF", RSSI: -55, Protocol: ProtocolKeyLinker},
		{Identifier: "Unknown Pad", Address: "11:22:33:44:55:66", RSSI: -72},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("id:connection-screen", time.Second)
	app.Find("id:tab-sidebar")
	app.Resize(390, 844)
	app.WaitForGone("id:tab-sidebar", time.Second)
	app.Find("id:tab-bar")
	hint := app.Find("id:connection-hint")
	body := app.Find("id:connection-hint-body")
	if body.Bounds().Size.Width > hint.Bounds().Size.Width {
		t.Fatalf("connection hint body width = %.1f, hint width = %.1f", body.Bounds().Size.Width, hint.Bounds().Size.Width)
	}
	app.Screenshot("en/connection-narrow")
}

// TestScreenshotGamepadConnected saves the options screen and characteristics wide and narrow.
func TestScreenshotGamepadConnected(t *testing.T) {
	service := &fakeDeviceService{devices: []Device{
		{Identifier: "Gamepad2", Address: "AA:BB:CC:DD:EE:FF", RSSI: -55, Protocol: ProtocolKeyLinker},
	}}

	app := startApp(t, service, "en")
	app.WaitFor("text:Gamepad2", time.Second)
	app.Press("label:Connect to Gamepad2")
	app.WaitFor("id:connected", time.Second)

	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-options", time.Second)
	app.Screenshot("en/gamepad-connected")

	app.Press("id:gamepad-information")
	app.WaitFor("id:gamepad-information-screen", time.Second)
	app.Type("id:gamepad-info-brand", "Machenike")
	app.Type("id:gamepad-info-model", "G6")
	app.Press("id:gamepad-info-save")
	app.WaitFor("id:gamepad-info-edit", time.Second)
	app.WaitFor("id:gamepad-capabilities", time.Second)
	app.Screenshot("en/gamepad-information")
	app.Back()
	app.WaitFor("id:gamepad-options", time.Second)

	app.Press("id:gamepad-configure-mapping")
	app.WaitFor("id:controller-config-screen", time.Second)
	app.Screenshot("en/gamepad-configuration")
	app.Back()
	app.WaitFor("id:gamepad-options", time.Second)

	app.Resize(700, 760)
	app.WaitFor("id:gamepad-options", time.Second)
	app.Screenshot("en/gamepad-connected-medium")

	app.Resize(390, 844)
	app.WaitFor("id:gamepad-options", time.Second)
	app.Screenshot("en/gamepad-connected-narrow")
}

// TestScreenshotGamepadNintendo saves the Nintendo preview with gyroscope rows.
func TestScreenshotGamepadNintendo(t *testing.T) {
	service := connectedFakeService()
	service.devices[0].Identifier = "Pro Controller"
	caps := defaultControllerCapabilities()
	caps.VID = "057e"
	caps.PID = "2009"
	service.protocolCaps = caps

	app := startApp(t, service, "en")
	app.WaitFor("text:Pro Controller", time.Second)
	app.Press("label:Connect to Pro Controller")
	app.WaitFor("id:connected", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitFor("id:controller-gyro-toggle", time.Second)
	app.Press("id:controller-gyro-toggle")
	app.WaitFor("id:controller-preview-gyro", time.Second)
	app.Screenshot("en/gamepad-nintendo")
}

// TestScreenshotConfigurationEditors saves each controller editor for visual review.
func TestScreenshotConfigurationEditors(t *testing.T) {
	app := startApp(t, connectedFakeService(), "en")
	openControllerConfiguration(t, app)
	app.WaitFor("id:config-sticks-editor", time.Second)
	app.Screenshot("en/config-sticks")

	app.Press("id:config-buttons-trigger")
	app.WaitFor("id:config-buttons-editor", time.Second)
	app.Screenshot("en/config-buttons")
	app.Press("id:config-source-0")
	app.WaitFor("id:config-button-capture", time.Second)
	app.Screenshot("en/config-buttons-remap")
	app.Press("id:config-button-capture-cancel")
	app.WaitForGone("id:config-button-capture", time.Second)

	app.Press("id:config-triggers-trigger")
	app.WaitFor("id:config-triggers-editor", time.Second)
	app.Screenshot("en/config-triggers")

	switchToControllerConfiguration(t, app, "gamepad-configure-lights")
	app.WaitFor("id:config-lights-editor", time.Second)
	app.Screenshot("en/config-lights")
	switchToControllerConfiguration(t, app, "gamepad-configure-vibration")
	app.WaitFor("id:config-vibration-editor", time.Second)
	app.Screenshot("en/config-vibration")
	switchToControllerConfiguration(t, app, "gamepad-configure-turbo")
	app.WaitFor("id:config-turbo-editor", time.Second)
	app.Screenshot("en/config-turbo")

	switchToControllerConfiguration(t, app, "gamepad-configure-macros")
	app.WaitFor("id:config-macros-editor", time.Second)
	app.Screenshot("en/config-macros")
	app.Press("id:config-macro-step-0")
	app.WaitFor("id:config-macro-step-dialog", time.Second)
	app.Screenshot("en/config-macros-step")
	app.Press("id:config-macro-step-0-delete")
	app.WaitFor("id:config-macro-delete-dialog", time.Second)
	app.Screenshot("en/config-macros-delete")
	app.Press("id:config-macro-delete-cancel")
	app.WaitForGone("id:config-macro-delete-dialog", time.Second)
	app.Press("id:config-macro-step-done")
	app.WaitForGone("id:config-macro-step-dialog", time.Second)

	app.Resize(390, 844)
	app.WaitFor("id:config-macros-editor", time.Second)
	app.Screenshot("en/config-macros-narrow")
}

// TestScreenshotCurveEditors saves the analog curve editors scrolled into view.
func TestScreenshotCurveEditors(t *testing.T) {
	app := startApp(t, connectedFakeService(), "en")
	openControllerConfiguration(t, app)
	app.WaitFor("id:config-sticks-editor", time.Second)
	app.ScrollIntoView("id:config-stick-left-curve-preset")
	app.Screenshot("en/config-sticks-curve")

	app.Press("id:config-stick-left-curve-preset")
	app.Screenshot("en/config-sticks-curve-presets")
	app.Press("id:config-stick-left-curve-preset-smooth")
	app.Screenshot("en/config-sticks-curve-smooth")

	app.DragAt(
		"id:config-stick-left-curve",
		core.Point{X: 81, Y: 131},
		core.Point{X: 0, Y: -50},
		core.Point{X: 0, Y: -50},
	)
	app.Screenshot("en/config-sticks-curve-dragged")

	app.Press("id:config-triggers-trigger")
	app.WaitFor("id:config-triggers-editor", time.Second)
	app.ScrollIntoView("id:config-trigger-left-curve-preset")
	app.Screenshot("en/config-triggers-curve")
}

// TestScreenshotBluetoothOff saves the connection screen with Bluetooth off.
func TestScreenshotBluetoothOff(t *testing.T) {
	service := &fakeDeviceService{scanErr: ErrBluetoothDisabled}

	app := startApp(t, service, "en")
	app.WaitFor("id:connect-notice-title", time.Second)
	app.Screenshot("en/connection-bluetooth-off")

	app.Press("id:gamepad-trigger")
	app.WaitFor("id:home-bluetooth-off", time.Second)
	app.Screenshot("en/gamepad-bluetooth-off")
}

// TestScreenshotMobile saves the root screens and editors at phone size.
func TestScreenshotMobile(t *testing.T) {
	app := startApp(t, connectedFakeService(), "en")
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Resize(390, 844)
	app.WaitFor("id:tab-bar", time.Second)
	app.WaitForGone("id:tab-sidebar", time.Second)
	app.Screenshot("en/connection-mobile")

	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)
	app.Screenshot("en/connection-connected-mobile")

	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-options", time.Second)
	app.Screenshot("en/gamepad-mobile")

	app.Press("id:gamepad-configure-mapping")
	app.WaitFor("id:config-sticks-editor", time.Second)
	app.Screenshot("en/config-sticks-mobile")

	app.Press("id:config-buttons-trigger")
	app.WaitFor("id:config-buttons-editor", time.Second)
	app.Screenshot("en/config-buttons-mobile")

	app.Back()
	app.WaitFor("id:gamepad-options", time.Second)
	app.Press("id:settings-trigger")
	app.WaitFor("id:settings-screen", time.Second)
	app.Screenshot("en/settings-mobile")

	app.Press("id:settings-theme")
	app.WaitFor("id:theme-screen", time.Second)
	app.Screenshot("en/theme-mobile")
}

// TestScreenshotTablet saves the connected Gamepad screen with the rail shell.
func TestScreenshotTablet(t *testing.T) {
	app := startApp(t, connectedFakeService(), "en")
	app.WaitFor("text:KeyLinker Pad", time.Second)
	app.Press("label:Connect to KeyLinker Pad")
	app.WaitFor("id:connected", time.Second)
	app.Resize(768, 1024)
	app.WaitFor("id:main-tabs >> id:tab-bar", time.Second)
	app.Press("id:gamepad-trigger")
	app.WaitFor("id:gamepad-options", time.Second)
	app.Screenshot("en/gamepad-tablet")
}
