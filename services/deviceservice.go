// Package services holds the app's device integrations.
package services

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	ble "github.com/simpleble/simplegoble"
)

var (
	// ErrBluetoothDisabled is returned when no Bluetooth adapter is powered on.
	ErrBluetoothDisabled = errors.New("bluetooth is disabled")
	// ErrNoAdapter is returned when the system has no Bluetooth adapter.
	ErrNoAdapter = errors.New("no bluetooth adapter found")
	// ErrDeviceNotFound is returned when the requested device is not in the scan results.
	ErrDeviceNotFound = errors.New("bluetooth device not found")
	// ErrUnsupportedProtocol is returned when a device does not expose a known
	// configuration protocol.
	ErrUnsupportedProtocol = errors.New("unsupported bluetooth protocol")
	// ErrConnectCanceled is returned when CancelConnect aborts a connection.
	ErrConnectCanceled = errors.New("bluetooth connection canceled")
	// ErrServiceClosed is returned when the service was closed and cannot be reused.
	ErrServiceClosed = errors.New("device service is closed")
)

type Protocol string

const (
	ProtocolKeyLinker Protocol = "keylinker"
)

const (
	keyLinkerServiceUUID          = "d7f010e0-660d-46e9-96c3-19c4148bdab5"
	keyLinkerSecondaryServiceUUID = "00010203-0405-0607-0809-0a0b0c0d1912"
)

// serviceProtocols maps a GATT service UUID to the protocol it identifies.
// Add future protocols here; any service UUID not present is treated as an
// unknown protocol and its connection is rejected.
var serviceProtocols = map[string]Protocol{
	keyLinkerServiceUUID:          ProtocolKeyLinker,
	keyLinkerSecondaryServiceUUID: ProtocolKeyLinker,
}

// Device is a snapshot of a discovered Bluetooth Low Energy device.
type Device struct {
	Identifier  string
	Address     string
	RSSI        int16
	Connectable bool
	Protocol    Protocol
}

// GetProtocol returns the detected configuration protocol and whether the
// device is compatible with a known one. An empty protocol means the device
// has not been identified yet.
func (d Device) GetProtocol() (Protocol, bool) {
	return d.Protocol, d.Protocol != ""
}

type trackedDevice struct {
	info       Device
	peripheral *ble.Peripheral
	lastProbe  time.Time
}

// detectProtocol returns the first known configuration protocol exposed by the
// given GATT services.
func detectProtocol(services []ble.Service) (Protocol, bool) {
	for _, service := range services {
		if protocol, ok := serviceProtocols[strings.ToLower(service.UUID)]; ok {
			return protocol, true
		}
	}
	return "", false
}

// sortDevices puts devices with a known protocol first, then sorts by signal
// strength and address.
func sortDevices(devices []Device) {
	sort.Slice(devices, func(i, j int) bool {
		_, knownI := devices[i].GetProtocol()
		_, knownJ := devices[j].GetProtocol()
		if knownI != knownJ {
			return knownI
		}
		if devices[i].RSSI != devices[j].RSSI {
			return devices[i].RSSI > devices[j].RSSI
		}
		return devices[i].Address < devices[j].Address
	})
}

// DeviceService powers on the Bluetooth adapter, scans for peripherals, and keeps
// the discovered devices so the app can connect to one of them.
//
// The service is safe for concurrent use. Callback setters may be called at any
// time; callbacks are invoked outside the service lock, so they may call back
// into the service. Keep callbacks short because they run on SimpleBLE's event
// goroutine.
type DeviceService struct {
	initMu sync.Mutex // serializes Enable and Close

	mu          sync.RWMutex
	adapter     *ble.Adapter
	devices     map[string]*trackedDevice
	connected   *trackedDevice
	scanning    bool
	closed      bool
	lastRefresh time.Time
	onFound     func(Device)
	onChanged   func([]Device)
	onConnected func(Device)
	onDisc      func(Device)
	onBluetooth func(bool)

	bluetoothOn bool

	connectMu sync.Mutex // serializes Connect/Disconnect
	cancelMu  sync.Mutex // guards connectCanceled
	// connectCanceled asks the in-flight Connect to abort. It is separate
	// from connectMu because CancelConnect must not wait for Connect.
	connectCanceled bool

	protocolMu sync.Mutex
	protocol   ProtocolSession
}

// NewDeviceService creates an idle service. Call Enable before scanning.
func NewDeviceService() *DeviceService {
	return &DeviceService{devices: make(map[string]*trackedDevice)}
}

