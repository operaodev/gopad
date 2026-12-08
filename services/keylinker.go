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

// keyLinkerTransport adapts the connected SimpleBLE peripheral to GoLinker's
// frame transport.
type keyLinkerTransport struct {
	peripheral    *ble.Peripheral
	writeRequest  bool
	notifications chan []byte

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

	var canWriteRequest, canWriteCommand, canNotify, canIndicate bool
	for _, service := range gatt {
		if !strings.EqualFold(service.UUID, golinker.ServiceUUID) {
			continue
		}

		for _, characteristic := range service.Characteristics {
			switch {
			case strings.EqualFold(characteristic.UUID, golinker.WriteCharUUID):
				canWriteRequest = characteristic.CanWriteRequest
				canWriteCommand = characteristic.CanWriteCommand
			case strings.EqualFold(characteristic.UUID, golinker.NotifyCharUUID):
				canNotify = characteristic.CanNotify
				canIndicate = characteristic.CanIndicate
			}
		}
	}

	if !canWriteRequest && !canWriteCommand {
		return nil, fmt.Errorf("%w: KeyLinker write characteristic is not writable", ErrUnsupportedProtocol)
	}
	if !canNotify && !canIndicate {
		return nil, fmt.Errorf("%w: KeyLinker notification characteristic is not readable", ErrUnsupportedProtocol)
	}

	t := &keyLinkerTransport{
		peripheral:    peripheral,
		writeRequest:  canWriteRequest,
		notifications: make(chan []byte, keyLinkerNotifyBuffer),
	}
	handler := func(value []byte) { t.deliver(value) }

	if canNotify {
		err = peripheral.Notify(golinker.ServiceUUID, golinker.NotifyCharUUID, handler)
	} else {
		err = peripheral.Indicate(golinker.ServiceUUID, golinker.NotifyCharUUID, handler)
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
		return t.peripheral.WriteRequest(golinker.ServiceUUID, golinker.WriteCharUUID, frame)
	}
	return t.peripheral.WriteCommand(golinker.ServiceUUID, golinker.WriteCharUUID, frame)
}

func (t *keyLinkerTransport) Notifications() <-chan []byte { return t.notifications }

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
		_ = t.peripheral.Unsubscribe(golinker.ServiceUUID, golinker.NotifyCharUUID)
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

	configMu      sync.Mutex
	cachedButtons *golinker.ButtonMappings
	cachedTurbo   *golinker.TurboSettings

	layoutOnce sync.Once
	layout     golinker.MacroLayout
	layoutErr  error

	closeOnce sync.Once
}

func cloneButtonMappings(in *golinker.ButtonMappings) *golinker.ButtonMappings {
	if in == nil {
		return nil
	}
	out := *in
	out.Physical = append([]golinker.KeyCode(nil), in.Physical...)
	out.Pairs = append([]golinker.ButtonMapping(nil), in.Pairs...)
	return &out
}

func cloneTurboSettings(in *golinker.TurboSettings) *golinker.TurboSettings {
	if in == nil {
		return nil
	}
	out := *in
	out.Supported = append([]golinker.KeyCode(nil), in.Supported...)
	out.Keys = append([]golinker.TurboKey(nil), in.Keys...)
	return &out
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
	caps.Buttons = append([]KeyCode(nil), s.caps.Buttons...)
	caps.TurboKeys = append([]KeyCode(nil), s.caps.TurboKeys...)
	caps.MacroSlotIDs = append([]int(nil), s.caps.MacroSlotIDs...)
	caps.MacroNames = append([]string(nil), s.caps.MacroNames...)
	return &caps, nil
}

func (s *keyLinkerSession) readCapabilities(ctx context.Context) (*ControllerCapabilities, error) {
	info, err := s.device.Info(ctx)
	if err != nil {
		return nil, fmt.Errorf("read device info: %w", err)
	}

	features, err := s.device.Capabilities(ctx)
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
			caps.MacroNames = append(caps.MacroNames, golinker.MacroSlotName(slot))
		}
	}

	if mappings, err := s.device.ReadButtonMappings(ctx); err == nil {
		caps.Buttons = append([]KeyCode(nil), mappings.Physical...)
		s.configMu.Lock()
		s.cachedButtons = cloneButtonMappings(mappings)
		s.configMu.Unlock()
	}

	if features.Turbo {
		if turbo, err := s.device.ReadTurboSettings(ctx); err == nil {
			caps.TurboKeys = append([]KeyCode(nil), turbo.Supported...)
			s.configMu.Lock()
			s.cachedTurbo = cloneTurboSettings(turbo)
			s.configMu.Unlock()
		}
	}

	return caps, nil
}

// FirmwareStatus queries the vendor service for the latest published firmware.
func (s *keyLinkerSession) FirmwareStatus(ctx context.Context) (*FirmwareStatus, error) {
	status, err := s.device.CheckFirmware(ctx)
	if err != nil {
		return nil, fmt.Errorf("check firmware: %w", err)
	}
	return &FirmwareStatus{Latest: status.LatestVersion, Updated: status.Updated}, nil
}

func (s *keyLinkerSession) macroLayout(ctx context.Context) (golinker.MacroLayout, error) {
	s.layoutOnce.Do(func() {
		s.layout, s.layoutErr = s.device.ReadMacroLayout(ctx)
	})
	if s.layoutErr != nil {
		return nil, s.layoutErr
	}
	return s.layout, nil
}

