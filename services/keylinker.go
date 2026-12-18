package services

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/operaodev/golinker"
	ble "github.com/simpleble/simplegoble"
)

const keyLinkerNotifyBuffer = 256

func init() {
	registerProtocol(ProtocolKeyLinker, openKeyLinkerProtocol)
}

// keyLinkerTransport adapts the connected SimpleBLE peripheral to GoLinker's
// frame transport.
type keyLinkerTransport struct {
	peripheral     *ble.Peripheral
	serviceUUID    string
	writeCharUUID  string
	notifyCharUUID string
	writeRequest   bool
	serviceUUIDs   []string
	notifications  chan []byte

	mu     sync.RWMutex
	closed bool

	closeOnce sync.Once
}

func newKeyLinkerTransport(peripheral *ble.Peripheral) (*keyLinkerTransport, error) {
	if peripheral == nil {
		return nil, ErrNotConnected
	}

	gatt, err := peripheral.Services()
	if err != nil {
		return nil, fmt.Errorf("read GATT services: %w", err)
	}

	serviceUUIDs := make([]string, 0, len(gatt))
	for _, service := range gatt {
		serviceUUIDs = append(serviceUUIDs, service.UUID)
	}

	var (
		serviceUUID, writeUUID, notifyUUID string
		canWriteRequest, canWriteCommand   bool
		canNotify, canIndicate             bool
	)
	for _, service := range gatt {
		if !golinker.IsCompatibleService(service.UUID) {
			continue
		}

		var (
			serviceWriteUUID, serviceNotifyUUID string
			writeRequest, writeCommand          bool
			notify, indicate                    bool
		)
		for _, characteristic := range service.Characteristics {
			canWrite := characteristic.CanWriteRequest || characteristic.CanWriteCommand
			canRead := characteristic.CanNotify || characteristic.CanIndicate
			if canWrite && (serviceWriteUUID == "" || strings.EqualFold(characteristic.UUID, golinker.WriteCharUUID)) {
				serviceWriteUUID = characteristic.UUID
				writeRequest = characteristic.CanWriteRequest
				writeCommand = characteristic.CanWriteCommand
			}
			if canRead && (serviceNotifyUUID == "" || strings.EqualFold(characteristic.UUID, golinker.NotifyCharUUID)) {
				serviceNotifyUUID = characteristic.UUID
				notify = characteristic.CanNotify
				indicate = characteristic.CanIndicate
			}
		}

		if serviceWriteUUID == "" || serviceNotifyUUID == "" {
			continue
		}
		serviceUUID, writeUUID, notifyUUID = service.UUID, serviceWriteUUID, serviceNotifyUUID
		canWriteRequest, canWriteCommand = writeRequest, writeCommand
		canNotify, canIndicate = notify, indicate
		break
	}

	if !canWriteRequest && !canWriteCommand {
		return nil, fmt.Errorf("%w: KeyLinker write characteristic is not writable", ErrUnsupportedProtocol)
	}
	if !canNotify && !canIndicate {
		return nil, fmt.Errorf("%w: KeyLinker notification characteristic is not readable", ErrUnsupportedProtocol)
	}

	t := &keyLinkerTransport{
		peripheral:     peripheral,
		serviceUUID:    serviceUUID,
		writeCharUUID:  writeUUID,
		notifyCharUUID: notifyUUID,
		writeRequest:   canWriteRequest,
		serviceUUIDs:   serviceUUIDs,
		notifications:  make(chan []byte, keyLinkerNotifyBuffer),
	}
	handler := func(value []byte) { t.deliver(value) }

	if canNotify {
		err = peripheral.Notify(t.serviceUUID, t.notifyCharUUID, handler)
	} else {
		err = peripheral.Indicate(t.serviceUUID, t.notifyCharUUID, handler)
	}
	if err != nil {
		return nil, fmt.Errorf("subscribe to KeyLinker notifications: %w", err)
	}

	return t, nil
}

func (t *keyLinkerTransport) Write(ctx context.Context, frame []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	t.mu.RLock()
	closed := t.closed
	t.mu.RUnlock()
	if closed {
		return golinker.ErrClosed
	}
	if t.writeRequest {
		return t.peripheral.WriteRequest(t.serviceUUID, t.writeCharUUID, frame)
	}
	return t.peripheral.WriteCommand(t.serviceUUID, t.writeCharUUID, frame)
}

func (t *keyLinkerTransport) Notifications() <-chan []byte { return t.notifications }

func (t *keyLinkerTransport) ServiceUUIDs() []string {
	return append([]string(nil), t.serviceUUIDs...)
}

