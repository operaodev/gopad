// Package keylinker adapts golinker's KeyLinker protocol to the
// controller.Session contract. It is the only GoPad package allowed to import
// github.com/operaodev/golinker.
package keylinker

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/operaodev/golinker"
	"github.com/operaodev/gopad/internal/controller"
)

// GATT identifiers used to discover KeyLinker controllers and their transport
// characteristics.
const (
	ServiceUUID          = golinker.ServiceUUID
	WriteCharUUID        = golinker.WriteCharUUID
	NotifyCharUUID       = golinker.NotifyCharUUID
	SecondaryServiceUUID = golinker.SecondaryServiceUUID
)

// IsCompatibleService reports whether a service UUID belongs to a KeyLinker
// controller.
func IsCompatibleService(uuid string) bool {
	return golinker.IsCompatibleService(uuid)
}

// ManufacturerCompanyID is the Bluetooth SIG company identifier advertised by
// KeyLinker firmware (manufacturer data "ue" on the G6V2).
const ManufacturerCompanyID uint16 = 0x6c42

// IsCompatibleManufacturer reports whether an advertisement company ID belongs
// to KeyLinker firmware.
func IsCompatibleManufacturer(companyID uint16) bool {
	return companyID == ManufacturerCompanyID
}

// ErrClosed is returned when the transport has been closed.
var ErrClosed = golinker.ErrClosed

// Transport is the already-connected notification channel required by Open.
// NSGo's BLE transport satisfies it structurally.
type Transport interface {
	Write(ctx context.Context, frame []byte) error
	Notifications() <-chan []byte
	ServiceUUIDs() []string
}

// Open connects to a KeyLinker controller and returns the neutral session.
func Open(ctx context.Context, transport Transport) (controller.Session, error) {
	if transport == nil {
		return nil, controller.ErrNotConnected
	}
	device, err := golinker.Open(ctx, transport)
	if err != nil {
		return nil, classify("open", err)
	}
	return &session{device: device}, nil
}

type session struct {
	device *golinker.Device

	infoOnce sync.Once
	info     controller.Info
	infoErr  error

	capsOnce sync.Once
	caps     *controller.Capabilities
	capsErr  error
}

func (s *session) Close() error {
	if s == nil || s.device == nil {
		return nil
	}
	return s.device.Close()
}

func (s *session) Info(ctx context.Context) (controller.Info, error) {
	s.infoOnce.Do(func() {
		info, err := s.device.ReadInfo(ctx)
		if err != nil {
			s.infoErr = classify("read info", err)
			return
		}
		s.info = controller.Info{
			VID:     info.VID,
			PID:     info.PID,
			Model:   info.Model,
			Version: info.Version,
			Sensor:  info.Sensor,
		}
	})
	return s.info, s.infoErr
}

func (s *session) Capabilities(ctx context.Context) (*controller.Capabilities, error) {
	s.capsOnce.Do(func() {
		s.caps, s.capsErr = s.readCapabilities(ctx)
	})
	if s.capsErr != nil {
		return nil, s.capsErr
	}
	return cloneCapabilities(s.caps), nil
}