// SetOnDeviceFound sets the callback invoked when a new device is discovered.
func (s *DeviceService) SetOnDeviceFound(fn func(Device)) {
	s.mu.Lock()
	s.onFound = fn
	s.mu.Unlock()
}

// SetOnDevicesChanged sets the callback invoked with the full device list
// whenever a device is discovered or its advertisement is updated.
func (s *DeviceService) SetOnDevicesChanged(fn func([]Device)) {
	s.mu.Lock()
	s.onChanged = fn
	s.mu.Unlock()
}

// SetOnConnected sets the callback invoked after a successful connection.
func (s *DeviceService) SetOnConnected(fn func(Device)) {
	s.mu.Lock()
	s.onConnected = fn
	s.mu.Unlock()
}

// SetOnDisconnected sets the callback invoked when the connected device drops
// the link or Disconnect is called.
func (s *DeviceService) SetOnDisconnected(fn func(Device)) {
	s.mu.Lock()
	s.onDisc = fn
	s.mu.Unlock()
}

// SetOnBluetoothChanged sets the callback invoked when the adapter powers on
// or off.
func (s *DeviceService) SetOnBluetoothChanged(fn func(bool)) {
	s.mu.Lock()
	s.onBluetooth = fn
	s.mu.Unlock()
}

// BluetoothEnabled reports whether the Bluetooth adapter is powered on.
func (s *DeviceService) BluetoothEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.bluetoothOn
}

// setBluetoothEnabled records the adapter's power state and notifies the app
// when it changes.
func (s *DeviceService) setBluetoothEnabled(enabled bool) {
	s.mu.Lock()
	if s.closed || s.bluetoothOn == enabled {
		s.mu.Unlock()
		return
	}
	s.bluetoothOn = enabled
	fn := s.onBluetooth
	s.mu.Unlock()
	if fn != nil {
		fn(enabled)
	}
}

// Enable initializes SimpleBLE, picks the first available adapter, and requests
// that Bluetooth be powered on. It is safe to call more than once.
func (s *DeviceService) Enable() error {
	s.initMu.Lock()
	defer s.initMu.Unlock()

	s.mu.RLock()
	if s.closed {
		s.mu.RUnlock()
		return ErrServiceClosed
	}
	adapter := s.adapter
	s.mu.RUnlock()

	if adapter != nil {
		if powered, err := adapter.IsPowered(); err == nil && powered {
			s.setBluetoothEnabled(true)
			return nil
		}
		if err := powerOn(adapter); err == nil {
			s.setBluetoothEnabled(true)
			return nil
		}
		// The previous adapter cannot be powered on; release it before trying
		// the enumeration again.
		_ = adapter.Close()
		s.mu.Lock()
		s.adapter = nil
		s.scanning = false
		s.mu.Unlock()
		s.setBluetoothEnabled(false)
	}

	adapters, err := ble.GetAdapters()
	if err != nil {
		s.setBluetoothEnabled(false)
		return fmt.Errorf("list bluetooth adapters: %w", err)
	}
	if len(adapters) == 0 {
		s.setBluetoothEnabled(false)
		return ErrNoAdapter
	}

	// Prefer an adapter that is already powered.
	chosen := adapters[0]
	for _, a := range adapters {
		if powered, err := a.IsPowered(); err == nil && powered {
			chosen = a
			break
		}
	}
	for _, a := range adapters {
		if a != chosen {
			_ = a.Close()
		}
	}

	if err := powerOn(chosen); err != nil {
		_ = chosen.Close()
		s.setBluetoothEnabled(false)
		if errors.Is(err, ErrBluetoothDisabled) {
			return err
		}
		return fmt.Errorf("power on bluetooth: %w", err)
	}

	if err := chosen.SetCallbackOnPowerOn(func() { s.setBluetoothEnabled(true) }); err != nil {
		_ = chosen.Close()
		s.setBluetoothEnabled(false)
		return fmt.Errorf("register power on callback: %w", err)
	}
	if err := chosen.SetCallbackOnPowerOff(func() { s.setBluetoothEnabled(false) }); err != nil {
		_ = chosen.Close()
		s.setBluetoothEnabled(false)
		return fmt.Errorf("register power off callback: %w", err)
	}
	if err := chosen.SetCallbackOnScanFound(s.handleScanFound); err != nil {
		_ = chosen.Close()
		s.setBluetoothEnabled(false)
		return fmt.Errorf("register scan callback: %w", err)
	}
	// Advertisement updates carry a new owned handle; handle them so RSSI and
	// names stay fresh.
	if err := chosen.SetCallbackOnScanUpdated(s.handleScanUpdated); err != nil {
		_ = chosen.Close()
		s.setBluetoothEnabled(false)
		return fmt.Errorf("register scan update callback: %w", err)
	}

	s.mu.Lock()
	s.adapter = chosen
	s.mu.Unlock()
	s.setBluetoothEnabled(true)
	return nil
}

