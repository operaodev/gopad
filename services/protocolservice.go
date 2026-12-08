package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/operaodev/golinker"
)

// ErrNotConnected is returned when a protocol operation needs a connected
// controller.
var ErrNotConnected = errors.New("no controller connected")

// The protocol API uses the shared configuration types. KeyLinker's GoLinker
// types are aliased here so callers do not depend on the implementation
// package.
type (
	KeyCode             = golinker.KeyCode
	ButtonMapping       = golinker.ButtonMapping
	ButtonMappings      = golinker.ButtonMappings
	StickSideSettings   = golinker.StickSideSettings
	StickSettings       = golinker.StickSettings
	TriggerSideSettings = golinker.TriggerSideSettings
	TriggerSettings     = golinker.TriggerSettings
	AnalogCurve         = golinker.AnalogCurve
	AnalogCurvePoint    = golinker.AnalogCurvePoint
	AnalogCurvePreset   = golinker.AnalogCurvePreset
	TurboMode           = golinker.TurboMode
	TurboKey            = golinker.TurboKey
	TurboSettings       = golinker.TurboSettings
	MotorConfig         = golinker.MotorConfig
	Light               = golinker.Light
	MacroStep           = golinker.MacroStep
	MacroLayout         = golinker.MacroLayout
	Macro               = golinker.Macro
)

const (
	KeyA         = golinker.KeyA
	KeyB         = golinker.KeyB
	KeyX         = golinker.KeyX
	KeyY         = golinker.KeyY
	KeyLB        = golinker.KeyLB
	KeyRB        = golinker.KeyRB
	KeyLT        = golinker.KeyLT
	KeyRT        = golinker.KeyRT
	KeySelect    = golinker.KeySelect
	KeyStart     = golinker.KeyStart
	KeyL3        = golinker.KeyL3
	KeyR3        = golinker.KeyR3
	KeyDpadDown  = golinker.KeyDpadDown
	KeyDpadUp    = golinker.KeyDpadUp
	KeyDpadRight = golinker.KeyDpadRight
	KeyDpadLeft  = golinker.KeyDpadLeft
	KeyHome      = golinker.KeyHome
	KeyL3D       = golinker.KeyL3D
	KeyR3D       = golinker.KeyR3D
	KeyL4        = golinker.KeyL4
	KeyR4        = golinker.KeyR4
	KeyL5        = golinker.KeyL5
	KeyR5        = golinker.KeyR5
	KeyML        = golinker.KeyML
	KeyMR        = golinker.KeyMR
	KeySensor    = golinker.KeySensor
	KeyNone      = golinker.KeyNone

	TurboNone      = golinker.TurboNone
	TurboManual    = golinker.TurboManual
	TurboAutomatic = golinker.TurboAutomatic

	AnalogCurvePresetDefault = golinker.AnalogCurvePresetDefault
	AnalogCurvePresetQuick   = golinker.AnalogCurvePresetQuick
	AnalogCurvePresetSlow    = golinker.AnalogCurvePresetSlow
	AnalogCurvePresetSmooth  = golinker.AnalogCurvePresetSmooth
	AnalogCurvePresetFine    = golinker.AnalogCurvePresetFine
	AnalogCurvePresetCustom  = golinker.AnalogCurvePresetCustom
)

// ControllerCapabilities describes what a connected controller exposes.
type ControllerCapabilities struct {
	Protocol Protocol

	VID     string
	PID     string
	Model   int
	Version string

	JoystickLeft  bool
	JoystickRight bool
	Joystick3D    bool

	TriggerLeft  bool
	TriggerRight bool

	Buttons   []KeyCode
	ChangeKey bool

	MotorCount int

	MacroSlots   int
	MacroSlotIDs []int
	MacroNames   []string

	LightZones int

	Turbo     bool
	TurboKeys []KeyCode

	Gyroscope bool
	EQ        bool
	NFC       bool
	NFCZones  int
}

// ControllerConfig is the full controller configuration. A nil section means
// "leave this setting unchanged" when passed to ApplyConfig.
type ControllerConfig struct {
	Buttons  *ButtonMappings
	Sticks   *StickSettings
	Triggers *TriggerSettings
	Turbo    *TurboSettings
	Motors   *MotorConfig
	Lights   []Light
	Macros   []Macro
	// MacroLayout is read-only context for editing macros; ApplyConfig ignores it.
	MacroLayout MacroLayout
}

// FirmwareStatus is the controller's firmware compared with the latest
// published release. Checking it queries the vendor service, so it is separate
// from the local capabilities read.
type FirmwareStatus struct {
	Latest  string
	Updated bool
}

// ProtocolSession is a live configuration session for one controller protocol.
// Implementations are selected from the device's detected Protocol.
type ProtocolSession interface {
	Capabilities(ctx context.Context) (*ControllerCapabilities, error)
	FirmwareStatus(ctx context.Context) (*FirmwareStatus, error)
	ReadConfig(ctx context.Context) (*ControllerConfig, error)
	ApplyConfig(ctx context.Context, cfg ControllerConfig) error
	Close() error
}

// RawRequester is an optional escape hatch for diagnostics and reverse
// engineering. Callers must know the protocol's opcode and payload.
type RawRequester interface {
	RawRequest(ctx context.Context, opcode byte, payload []byte) ([]byte, error)
}

// protocolOpener builds the session for a detected protocol.
type protocolOpener func(context.Context, *trackedDevice) (ProtocolSession, error)

// protocolOpeners is the protocol registry. Add new protocols here; existing
// implementations do not change.
var protocolOpeners = map[Protocol]protocolOpener{
	ProtocolKeyLinker: openKeyLinkerProtocol,
}

// OpenProtocol opens a configuration session for the connected controller.
// The implementation is chosen from the detected protocol.
func (s *DeviceService) OpenProtocol(ctx context.Context) (ProtocolSession, error) {
	s.mu.RLock()
	closed := s.closed
	connected := s.connected
	s.mu.RUnlock()

	if closed {
		return nil, ErrServiceClosed
	}
	if connected == nil {
		return nil, ErrNotConnected
	}

	opener, ok := protocolOpeners[connected.info.Protocol]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedProtocol, connected.info.Protocol)
	}

	s.closeProtocol()
	session, err := opener(ctx, connected)
	if err != nil {
		return nil, err
	}

	s.protocolMu.Lock()
	s.protocol = session
	s.protocolMu.Unlock()
	return session, nil
}

// closeProtocol closes the active protocol session, if any.
func (s *DeviceService) closeProtocol() {
	s.protocolMu.Lock()
	session := s.protocol
	s.protocol = nil
	s.protocolMu.Unlock()
	if session != nil {
		_ = session.Close()
	}
}