func (s *session) readCapabilities(ctx context.Context) (*controller.Capabilities, error) {
	info, err := s.Info(ctx)
	if err != nil {
		return nil, err
	}
	features, err := s.device.ReadCapabilities(ctx)
	if err != nil {
		return nil, classify("read capabilities", err)
	}
	caps := &controller.Capabilities{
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
	// Keep the identity fields available to the UI without a separate lookup.
	caps.Buttons = nil
	if features.Trigger && !caps.TriggerLeft && !caps.TriggerRight {
		caps.TriggerLeft, caps.TriggerRight = true, true
	}
	slotIDs := make([]int, 0)
	slotNames := make([]string, 0)
	infos := make([]controller.MacroSlotInfo, 0)
	hasSlotFlags := len(features.Macros) > 0
	if hasSlotFlags {
		for slot, present := range features.Macros {
			if !present {
				continue
			}
			name := macroSlotName(slot)
			button := macroSlotButton(slot)
			slotIDs = append(slotIDs, slot)
			slotNames = append(slotNames, name)
			infos = append(infos, controller.MacroSlotInfo{
				ID:       slot,
				Name:     name,
				Button:   controller.Button(button),
				Writable: button != "",
			})
		}
	} else if features.MacroSlots > 0 {
		for slot := 0; slot < features.MacroSlots && slot < 8; slot++ {
			button := macroSlotButton(slot)
			name := macroSlotName(slot)
			slotIDs = append(slotIDs, slot)
			slotNames = append(slotNames, name)
			infos = append(infos, controller.MacroSlotInfo{
				ID:       slot,
				Name:     name,
				Button:   controller.Button(button),
				Writable: button != "",
			})
		}
	}
	caps.MacroSlotIDs = slotIDs
	caps.MacroNames = slotNames
	caps.MacroInfos = infos
	if mapping, err := s.device.ReadButtonMapping(ctx); err == nil {
		caps.Buttons = make([]controller.Button, 0, len(mapping.Entries))
		for _, entry := range mapping.Entries {
			caps.Buttons = append(caps.Buttons, controller.Button(entry.Input))
		}
	}
	if features.Turbo {
		if turbo, err := s.device.ReadTurboMapping(ctx); err == nil {
			caps.TurboKeys = make([]controller.Button, 0, len(turbo.Entries))
			for _, entry := range turbo.Entries {
				caps.TurboKeys = append(caps.TurboKeys, controller.Button(entry.Button))
			}
		}
	}
	return caps, nil
}

func (s *session) ReadSections(ctx context.Context, sections []controller.SectionID) ([]controller.Value, error) {
	values := make([]controller.Value, 0, len(sections))
	for _, section := range sections {
		value, err := s.readSection(ctx, section)
		if err != nil {
			return nil, err
		}
		if value != nil {
			values = append(values, value)
		}
	}
	return values, nil
}

func (s *session) readSection(ctx context.Context, section controller.SectionID) (controller.Value, error) {
	switch section {
	case controller.SectionButtons:
		mapping, err := s.device.ReadButtonMapping(ctx)
		if err != nil {
			return nil, classify("buttons", err)
		}
		return fromButtonMapping(mapping), nil
	case controller.SectionSticks:
		sticks, err := s.device.ReadJoysticks(ctx)
		if err != nil {
			return nil, classify("sticks", err)
		}
		return fromJoysticks(sticks), nil
	case controller.SectionTriggers:
		triggers, err := s.device.ReadTriggers(ctx)
		if err != nil {
			return nil, classify("triggers", err)
		}
		return fromTriggers(triggers), nil
	case controller.SectionTurbo:
		turbo, err := s.device.ReadTurboMapping(ctx)
		if err != nil {
			return nil, classify("turbo", err)
		}
		return fromTurboMapping(turbo), nil
	case controller.SectionVibration:
		vibration, err := s.device.ReadVibration(ctx)
		if err != nil {
			return nil, classify("vibration", err)
		}
		return fromVibration(vibration), nil
	case controller.SectionLighting:
		zones, err := s.device.ReadLightingZones(ctx)
		if err != nil {
			return nil, classify("lights", err)
		}
		return &controller.LightingZones{Entries: fromLightingSlice(zones.Entries)}, nil
	case controller.SectionMacros:
		macros, err := s.device.ReadMacros(ctx)
		if err != nil {
			return nil, classify("macros", err)
		}
		caps, _ := s.Capabilities(ctx)
		return fromMacros(macros, caps), nil
	default:
		return nil, controller.Wrap(controller.KindUnsupported, "read section", fmt.Errorf("unsupported section %q", section))
	}
}

func (s *session) Write(ctx context.Context, value controller.Value) error {
	if value == nil {
		return controller.Wrap(controller.KindInvalid, "write", errors.New("nil value"))
	}
	switch typed := value.(type) {
	case *controller.ButtonMapping:
		return classify("buttons", s.device.WriteButtonMapping(ctx, toButtonMapping(typed)))
	case *controller.Joysticks:
		return classify("sticks", s.device.WriteJoysticks(ctx, toJoysticks(typed)))
	case *controller.Triggers:
		return classify("triggers", s.device.WriteTriggers(ctx, toTriggers(typed)))
	case *controller.TurboMapping:
		return classify("turbo", s.device.WriteTurboMapping(ctx, toTurboMapping(typed)))
	case *controller.Vibration:
		return classify("vibration", s.device.WriteVibration(ctx, toVibration(typed)))
	case *controller.LightingZones:
		return classify("lights", s.device.WriteLightingZones(ctx, golinker.LightingZones{Entries: toLightingSlice(typed.Entries)}))
	case *controller.MacroSlot:
		button := macroSlotButton(typed.Slot)
		if button == "" {
			button = golinker.Button(typed.Button)
		}
		if button == "" {
			return controller.Wrap(controller.KindUnsupported, "macro", fmt.Errorf("macro slot %d is not writable", typed.Slot))
		}
		converted := toMacro(typed.Macro)
		return classify("macro", s.device.WriteMacro(ctx, button, converted))
	default:
		return controller.Wrap(controller.KindUnsupported, "write", fmt.Errorf("unsupported value %T", value))
	}
}

func (s *session) FirmwareStatus(ctx context.Context) (*controller.FirmwareStatus, error) {
	status, err := s.device.ReadFirmware(ctx)
	if err != nil {
		return nil, classify("firmware", err)
	}
	return &controller.FirmwareStatus{
		LatestVersion: status.LatestVersion,
		Updated:       status.Updated,
	}, nil
}

func classify(op string, err error) error {
	if err == nil {
		return nil
	}
	kind := controller.KindInternal
	switch {
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		kind = controller.KindTimeout
	case errors.Is(err, golinker.ErrClosed):
		kind = controller.KindNotConnected
	case errors.Is(err, golinker.ErrIncompatible):
		kind = controller.KindUnsupported
	case strings.Contains(strings.ToLower(err.Error()), "not available"),
		strings.Contains(strings.ToLower(err.Error()), "does not expose"):
		kind = controller.KindUnsupported
	case strings.Contains(strings.ToLower(err.Error()), "invalid"),
		strings.Contains(strings.ToLower(err.Error()), "must be"):
		kind = controller.KindInvalid
	}
	return controller.Wrap(kind, op, err)
}

func cloneCapabilities(caps *controller.Capabilities) *controller.Capabilities {
	if caps == nil {
		return nil
	}
	out := *caps
	out.Buttons = append([]controller.Button(nil), caps.Buttons...)
	out.TurboKeys = append([]controller.Button(nil), caps.TurboKeys...)
	out.MacroSlotIDs = append([]int(nil), caps.MacroSlotIDs...)
	out.MacroNames = append([]string(nil), caps.MacroNames...)
	out.MacroInfos = append([]controller.MacroSlotInfo(nil), caps.MacroInfos...)
	return &out
}

func macroSlotButton(slot int) golinker.Button {
	switch slot {
	case 0:
		return golinker.ButtonA
	case 1:
		return golinker.ButtonB
	case 2:
		return golinker.ButtonX
	case 3:
		return golinker.ButtonY
	default:
		return ""
	}
}

func macroSlotName(slot int) string {
	switch slot {
	case 0, 1, 2, 3, 4, 5:
		return fmt.Sprintf("M%d", slot+1)
	case 6:
		return "ML"
	case 7:
		return "MR"
	default:
		return fmt.Sprintf("macro-%d", slot)
	}
}

func fromButtonMapping(in golinker.ButtonMapping) *controller.ButtonMapping {
	out := &controller.ButtonMapping{Entries: make([]controller.ButtonMappingEntry, len(in.Entries))}
	for i, entry := range in.Entries {
		out.Entries[i] = controller.ButtonMappingEntry{
			Input:  controller.Button(entry.Input),
			Output: controller.Button(entry.Output),
		}
	}
	return out
}

func toButtonMapping(in *controller.ButtonMapping) golinker.ButtonMapping {
	out := golinker.ButtonMapping{Entries: make([]golinker.ButtonMappingEntry, len(in.Entries))}
	for i, entry := range in.Entries {
		out.Entries[i] = golinker.ButtonMappingEntry{
			Input:  golinker.Button(entry.Input),
			Output: golinker.Button(entry.Output),
		}
	}
	return out
}

func fromJoysticks(in golinker.Joysticks) *controller.Joysticks {
	return &controller.Joysticks{
		Left:     fromJoystickSide(in.Left),
		Right:    fromJoystickSide(in.Right),
		Exchange: in.Exchange,
	}
}

func fromJoystickSide(in golinker.JoystickSide) controller.JoystickSide {
	return controller.JoystickSide{
		Center:   in.Center,
		Range:    in.Range,
		Curve:    controller.AnalogCurve(in.Curve),
		ReverseX: in.ReverseX,
		ReverseY: in.ReverseY,
	}
}

func toJoysticks(in *controller.Joysticks) golinker.Joysticks {
	return golinker.Joysticks{
		Left:     toJoystickSide(in.Left),
		Right:    toJoystickSide(in.Right),
		Exchange: in.Exchange,
	}
}

func toJoystickSide(in controller.JoystickSide) golinker.JoystickSide {
	return golinker.JoystickSide{
		Center:   in.Center,
		Range:    in.Range,
		Curve:    golinker.AnalogCurve(in.Curve),
		ReverseX: in.ReverseX,
		ReverseY: in.ReverseY,
	}
}

func fromTriggers(in golinker.Triggers) *controller.Triggers {
	return &controller.Triggers{
		Left:     fromTriggerSide(in.Left),
		Right:    fromTriggerSide(in.Right),
		Exchange: in.Exchange,
	}
}

func fromTriggerSide(in golinker.TriggerSide) controller.TriggerSide {
	return controller.TriggerSide{
		Center: in.Center,
		Range:  in.Range,
		Curve:  controller.AnalogCurve(in.Curve),
	}
}

func toTriggers(in *controller.Triggers) golinker.Triggers {
	return golinker.Triggers{
		Left:     toTriggerSide(in.Left),
		Right:    toTriggerSide(in.Right),
		Exchange: in.Exchange,
	}
}

func toTriggerSide(in controller.TriggerSide) golinker.TriggerSide {
	return golinker.TriggerSide{
		Center: in.Center,
		Range:  in.Range,
		Curve:  golinker.AnalogCurve(in.Curve),
	}
}

func fromTurboMapping(in golinker.TurboMapping) *controller.TurboMapping {
	out := &controller.TurboMapping{
		Entries: make([]controller.TurboMappingEntry, len(in.Entries)),
		Speed:   controller.TurboSpeed(in.Speed),
	}
	for i, entry := range in.Entries {
		out.Entries[i] = controller.TurboMappingEntry{
			Button: controller.Button(entry.Button),
			Mode:   controller.TurboMode(entry.Mode),
		}
	}
	return out
}

func toTurboMapping(in *controller.TurboMapping) golinker.TurboMapping {
	out := golinker.TurboMapping{
		Entries: make([]golinker.TurboMappingEntry, len(in.Entries)),
		Speed:   golinker.TurboSpeed(in.Speed),
	}
	for i, entry := range in.Entries {
		out.Entries[i] = golinker.TurboMappingEntry{
			Button: golinker.Button(entry.Button),
			Mode:   golinker.TurboMode(entry.Mode),
		}
	}
	return out
}

func fromVibration(in golinker.Vibration) *controller.Vibration {
	out := &controller.Vibration{
		Motors:           make([]controller.Motor, len(in.Motors)),
		ShutdownAfter:    in.ShutdownAfter,
		ShutdownInfinite: in.ShutdownInfinite,
	}
	for i, motor := range in.Motors {
		out.Motors[i] = controller.Motor{Percent: motor.Percent}
	}
	return out
}

func toVibration(in *controller.Vibration) golinker.Vibration {
	out := golinker.Vibration{
		Motors:           make([]golinker.Motor, len(in.Motors)),
		ShutdownAfter:    in.ShutdownAfter,
		ShutdownInfinite: in.ShutdownInfinite,
	}
	for i, motor := range in.Motors {
		out.Motors[i] = golinker.Motor{Percent: motor.Percent}
	}
	return out
}

func fromLightingSlice(in []golinker.Lighting) []controller.Lighting {
	out := make([]controller.Lighting, len(in))
	for i, entry := range in {
		out[i] = controller.Lighting{
			Color:      controller.RGB{R: entry.Color.R, G: entry.Color.G, B: entry.Color.B},
			Breathing:  entry.Breathing,
			Brightness: entry.Brightness,
			Speed:      entry.Speed,
		}
	}
	return out
}

func toLightingSlice(in []controller.Lighting) []golinker.Lighting {
	out := make([]golinker.Lighting, len(in))
	for i, entry := range in {
		out[i] = golinker.Lighting{
			Color:      golinker.RGB{R: entry.Color.R, G: entry.Color.G, B: entry.Color.B},
			Breathing:  entry.Breathing,
			Brightness: entry.Brightness,
			Speed:      entry.Speed,
		}
	}
	return out
}

func fromMacros(in golinker.Macros, caps *controller.Capabilities) *controller.Macros {
	infos := []controller.MacroSlotInfo(nil)
	if caps != nil {
		infos = caps.MacroInfos
	}
	out := &controller.Macros{Entries: make([]controller.MacroSlot, 0, len(in.Entries))}
	for index, entry := range in.Entries {
		slot := index
		button := controller.Button(entry.Button)
		if index < len(infos) {
			slot = infos[index].ID
			if infos[index].Button != "" {
				button = infos[index].Button
			}
		} else if mapped, ok := slotForButton(entry.Button); ok {
			slot = mapped
		}
		out.Entries = append(out.Entries, controller.MacroSlot{
			Slot:   slot,
			Button: button,
			Macro:  fromMacro(entry.Macro),
		})
	}
	return out
}

func fromMacro(in golinker.Macro) controller.Macro {
	out := controller.Macro{
		Loop:   in.Loop,
		Repeat: in.Repeat,
		Steps:  make([]controller.MacroStep, len(in.Steps)),
	}
	for i, step := range in.Steps {
		buttons := make([]controller.Button, len(step.Buttons))
		for j, button := range step.Buttons {
			buttons[j] = controller.Button(button)
		}
		out.Steps[i] = controller.MacroStep{
			Duration:   step.Duration,
			Pause:      step.Pause,
			Buttons:    buttons,
			LeftStick:  controller.StickDirection(step.LeftStick),
			RightStick: controller.StickDirection(step.RightStick),
		}
	}
	return out
}

func toMacro(in controller.Macro) golinker.Macro {
	out := golinker.Macro{
		Loop:   in.Loop,
		Repeat: in.Repeat,
		Steps:  make([]golinker.MacroStep, len(in.Steps)),
	}
	for i, step := range in.Steps {
		buttons := make([]golinker.Button, len(step.Buttons))
		for j, button := range step.Buttons {
			buttons[j] = golinker.Button(button)
		}
		out.Steps[i] = golinker.MacroStep{
			Duration:   step.Duration,
			Pause:      step.Pause,
			Buttons:    buttons,
			LeftStick:  golinker.StickDirection(step.LeftStick),
			RightStick: golinker.StickDirection(step.RightStick),
		}
	}
	return out
}

func slotForButton(button golinker.Button) (int, bool) {
	switch button {
	case golinker.ButtonA:
		return 0, true
	case golinker.ButtonB:
		return 1, true
	case golinker.ButtonX:
		return 2, true
	case golinker.ButtonY:
		return 3, true
	default:
		return 0, false
	}
}
