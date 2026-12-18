//go:build windows

package services

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/gamepad"
	"golang.org/x/sys/windows"
)

// Windows only exposes XInput controllers through NSGo's gamepad package. A
// Switch Pro connected over Bluetooth is a plain HID gamepad instead, so the
// input service reads its 0x30 input report directly from the HID API.
//
// The SetupAPI/HID plumbing mirrors golinker's internal hardware-test reader.

var (
	hidDLL         = windows.NewLazySystemDLL("hid.dll")
	setupapi       = windows.NewLazySystemDLL("setupapi.dll")
	kernel32       = windows.NewLazySystemDLL("kernel32.dll")
	procCancelIoEx = kernel32.NewProc("CancelIoEx")

	procGetAttrs      = hidDLL.NewProc("HidD_GetAttributes")
	procGetPrep       = hidDLL.NewProc("HidD_GetPreparsedData")
	procFreePrep      = hidDLL.NewProc("HidD_FreePreparsedData")
	procGetCaps       = hidDLL.NewProc("HidP_GetCaps")
	procGetProduct    = hidDLL.NewProc("HidD_GetProductString")
	procSetOutReport  = hidDLL.NewProc("HidD_SetOutputReport")
	procEnumIf        = setupapi.NewProc("SetupDiEnumDeviceInterfaces")
	procGetInterface  = setupapi.NewProc("SetupDiGetDeviceInterfaceDetailW")
	procGetClassDevs  = setupapi.NewProc("SetupDiGetClassDevsW")
	procDestroyDevice = setupapi.NewProc("SetupDiDestroyDeviceInfoList")
	hidDeviceGUID     = windows.GUID{Data1: 0x4d1e55b2, Data2: 0xf16f, Data3: 0x11cf, Data4: [8]byte{0x88, 0xcb, 0x00, 0x11, 0x11, 0x00, 0x00, 0x30}}

	hidInterfaceDetail = uint32(8)
	hidShareRead       = uint32(0x00000001)
	hidShareWrite      = uint32(0x00000002)
	hidOpenExisting    = uint32(3)
	hidInvalidHandle   = ^uintptr(0)
	hidpStatusSuccess  = uintptr(0x00110000)
	hidPresent         = uint32(0x00000002)
	hidDeviceInterface = uint32(0x00000010)
	hidGenericRead     = uint32(0x80000000)
	hidGenericWrite    = uint32(0x40000000)

	switchStickCenter   = float32(2048)
	switchStickDeadzone = float32(0.12)
)

type inputPlatform struct {
	source hidPadSource
}

func (p *inputPlatform) pads(connectedName string) []gamepad.Pad {
	return p.source.pads(connectedName)
}

func (p *inputPlatform) family() gamepad.Family {
	p.source.mu.Lock()
	defer p.source.mu.Unlock()
	if p.source.reader == nil {
		return gamepad.FamilyGeneric
	}
	return p.source.pad.Family
}

func (p *inputPlatform) motion() (ControllerMotion, bool) {
	p.source.mu.Lock()
	defer p.source.mu.Unlock()
	if !p.source.havePad {
		return ControllerMotion{}, false
	}
	return p.source.motion, true
}

func (p *inputPlatform) hasRumble() bool { return p.source.hasRumble() }

func (p *inputPlatform) rumble(left, right float64, duration time.Duration) error {
	return p.source.rumble(left, right, duration)
}

func (p *inputPlatform) close() {
	p.source.close()
}

func (s *hidPadSource) close() {
	s.mu.Lock()
	reader := s.reader
	s.reader = nil
	s.havePad = false
	s.motion = ControllerMotion{}
	s.motionBias = ControllerMotion{}
	s.motionLast = ControllerMotion{}
	s.motionCalibrated = false
	s.mu.Unlock()
	if reader != nil {
		go reader.close()
	}
}

type hidDeviceAttributes struct {
	Size          uint32
	VendorID      uint16
	ProductID     uint16
	VersionNumber uint16
}

type hidDeviceCaps struct {
	Usage                     uint16
	UsagePage                 uint16
	InputReportByteLength     uint16
	OutputReportByteLength    uint16
	FeatureReportByteLength   uint16
	Reserved                  [17]uint16
	NumberLinkCollectionNodes uint32
	NumberInputButtonCaps     uint32
	NumberInputValueCaps      uint32
	NumberInputDataIndices    uint32
	NumberOutputButtonCaps    uint32
	NumberOutputValueCaps     uint32
	NumberOutputDataIndices   uint32
	NumberFeatureButtonCaps   uint32
	NumberFeatureValueCaps    uint32
	NumberFeatureDataIndices  uint32
}