func (s *keyLinkerSession) ReadConfig(ctx context.Context) (*ControllerConfig, error) {
	caps, err := s.Capabilities(ctx)
	if err != nil {
		return nil, err
	}

	s.configMu.Lock()
	buttons := cloneButtonMappings(s.cachedButtons)
	turbo := cloneTurboSettings(s.cachedTurbo)
	s.configMu.Unlock()

	config := &ControllerConfig{}
	if buttons != nil {
		config.Buttons = buttons
	} else if config.Buttons, err = s.device.ReadButtonMappings(ctx); err != nil {
		return nil, fmt.Errorf("buttons: %w", err)
	}
	if caps.JoystickLeft || caps.JoystickRight || caps.Joystick3D {
		if config.Sticks, err = s.device.ReadStickSettings(ctx); err != nil {
			return nil, fmt.Errorf("sticks: %w", err)
		}
	}
	if caps.TriggerLeft || caps.TriggerRight {
		if config.Triggers, err = s.device.ReadTriggerSettings(ctx); err != nil {
			return nil, fmt.Errorf("triggers: %w", err)
		}
	}
	if caps.Turbo {
		if turbo != nil {
			config.Turbo = turbo
		} else if config.Turbo, err = s.device.ReadTurboSettings(ctx); err != nil {
			return nil, fmt.Errorf("turbo: %w", err)
		}
	}
	motors, err := s.device.ReadMotorConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("motors: %w", err)
	}
	config.Motors = &motors
	if caps.LightZones > 0 {
		if config.Lights, err = s.device.ReadLights(ctx); err != nil {
			return nil, fmt.Errorf("lights: %w", err)
		}
	}
	if caps.MacroSlots > 0 {
		layout, err := s.macroLayout(ctx)
		if err != nil {
			return nil, fmt.Errorf("macros: %w", err)
		}
		config.MacroLayout = append(MacroLayout(nil), layout...)
		slots := caps.MacroSlotIDs
		if len(slots) == 0 {
			for slot := 0; slot < caps.MacroSlots && slot < 8; slot++ {
				slots = append(slots, slot)
			}
		}
		for _, slot := range slots {
			raw, err := s.device.ReadMacroRaw(ctx, slot)
			if err != nil {
				continue
			}
			macro, err := golinker.ParseMacro(raw, layout)
			if err != nil || len(macro.Steps) == 0 {
				continue
			}
			macro.Slot = slot
			config.Macros = append(config.Macros, macro)
		}
	}
	return config, nil
}

func (s *keyLinkerSession) ApplyConfig(ctx context.Context, config ControllerConfig) error {
	if config.Buttons != nil {
		if err := s.device.WriteButtonMappings(ctx, *config.Buttons); err != nil {
			return fmt.Errorf("buttons: %w", err)
		}
		s.configMu.Lock()
		s.cachedButtons = nil
		s.configMu.Unlock()
	}
	if config.Sticks != nil {
		sticks := *config.Sticks
		if sticks.Raw == [15]byte{} {
			if current, err := s.device.ReadStickSettings(ctx); err == nil {
				sticks.Raw = current.Raw
			}
		}
		if err := s.device.WriteStickSettings(ctx, sticks); err != nil {
			return fmt.Errorf("sticks: %w", err)
		}
	}
	if config.Triggers != nil {
		triggers := *config.Triggers
		if triggers.Raw == [15]byte{} {
			if current, err := s.device.ReadTriggerSettings(ctx); err == nil {
				triggers.Raw = current.Raw
			}
		}
		if err := s.device.WriteTriggerSettings(ctx, triggers); err != nil {
			return fmt.Errorf("triggers: %w", err)
		}
	}
	if config.Turbo != nil {
		turbo := *config.Turbo
		if turbo.Raw == [14]byte{} {
			if current, err := s.device.ReadTurboSettings(ctx); err == nil {
				turbo.Raw = current.Raw
			}
		}
		if err := s.device.WriteTurboSettings(ctx, turbo); err != nil {
			return fmt.Errorf("turbo: %w", err)
		}
		s.configMu.Lock()
		s.cachedTurbo = nil
		s.configMu.Unlock()
	}
	if config.Motors != nil {
		if err := s.device.WriteMotorConfig(ctx, *config.Motors); err != nil {
			return fmt.Errorf("motors: %w", err)
		}
	}
	if len(config.Lights) > 0 {
		if err := s.device.WriteLights(ctx, config.Lights); err != nil {
			return fmt.Errorf("lights: %w", err)
		}
	}
	if len(config.Macros) > 0 {
		var layout golinker.MacroLayout
		for _, macro := range config.Macros {
			macroLayout := macro.Layout
			if len(macroLayout) == 0 {
				if len(layout) == 0 {
					var err error
					if layout, err = s.macroLayout(ctx); err != nil {
						return fmt.Errorf("macros: %w", err)
					}
				}
				macroLayout = layout
			}
			if err := s.device.WriteMacro(ctx, macro, macroLayout); err != nil {
				return fmt.Errorf("macro %s: %w", golinker.MacroSlotName(macro.Slot), err)
			}
		}
	}
	return nil
}