func (t *keyLinkerTransport) deliver(value []byte) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.closed {
		return
	}
	copied := append([]byte(nil), value...)
	select {
	case t.notifications <- copied:
	default:
	}
}

func (t *keyLinkerTransport) Close() error {
	t.closeOnce.Do(func() {
		_ = t.peripheral.Unsubscribe(t.serviceUUID, t.notifyCharUUID)
		t.mu.Lock()
		t.closed = true
		close(t.notifications)
		t.mu.Unlock()
	})
	return nil
}

// keyLinkerSession implements ProtocolSession over a GoLinker device.
type keyLinkerSession struct {
	transport *keyLinkerTransport
	device    *golinker.Device

	capsOnce sync.Once
	caps     *ControllerCapabilities
	capsErr  error

	closeOnce sync.Once
}

func openKeyLinkerProtocol(ctx context.Context, device *trackedDevice) (ProtocolSession, error) {
	if device == nil || device.peripheral == nil {
		return nil, ErrNotConnected
	}

	transport, err := newKeyLinkerTransport(device.peripheral)
	if err != nil {
		return nil, err
	}

	protocol, err := golinker.Open(ctx, transport)
	if err != nil {
		_ = transport.Close()
		return nil, fmt.Errorf("open KeyLinker session: %w", err)
	}

	return &keyLinkerSession{transport: transport, device: protocol}, nil
}

func (s *keyLinkerSession) Close() error {
	s.closeOnce.Do(func() {
		_ = s.device.Close()
		_ = s.transport.Close()
	})
	return nil
}

// RawRequest sends an arbitrary KeyLinker opcode and returns the response
// payload. It is intended for diagnostics, not for normal app code.
func (s *keyLinkerSession) RawRequest(ctx context.Context, opcode byte, payload []byte) ([]byte, error) {
	return s.device.RawRequest(ctx, opcode, payload)
}

func (s *keyLinkerSession) Capabilities(ctx context.Context) (*ControllerCapabilities, error) {
	s.capsOnce.Do(func() {
		s.caps, s.capsErr = s.readCapabilities(ctx)
	})
	if s.capsErr != nil {
		return nil, s.capsErr
	}

	caps := *s.caps
	caps.Buttons = append([]Button(nil), s.caps.Buttons...)
	caps.TurboKeys = append([]Button(nil), s.caps.TurboKeys...)
	caps.MacroSlotIDs = append([]int(nil), s.caps.MacroSlotIDs...)
	caps.MacroNames = append([]string(nil), s.caps.MacroNames...)
	return &caps, nil
}

func (s *keyLinkerSession) readCapabilities(ctx context.Context) (*ControllerCapabilities, error) {
	info, err := s.device.ReadInfo(ctx)
	if err != nil {
		return nil, fmt.Errorf("read device info: %w", err)
	}

	features, err := s.device.ReadCapabilities(ctx)
	if err != nil {
		return nil, fmt.Errorf("read capabilities: %w", err)
	}

	caps := &ControllerCapabilities{
		Protocol:      ProtocolKeyLinker,
		VID:           info.VID,
		PID:           info.PID,
		Model:         info.Model,
		Version:       info.Version,
		JoystickLeft:  features.RockerLeft,
		JoystickRight: features.RockerRight,
		Joystick3D:    features.Rocker3D,
		TriggerLeft:   features.TriggerLeft,
		TriggerRight:  features.TriggerRight,
		ChangeKey:     features.ChangeKey,
		MotorCount:    features.MotorCount,
		MacroSlots:    features.MacroSlots,
		LightZones:    features.LightZones,
		Turbo:         features.Turbo,
		Gyroscope:     features.Sensor || info.Sensor,
		EQ:            features.EQ,
		NFC:           features.NFC,
		NFCZones:      features.NFCZones,
	}

	if features.Trigger && !caps.TriggerLeft && !caps.TriggerRight {
		caps.TriggerLeft, caps.TriggerRight = true, true
	}

	for slot, present := range features.Macros {
		if present {
			caps.MacroSlotIDs = append(caps.MacroSlotIDs, slot)
			caps.MacroNames = append(caps.MacroNames, MacroSlotName(slot))
		}
	}

	if mapping, err := s.device.ReadButtonMapping(ctx); err == nil {
		caps.Buttons = make([]Button, 0, len(mapping.Entries))
		for _, entry := range mapping.Entries {
			caps.Buttons = append(caps.Buttons, fromGoLinkerButton(entry.Input))
		}
	}

	if features.Turbo {
		if turbo, err := s.device.ReadTurboMapping(ctx); err == nil {
			caps.TurboKeys = make([]Button, 0, len(turbo.Entries))
			for _, entry := range turbo.Entries {
				caps.TurboKeys = append(caps.TurboKeys, fromGoLinkerButton(entry.Button))
			}
		}
	}

	return caps, nil
}