type hidInterfaceData struct {
	Size               uint32
	InterfaceClassGUID windows.GUID
	Flags              uint32
	Reserved           uintptr
}

type hidCandidate struct {
	path      string
	name      string
	vendorID  uint16
	productID uint16
	inputLen  int
	outputLen int
	usagePage uint16
	usage     uint16
}

type hidReader struct {
	handle    windows.Handle
	inputLen  int
	outputLen int
	reports   chan []byte
	done      chan struct{}
	writeMu   sync.Mutex
	closeOnce sync.Once
}

type hidPadSource struct {
	mu        sync.Mutex
	reader    *hidReader
	pad       gamepad.Pad
	motion    ControllerMotion
	havePad   bool
	opening   bool
	openedAt  time.Time
	lastError time.Time
	// Gyroscope bias is learned from the first still samples, so a controller
	// at rest reads close to zero like Steam instead of its factory offset.
	motionBias       ControllerMotion
	motionLast       ControllerMotion
	motionCalibrated bool
}

func (s *hidPadSource) pads(connectedName string) []gamepad.Pad {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.reader == nil {
		if s.opening || time.Since(s.lastError) < 2*time.Second {
			return nil
		}
		// Opening the HID collection can take a few frames (or block on a busy
		// handle), so never do it on the UI thread.
		s.opening = true
		go s.openAsync(connectedName)
		return nil
	}
	if !s.havePad {
		// A device that never sends a 0x30 report is not a Switch controller;
		// release it and let the next pass try another collection. Closing the
		// handle can wait for a pending ReadFile, so it must not run on the UI
		// thread.
		if time.Since(s.openedAt) > 3*time.Second {
			reader := s.reader
			s.reader = nil
			s.lastError = time.Now()
			go reader.close()
		}
		return nil
	}
	return []gamepad.Pad{s.pad}
}

func (s *hidPadSource) openAsync(connectedName string) {
	err := s.open(connectedName)
	s.mu.Lock()
	s.opening = false
	if err != nil {
		s.lastError = time.Now()
	}
	s.mu.Unlock()
}

func (s *hidPadSource) open(connectedName string) error {
	name := strings.ToLower(strings.TrimSpace(connectedName))
	wantedNintendo := gamepad.DetectFamily(0, 0, connectedName) == gamepad.FamilyNintendo
	candidates, err := enumerateHIDGamepads()
	if err != nil {
		return err
	}
	best := -1
	var chosen *hidCandidate
	for i := range candidates {
		c := &candidates[i]
		if c.inputLen <= 0 {
			continue
		}
		score := 0
		if name != "" && (strings.Contains(strings.ToLower(c.name), name) || strings.Contains(name, strings.ToLower(c.name))) {
			score += 2
		}
		if c.vendorID == nintendoVendorID && c.productID == nintendoProProductID {
			// The Windows product string for a Switch Pro is "Wireless Gamepad",
			// which does not match the Bluetooth name. Trust the USB identity.
			score += 5
		} else if wantedNintendo && c.usagePage == 1 && (c.usage == 4 || c.usage == 5 || c.usage == 8) {
			score++
		}
		if score == 0 {
			continue
		}
		if chosen == nil || score > best {
			best = score
			chosen = c
		}
	}
	if chosen == nil {
		return fmt.Errorf("gopad: no HID gamepad matches %q", connectedName)
	}
	reader, err := openHIDCandidate(*chosen)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.reader = reader
	s.openedAt = time.Now()
	s.motion = ControllerMotion{}
	s.motionBias = ControllerMotion{}
	s.motionLast = ControllerMotion{}
	s.motionCalibrated = false
	s.pad = gamepad.Pad{
		ID:        -2,
		Name:      chosen.name,
		VendorID:  chosen.vendorID,
		ProductID: chosen.productID,
		Family:    gamepad.DetectFamily(chosen.vendorID, chosen.productID, chosen.name),
	}
	s.mu.Unlock()
	go s.readLoop(reader)
	return nil
}

func (s *hidPadSource) readLoop(reader *hidReader) {
	for data := range reader.reports {
		if pad, ok := switchProPad(data); ok {
			motion, _ := switchProMotion(data)
			s.mu.Lock()
			pad.ID = s.pad.ID
			pad.Name = s.pad.Name
			pad.VendorID = s.pad.VendorID
			pad.ProductID = s.pad.ProductID
			pad.Family = s.pad.Family
			s.pad = pad
			s.motion = s.calibrateMotion(motion)
			s.havePad = true
			s.mu.Unlock()
		}
	}
	reader.close()
	s.mu.Lock()
	if s.reader == reader {
		s.reader = nil
		s.havePad = false
		s.motion = ControllerMotion{}
		s.motionBias = ControllerMotion{}
		s.motionLast = ControllerMotion{}
		s.motionCalibrated = false
	}
	s.mu.Unlock()
}