// powerOn requests power and waits briefly for the adapter to report it.
func powerOn(adapter *ble.Adapter) error {
	if powered, err := adapter.IsPowered(); err == nil && powered {
		return nil
	}

	powerErr := adapter.PowerOn() // some backends do nothing here

	deadline := time.Now().Add(5 * time.Second)
	for {
		powered, err := adapter.IsPowered()
		if err == nil && powered {
			return nil
		}
		if time.Now().After(deadline) {
			if powerErr != nil && !errors.Is(powerErr, ble.OperationNotSupported) {
				return fmt.Errorf("%w: %v", ErrBluetoothDisabled, powerErr)
			}
			return ErrBluetoothDisabled
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// Scan scans for the given duration and blocks until it ends. A duration of
// zero or less uses five seconds. Results are also delivered through
// SetOnDeviceFound and SetOnDevicesChanged.
func (s *DeviceService) Scan(duration time.Duration) error {
	if err := s.Enable(); err != nil {
		return err
	}
	if duration <= 0 {
		duration = 5 * time.Second
	}

	s.refreshKnownDevices()

	s.mu.Lock()
	if s.scanning {
		s.mu.Unlock()
		return nil
	}
	adapter := s.adapter
	if adapter == nil {
		s.mu.Unlock()
		return ErrBluetoothDisabled
	}
	s.scanning = true
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		s.scanning = false
		s.mu.Unlock()
	}()

	if err := adapter.ScanFor(duration); err != nil {
		return fmt.Errorf("scan: %w", err)
	}
	return nil
}

// StartScan begins scanning without blocking. Call StopScan to end it.
func (s *DeviceService) StartScan() error {
	if err := s.Enable(); err != nil {
		return err
	}

	s.refreshKnownDevices()

	s.mu.Lock()
	if s.scanning {
		s.mu.Unlock()
		return nil
	}
	adapter := s.adapter
	s.mu.Unlock()
	if adapter == nil {
		return ErrBluetoothDisabled
	}

	if err := adapter.ScanStart(); err != nil {
		return fmt.Errorf("start scan: %w", err)
	}

	s.mu.Lock()
	s.scanning = true
	s.mu.Unlock()
	return nil
}

// StopScan stops an active scan. It is a no-op when not scanning.
func (s *DeviceService) StopScan() error {
	s.mu.Lock()
	adapter := s.adapter
	scanning := s.scanning
	s.scanning = false
	s.mu.Unlock()

	if adapter == nil || !scanning {
		return nil
	}
	if err := adapter.ScanStop(); err != nil {
		return fmt.Errorf("stop scan: %w", err)
	}
	return nil
}

// IsScanning reports whether StartScan is active.
func (s *DeviceService) IsScanning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.scanning
}

// Devices returns the discovered devices sorted by signal strength (strongest
// first). The returned slice is a copy and may be retained.
func (s *DeviceService) Devices() []Device {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snapshotLocked()
}

func (s *DeviceService) snapshotLocked() []Device {
	devices := make([]Device, 0, len(s.devices))
	for _, d := range s.devices {
		devices = append(devices, d.info)
	}
	sortDevices(devices)
	return devices
}

// ConnectedDevice returns the currently connected device, if any.
func (s *DeviceService) ConnectedDevice() (Device, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.connected == nil {
		return Device{}, false
	}
	return s.connected.info, true
}

// CancelConnect asks the in-flight Connect to abort. Connect returns
// ErrConnectCanceled after it can release the peripheral. It does not wait for
// Connect, so it is safe to call from the app's UI goroutine.
func (s *DeviceService) CancelConnect() {
	s.cancelMu.Lock()
	s.connectCanceled = true
	s.cancelMu.Unlock()
}

// takeConnectCanceled reports and clears a pending cancellation request.
func (s *DeviceService) takeConnectCanceled() bool {
	s.cancelMu.Lock()
	canceled := s.connectCanceled
	s.connectCanceled = false
	s.cancelMu.Unlock()
	return canceled
}

// clearConnectCanceled drops a request that arrived too late to abort.
func (s *DeviceService) clearConnectCanceled() {
	s.cancelMu.Lock()
	s.connectCanceled = false
	s.cancelMu.Unlock()
}

// deviceForConnect returns the tracked device for address, rejecting it before
// any connection attempt when it has no known configuration protocol.
func (s *DeviceService) deviceForConnect(address string) (*trackedDevice, error) {
	s.mu.RLock()
	closed := s.closed
	device := s.devices[address]
	s.mu.RUnlock()

	if closed {
		return nil, ErrServiceClosed
	}
	if device == nil {
		return nil, fmt.Errorf("%w: %s", ErrDeviceNotFound, address)
	}

	info := device.info
	if _, ok := info.GetProtocol(); !ok {
		return nil, fmt.Errorf("%w: %q (%s)", ErrUnsupportedProtocol, info.Identifier, address)
	}
	return device, nil
}

// Connect connects to the discovered device with the given address, discovers
// its GATT services, and only accepts it when a known configuration protocol
// is present. A device whose advertisement does not expose a known protocol is
// rejected before any connection is attempted. It blocks until the connection
// attempt finishes.
func (s *DeviceService) Connect(address string) error {
	// Reject unsupported devices first, before powering on the adapter or
	// connecting. This is the common case for unrelated nearby devices.
	if _, err := s.deviceForConnect(address); err != nil {
		return err
	}
	if s.takeConnectCanceled() {
		return ErrConnectCanceled
	}
	// A cancellation requested during this attempt must be seen by the checks
	// below; one still pending after it ends belongs to no attempt.
	defer s.clearConnectCanceled()

	if err := s.Enable(); err != nil {
		return err
	}
	if s.takeConnectCanceled() {
		return ErrConnectCanceled
	}

	s.connectMu.Lock()
	defer s.connectMu.Unlock()

	// The device may have gone or changed while the adapter was powering on.
	device, err := s.deviceForConnect(address)
	if err != nil {
		return err
	}
	if s.takeConnectCanceled() {
		return ErrConnectCanceled
	}

	info := device.info
	if err := device.peripheral.SetCallbackOnDisconnected(func() {
		s.mu.Lock()
		current := s.connected == device
		disconnected := device.info
		if current {
			s.connected = nil
		}
		s.mu.Unlock()
		if current {
			s.emitDisconnected(disconnected)
		}
	}); err != nil {
		return fmt.Errorf("register disconnected callback: %w", err)
	}

	wasConnected, err := device.peripheral.IsConnected()
	if err != nil {
		wasConnected = false
	}
	if !wasConnected {
		if err := device.peripheral.Connect(); err != nil {
			return fmt.Errorf("connect to %q: %w", info.Identifier, err)
		}
	}
	if s.takeConnectCanceled() {
		_ = device.peripheral.Disconnect()
		return ErrConnectCanceled
	}

	services, err := device.peripheral.Services()
	if err != nil {
		if !wasConnected {
			_ = device.peripheral.Disconnect()
		}
		return fmt.Errorf("discover services for %q: %w", info.Identifier, err)
	}
	if s.takeConnectCanceled() {
		_ = device.peripheral.Disconnect()
		return ErrConnectCanceled
	}

	protocol, ok := detectProtocol(services)
	if !ok {
		// The advertisement may have identified the protocol already even when
		// the backend does not expose every service after connecting.
		s.mu.RLock()
		protocol, ok = device.info.GetProtocol()
		s.mu.RUnlock()
	}
	if !ok {
		_ = device.peripheral.Disconnect()
		return fmt.Errorf("%w: %q (%s)", ErrUnsupportedProtocol, info.Identifier, address)
	}
	if s.takeConnectCanceled() {
		_ = device.peripheral.Disconnect()
		return ErrConnectCanceled
	}

	s.setConnected(device, protocol)
	if s.takeConnectCanceled() {
		_ = device.peripheral.Disconnect()
		s.mu.Lock()
		if s.connected == device {
			s.connected = nil
		}
		s.mu.Unlock()
		return ErrConnectCanceled
	}

	s.mu.RLock()
	connected := device.info
	s.mu.RUnlock()
	s.emitConnected(connected)
	return nil
}

func (s *DeviceService) setConnected(device *trackedDevice, protocol Protocol) {
	s.mu.Lock()
	if protocol != "" {
		device.info.Protocol = protocol
	}
	s.connected = device
	snapshot := s.snapshotLocked()
	onChanged := s.onChanged
	s.mu.Unlock()

	if onChanged != nil {
		onChanged(snapshot)
	}
}

func (s *DeviceService) emitConnected(device Device) {
	s.mu.RLock()
	fn := s.onConnected
	s.mu.RUnlock()
	if fn != nil {
		fn(device)
	}
}

func (s *DeviceService) emitDisconnected(device Device) {
	s.protocolMu.Lock()
	session := s.protocol
	s.protocol = nil
	s.protocolMu.Unlock()
	if session != nil {
		go func() { _ = session.Close() }()
	}

	s.mu.RLock()
	fn := s.onDisc
	s.mu.RUnlock()
	if fn != nil {
		fn(device)
	}
}

// Disconnect drops the active connection. It is a no-op when disconnected.
func (s *DeviceService) Disconnect() error {
	s.connectMu.Lock()
	defer s.connectMu.Unlock()

	s.mu.RLock()
	device := s.connected
	s.mu.RUnlock()
	if device == nil {
		return nil
	}

	if err := device.peripheral.Disconnect(); err != nil {
		return fmt.Errorf("disconnect: %w", err)
	}

	s.mu.Lock()
	current := s.connected == device
	info := device.info
	if current {
		s.connected = nil
	}
	s.mu.Unlock()
	if current {
		s.emitDisconnected(info)
	}
	return nil
}

// Close stops scanning, disconnects, releases every peripheral handle, and
// closes the adapter. The service cannot be reused after Close.
func (s *DeviceService) Close() error {
	s.initMu.Lock()
	defer s.initMu.Unlock()

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	s.bluetoothOn = false
	adapter := s.adapter
	s.adapter = nil
	s.scanning = false
	connected := s.connected
	s.connected = nil
	devices := make([]*trackedDevice, 0, len(s.devices))
	for _, d := range s.devices {
		devices = append(devices, d)
	}
	s.devices = make(map[string]*trackedDevice)
	s.mu.Unlock()

	s.closeProtocol()
	if connected != nil && connected.peripheral != nil {
		_ = connected.peripheral.Disconnect()
	}
	for _, d := range devices {
		if d != nil && d.peripheral != nil {
			_ = d.peripheral.Close()
		}
	}
	if adapter != nil {
		_ = adapter.ScanStop()
		_ = adapter.SetCallbackOnPowerOn(nil)
		_ = adapter.SetCallbackOnPowerOff(nil)
		_ = adapter.SetCallbackOnScanFound(nil)
		_ = adapter.SetCallbackOnScanUpdated(nil)
		_ = adapter.Close()
	}
	return nil
}

func (s *DeviceService) handleScanFound(peripheral *ble.Peripheral) {
	s.storeDevice(peripheral)
}

func (s *DeviceService) handleScanUpdated(peripheral *ble.Peripheral) {
	s.storeDevice(peripheral)
}

// refreshKnownDevices adds already connected or paired peripherals to the
// device list. Paired controllers often stop advertising, so scanning alone
// cannot find them.
func (s *DeviceService) refreshKnownDevices() {
	s.mu.Lock()
	if s.closed || time.Since(s.lastRefresh) < 2*time.Second {
		s.mu.Unlock()
		return
	}
	s.lastRefresh = time.Now()
	adapter := s.adapter
	s.mu.Unlock()
	if adapter == nil {
		return
	}

	if connected, err := adapter.GetConnectedPeripherals(); err == nil {
		for _, peripheral := range connected {
			s.rememberPeripheral(peripheral, true)
		}
	}
	if paired, err := adapter.GetPairedPeripherals(); err == nil {
		for _, peripheral := range paired {
			s.rememberPeripheral(peripheral, false)
		}
	}
}

func (s *DeviceService) rememberPeripheral(peripheral *ble.Peripheral, connected bool) {
	if peripheral == nil {
		return
	}
	info, err := readDevice(peripheral)
	if err != nil {
		_ = peripheral.Close()
		return
	}

	protocol, known := s.protocolForAddress(info.Address)
	if !known {
		if services, svcErr := peripheral.Services(); svcErr == nil {
			protocol, known = detectProtocol(services)
		}
	}
	if !known && !connected && shouldProbePeripheral(info.Identifier) {
		protocol, known = s.probePeripheral(peripheral)
	}

	if known {
		s.storeDeviceWithProtocol(peripheral, protocol)
		return
	}
	s.storeDevice(peripheral)
}

func (s *DeviceService) protocolForAddress(address string) (Protocol, bool) {
	s.mu.RLock()
	device := s.devices[address]
	s.mu.RUnlock()
	if device == nil {
		return "", false
	}
	return device.info.GetProtocol()
}

// probePeripheral connects briefly to discover the GATT services and then
// disconnects again. connectMu serializes it with Connect and Disconnect.
func (s *DeviceService) probePeripheral(peripheral *ble.Peripheral) (Protocol, bool) {
	s.connectMu.Lock()
	defer s.connectMu.Unlock()
	return identifyPeripheral(peripheral)
}

func identifyPeripheral(peripheral *ble.Peripheral) (Protocol, bool) {
	if services, err := peripheral.Services(); err == nil {
		if protocol, ok := detectProtocol(services); ok {
			return protocol, true
		}
	}

	connected, _ := peripheral.IsConnected()
	if connected {
		return "", false
	}
	if err := peripheral.Connect(); err != nil {
		return "", false
	}
	defer func() {
		_ = peripheral.Disconnect()
	}()

	services, err := peripheral.Services()
	if err != nil {
		return "", false
	}
	return detectProtocol(services)
}

func shouldProbePeripheral(name string) bool {
	upper := strings.ToUpper(strings.TrimSpace(name))
	return strings.HasSuffix(upper, "_APP") ||
		strings.Contains(upper, "KEYLINKER") ||
		strings.Contains(upper, "GAMEPAD") ||
		strings.Contains(upper, "CONTROLLER")
}

func (s *DeviceService) storeDevice(peripheral *ble.Peripheral) {
	s.storeDeviceWithProtocol(peripheral, "")
}

func (s *DeviceService) storeDeviceWithProtocol(peripheral *ble.Peripheral, detected Protocol) {
	if peripheral == nil {
		return
	}
	info, err := readDevice(peripheral)
	if err != nil {
		_ = peripheral.Close()
		return
	}

	key := info.Address
	if key == "" {
		key = info.Identifier
	}

	// Detect the protocol from advertised services without connecting. Probes
	// are throttled because advertisement updates can arrive very frequently.
	s.mu.RLock()
	existing := s.devices[key]
	knownProtocol, known := Protocol(""), false
	shouldProbe := detected == ""
	if existing != nil {
		knownProtocol, known = existing.info.GetProtocol()
		shouldProbe = shouldProbe && !known && time.Since(existing.lastProbe) >= 2*time.Second
	}
	s.mu.RUnlock()

	if detected != "" {
		info.Protocol = detected
	} else if shouldProbe {
		if services, svcErr := peripheral.Services(); svcErr == nil {
			if protocol, ok := detectProtocol(services); ok {
				info.Protocol = protocol
			}
		}
	} else if known {
		info.Protocol = knownProtocol
	}

	var duplicate *ble.Peripheral
	added := false
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		_ = peripheral.Close()
		return
	}
	if existing, ok := s.devices[key]; ok {
		// Keep a protocol detected by an earlier advertisement or Connect.
		if info.Protocol == "" {
			info.Protocol = existing.info.Protocol
		}
		existing.info = info
		existing.lastProbe = time.Now()
		duplicate = peripheral
	} else {
		s.devices[key] = &trackedDevice{info: info, peripheral: peripheral, lastProbe: time.Now()}
		added = true
	}
	onFound := s.onFound
	onChanged := s.onChanged
	snapshot := s.snapshotLocked()
	s.mu.Unlock()

	if duplicate != nil {
		_ = duplicate.Close()
	}
	if added && onFound != nil {
		onFound(info)
	}
	if onChanged != nil {
		onChanged(snapshot)
	}
}

func readDevice(peripheral *ble.Peripheral) (Device, error) {
	address, err := peripheral.Address()
	if err != nil {
		return Device{}, fmt.Errorf("read device address: %w", err)
	}
	identifier, err := peripheral.Identifier()
	if err != nil {
		return Device{}, fmt.Errorf("read device name: %w", err)
	}
	rssi, _ := peripheral.RSSI()
	connectable, _ := peripheral.IsConnectable()
	return Device{
		Identifier:  identifier,
		Address:     address,
		RSSI:        rssi,
		Connectable: connectable,
	}, nil
}