// FirmwareStatus returns the latest published firmware for the controller.
// GoLinker starts the lookup in the background when the session opens.
func (s *keyLinkerSession) FirmwareStatus(ctx context.Context) (*FirmwareStatus, error) {
	status, err := s.device.ReadFirmware(ctx)
	if err != nil {
		return nil, fmt.Errorf("check firmware: %w", err)
	}
	return &FirmwareStatus{Latest: status.LatestVersion, Updated: status.Updated}, nil
}

func (s *keyLinkerSession) ReadConfig(ctx context.Context) (*ControllerConfig, error) {
	caps, err := s.Capabilities(ctx)
	if err != nil {
		return nil, err
	}

	config := &ControllerConfig{}
	mapping, err := s.device.ReadButtonMapping(ctx)
	if err != nil {
		return nil, fmt.Errorf("buttons: %w", err)
	}
	buttons := fromGoLinkerButtonMapping(mapping)
	config.Buttons = &buttons

	if caps.JoystickLeft || caps.JoystickRight || caps.Joystick3D {
		sticks, err := s.device.ReadJoysticks(ctx)
		if err != nil {
			return nil, fmt.Errorf("sticks: %w", err)
		}
		converted := fromGoLinkerJoysticks(sticks)
		config.Sticks = &converted
	}
	if caps.TriggerLeft || caps.TriggerRight {
		triggers, err := s.device.ReadTriggers(ctx)
		if err != nil {
			return nil, fmt.Errorf("triggers: %w", err)
		}
		converted := fromGoLinkerTriggers(triggers)
		config.Triggers = &converted
	}
	if caps.Turbo {
		turbo, err := s.device.ReadTurboMapping(ctx)
		if err != nil {
			return nil, fmt.Errorf("turbo: %w", err)
		}
		converted := fromGoLinkerTurboMapping(turbo)
		config.Turbo = &converted
	}
	if caps.MotorCount > 0 {
		vibration, err := s.device.ReadVibration(ctx)
		if err != nil {
			return nil, fmt.Errorf("vibration: %w", err)
		}
		converted := fromGoLinkerVibration(vibration)
		config.Vibration = &converted
	}
	if caps.LightZones > 0 {
		zones, err := s.device.ReadLightingZones(ctx)
		if err != nil {
			return nil, fmt.Errorf("lights: %w", err)
		}
		config.Lights = fromGoLinkerLightingZones(zones)
	}
	if caps.MacroSlots > 0 {
		macros, err := s.device.ReadMacros(ctx)
		if err != nil {
			return nil, fmt.Errorf("macros: %w", err)
		}
		config.Macros = fromGoLinkerMacros(macros)
	}
	return config, nil
}

func (s *keyLinkerSession) ApplyConfig(ctx context.Context, config ControllerConfig) error {
	if config.Buttons != nil {
		if err := s.device.WriteButtonMapping(ctx, toGoLinkerButtonMapping(*config.Buttons)); err != nil {
			return fmt.Errorf("buttons: %w", err)
		}
	}
	if config.Sticks != nil {
		if err := s.device.WriteJoysticks(ctx, toGoLinkerJoysticks(*config.Sticks)); err != nil {
			return fmt.Errorf("sticks: %w", err)
		}
	}
	if config.Triggers != nil {
		if err := s.device.WriteTriggers(ctx, toGoLinkerTriggers(*config.Triggers)); err != nil {
			return fmt.Errorf("triggers: %w", err)
		}
	}
	if config.Turbo != nil {
		if err := s.device.WriteTurboMapping(ctx, toGoLinkerTurboMapping(*config.Turbo)); err != nil {
			return fmt.Errorf("turbo: %w", err)
		}
	}
	if config.Vibration != nil {
		if err := s.device.WriteVibration(ctx, toGoLinkerVibration(*config.Vibration)); err != nil {
			return fmt.Errorf("vibration: %w", err)
		}
	}
	if len(config.Lights) > 0 {
		if err := s.device.WriteLightingZones(ctx, toGoLinkerLightingZones(config.Lights)); err != nil {
			return fmt.Errorf("lights: %w", err)
		}
	}
	for _, macro := range config.Macros {
		if err := s.device.WriteMacro(ctx, toGoLinkerButton(macro.Button), toGoLinkerMacro(macro.Macro)); err != nil {
			name := string(macro.Button)
			if name == "" {
				name = "macro"
			}
			return fmt.Errorf("macro %s: %w", name, err)
		}
	}
	return nil
}