// calibrateMotion subtracts the learned gyroscope bias. The first sample seeds
// the bias, and still samples adjust it slowly so the reading settles at zero
// while the controller is at rest. The caller holds s.mu.
func (s *hidPadSource) calibrateMotion(raw ControllerMotion) ControllerMotion {
	if !s.motionCalibrated {
		s.motionBias = raw
		s.motionLast = raw
		s.motionCalibrated = true
		return ControllerMotion{}
	}
	still := motionDelta(raw.GyroX, s.motionLast.GyroX) < 1.5 &&
		motionDelta(raw.GyroY, s.motionLast.GyroY) < 1.5 &&
		motionDelta(raw.GyroZ, s.motionLast.GyroZ) < 1.5
	if still {
		s.motionBias.GyroX = s.motionBias.GyroX*0.9 + raw.GyroX*0.1
		s.motionBias.GyroY = s.motionBias.GyroY*0.9 + raw.GyroY*0.1
		s.motionBias.GyroZ = s.motionBias.GyroZ*0.9 + raw.GyroZ*0.1
	}
	s.motionLast = raw
	return ControllerMotion{
		GyroX: raw.GyroX - s.motionBias.GyroX,
		GyroY: raw.GyroY - s.motionBias.GyroY,
		GyroZ: raw.GyroZ - s.motionBias.GyroZ,
	}
}

func motionDelta(a, b float32) float32 {
	return float32(math.Abs(float64(a - b)))
}

func enumerateHIDGamepads() ([]hidCandidate, error) {
	info, _, err := procGetClassDevs.Call(uintptr(unsafe.Pointer(&hidDeviceGUID)), 0, 0, uintptr(hidPresent|hidDeviceInterface))
	if info == hidInvalidHandle || info == 0 {
		return nil, fmt.Errorf("gopad: enumerate HID devices: %w", err)
	}
	defer procDestroyDevice.Call(info)

	var out []hidCandidate
	for index := uint32(0); ; index++ {
		data := hidInterfaceData{Size: uint32(unsafe.Sizeof(hidInterfaceData{}))}
		ok, _, _ := procEnumIf.Call(info, 0, uintptr(unsafe.Pointer(&hidDeviceGUID)), uintptr(index), uintptr(unsafe.Pointer(&data)))
		if ok == 0 {
			break
		}
		var required uint32
		_, _, _ = procGetInterface.Call(info, uintptr(unsafe.Pointer(&data)), 0, 0, uintptr(unsafe.Pointer(&required)), 0)
		if required == 0 {
			continue
		}
		buf := make([]byte, required)
		detailSize := hidInterfaceDetail
		if unsafe.Sizeof(uintptr(0)) == 4 {
			detailSize = 6
		}
		*(*uint32)(unsafe.Pointer(&buf[0])) = detailSize
		ok, _, _ = procGetInterface.Call(info, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&buf[0])), uintptr(required), 0, 0)
		if ok == 0 {
			continue
		}
		devicePath := windows.UTF16PtrToString((*uint16)(unsafe.Pointer(&buf[4])))
		if devicePath == "" {
			continue
		}
		handle, err := windows.CreateFile(windows.StringToUTF16Ptr(devicePath), hidGenericRead|hidGenericWrite, hidShareRead|hidShareWrite, nil, hidOpenExisting, 0, 0)
		if err != nil {
			continue
		}
		var attrs hidDeviceAttributes
		attrs.Size = uint32(unsafe.Sizeof(attrs))
		okAttrs, _, _ := procGetAttrs.Call(uintptr(handle), uintptr(unsafe.Pointer(&attrs)))
		var prep uintptr
		okPrep, _, _ := procGetPrep.Call(uintptr(handle), uintptr(unsafe.Pointer(&prep)))
		var caps hidDeviceCaps
		okCaps := uintptr(0)
		if okPrep != 0 && prep != 0 {
			okCaps, _, _ = procGetCaps.Call(prep, uintptr(unsafe.Pointer(&caps)))
			procFreePrep.Call(prep)
		}
		product := hidProductString(handle)
		windows.CloseHandle(handle)
		if okAttrs == 0 || okCaps != hidpStatusSuccess || caps.InputReportByteLength == 0 {
			continue
		}
		out = append(out, hidCandidate{
			path: devicePath, name: product,
			vendorID: attrs.VendorID, productID: attrs.ProductID,
			inputLen: int(caps.InputReportByteLength), outputLen: int(caps.OutputReportByteLength),
			usagePage: caps.UsagePage, usage: caps.Usage,
		})
	}
	return out, nil
}

func hidProductString(handle windows.Handle) string {
	buf := make([]uint16, 128)
	ok, _, _ := procGetProduct.Call(uintptr(handle), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if ok == 0 {
		return ""
	}
	return strings.TrimSpace(windows.UTF16ToString(buf))
}

func openHIDCandidate(candidate hidCandidate) (*hidReader, error) {
	handle, err := windows.CreateFile(windows.StringToUTF16Ptr(candidate.path), hidGenericRead|hidGenericWrite, hidShareRead|hidShareWrite, nil, hidOpenExisting, 0, 0)
	if err != nil {
		return nil, fmt.Errorf("gopad: open HID gamepad: %w", err)
	}
	reader := &hidReader{
		handle:    handle,
		inputLen:  candidate.inputLen,
		outputLen: candidate.outputLen,
		reports:   make(chan []byte, 32),
		done:      make(chan struct{}),
	}
	go reader.readLoop()
	return reader, nil
}

func (r *hidReader) readLoop() {
	defer close(r.reports)
	buf := make([]byte, r.inputLen)
	for {
		var n uint32
		if err := windows.ReadFile(r.handle, buf, &n, nil); err != nil || n == 0 {
			return
		}
		data := append([]byte(nil), buf[:n]...)
		select {
		case r.reports <- data:
		case <-r.done:
			return
		default:
		}
	}
}

func (r *hidReader) close() {
	r.closeOnce.Do(func() {
		close(r.done)
		// CancelIoEx unblocks the pending ReadFile before CloseHandle waits on it.
		_, _, _ = procCancelIoEx.Call(uintptr(r.handle), 0)
		_ = windows.CloseHandle(r.handle)
	})
}

func (r *hidReader) write(data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("gopad: empty HID report")
	}
	size := r.outputLen
	if size < len(data) {
		size = len(data)
	}
	buf := make([]byte, size)
	copy(buf, data)
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	var wrote uint32
	writeErr := windows.WriteFile(r.handle, buf, &wrote, nil)
	if writeErr == nil {
		return nil
	}
	// Some Windows HID stacks reject WriteFile for output reports but accept
	// HidD_SetOutputReport.
	ok, _, setErr := procSetOutReport.Call(uintptr(r.handle), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if ok != 0 {
		return nil
	}
	return fmt.Errorf("gopad: write HID report: %v; HidD_SetOutputReport: %v", writeErr, setErr)
}

// rumble sends the Switch Pro HD-rumble output report to the HID handle the
// input reader already owns.
func (s *hidPadSource) rumble(left, right float64, duration time.Duration) error {
	s.mu.Lock()
	reader := s.reader
	havePad := s.havePad
	s.mu.Unlock()
	if reader == nil || !havePad {
		return fmt.Errorf("gopad: no HID gamepad for rumble")
	}
	left = clampUnitFloat(left)
	right = clampUnitFloat(right)
	leftData := encodeRumble(left)
	rightData := encodeRumble(right)
	deadline := time.Now().Add(duration)
	var seq byte
	for time.Now().Before(deadline) {
		buf := make([]byte, 49)
		buf[0], buf[1] = 0x10, seq
		copy(buf[2:6], leftData[:])
		copy(buf[6:10], rightData[:])
		if err := reader.write(buf); err != nil {
			return err
		}
		seq++
		time.Sleep(40 * time.Millisecond)
	}
	neutral := make([]byte, 49)
	neutral[0], neutral[1] = 0x10, seq
	copy(neutral[2:6], []byte{0x00, 0x01, 0x40, 0x40})
	copy(neutral[6:10], []byte{0x00, 0x01, 0x40, 0x40})
	return reader.write(neutral)
}

func (s *hidPadSource) hasRumble() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.reader != nil && s.havePad
}

func encodeRumble(amplitude float64) [4]byte {
	if amplitude <= 0 {
		return [4]byte{0x00, 0x01, 0x40, 0x40}
	}
	if amplitude >= 0.6 {
		return [4]byte{0x28, 0x88, 0x60, 0x60}
	}
	if amplitude >= 0.3 {
		return [4]byte{0x40, 0x40, 0x40, 0x40}
	}
	return [4]byte{0x00, 0x01, 0x80, 0x40}
}

func clampUnitFloat(value float64) float64 {
	return min(max(value, 0), 1)
}

// switchProPad decodes a standard 0x30 Switch Pro input report.
func switchProPad(data []byte) (gamepad.Pad, bool) {
	if len(data) < 12 || data[0] != 0x30 {
		return gamepad.Pad{}, false
	}
	right, shared, left := data[3], data[4], data[5]

	button := func(on bool) float32 {
		if on {
			return 1
		}
		return 0
	}
	var pad gamepad.Pad
	pad.Buttons[gamepad.ButtonWest] = button(right&0x01 != 0)   // Y
	pad.Buttons[gamepad.ButtonNorth] = button(right&0x02 != 0)  // X
	pad.Buttons[gamepad.ButtonSouth] = button(right&0x04 != 0)  // B
	pad.Buttons[gamepad.ButtonEast] = button(right&0x08 != 0)   // A
	pad.Buttons[gamepad.ButtonRB] = button(right&0x40 != 0)     // R
	pad.Buttons[gamepad.ButtonRT] = button(right&0x80 != 0)     // ZR
	pad.Buttons[gamepad.ButtonBack] = button(shared&0x01 != 0)  // Minus
	pad.Buttons[gamepad.ButtonStart] = button(shared&0x02 != 0) // Plus
	pad.Buttons[gamepad.ButtonRightStick] = button(shared&0x04 != 0)
	pad.Buttons[gamepad.ButtonLeftStick] = button(shared&0x08 != 0)
	pad.Buttons[gamepad.ButtonHome] = button(shared&0x10 != 0)
	pad.Buttons[gamepad.ButtonDPadDown] = button(left&0x01 != 0)
	pad.Buttons[gamepad.ButtonDPadUp] = button(left&0x02 != 0)
	pad.Buttons[gamepad.ButtonDPadRight] = button(left&0x04 != 0)
	pad.Buttons[gamepad.ButtonDPadLeft] = button(left&0x08 != 0)
	pad.Buttons[gamepad.ButtonLB] = button(left&0x40 != 0) // L
	pad.Buttons[gamepad.ButtonLT] = button(left&0x80 != 0) // ZL

	lx := int(uint16(data[6]) | ((uint16(data[7]) << 8) & 0x0f00))
	ly := int((uint16(data[8]) << 4) | (uint16(data[7]) >> 4))
	rx := int(uint16(data[9]) | ((uint16(data[10]) << 8) & 0x0f00))
	ry := int((uint16(data[11]) << 4) | (uint16(data[10]) >> 4))
	pad.Axes[gamepad.AxisLeftX], pad.Axes[gamepad.AxisLeftY] = normalizeSwitchStick(lx, ly)
	pad.Axes[gamepad.AxisRightX], pad.Axes[gamepad.AxisRightY] = normalizeSwitchStick(rx, ry)
	return pad, true
}

// switchProMotion decodes the gyroscope of a standard 0x30 Switch Pro report.
// The report carries three IMU samples; their average is the latest motion in
// degrees per second in the engine's sensor frame: x right, y up, z toward the
// player.
func switchProMotion(data []byte) (ControllerMotion, bool) {
	if len(data) < 49 || data[0] != 0x30 {
		return ControllerMotion{}, false
	}
	// The LSM6DS3 runs at ±2000 °/s; STMicro's saturation-free sensitivity is
	// 70 millidegrees per second per digit.
	const gyroScale = float32(0.070)
	const samples = 3
	var x, y, z float32
	for sample := range samples {
		offset := 19 + sample*12
		x += float32(readInt16LE(data[offset:]))
		y += float32(readInt16LE(data[offset+2:]))
		z += float32(readInt16LE(data[offset+4:]))
	}
	x /= samples
	y /= samples
	z /= samples
	// Nintendo's controller frame points x toward the triggers, y left and z up
	// out of the face buttons; rotate it into the engine's sensor frame.
	return ControllerMotion{
		GyroX: -y * gyroScale,
		GyroY: z * gyroScale,
		GyroZ: -x * gyroScale,
	}, true
}

func readInt16LE(data []byte) int16 {
	return int16(uint16(data[0]) | uint16(data[1])<<8)
}

func normalizeSwitchStick(x, y int) (float32, float32) {
	nx := (float32(x) - switchStickCenter) / switchStickCenter
	ny := -(float32(y) - switchStickCenter) / switchStickCenter
	magnitude := float32(math.Hypot(float64(nx), float64(ny)))
	if magnitude <= switchStickDeadzone {
		return 0, 0
	}
	scale := (magnitude - switchStickDeadzone) / (1 - switchStickDeadzone) / magnitude
	return clampInputAxis(nx * scale), clampInputAxis(ny * scale)
}

func clampInputAxis(value float32) float32 {
	if value < -1 {
		return -1
	}
	if value > 1 {
		return 1
	}
	return value
}
