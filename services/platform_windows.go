//go:build windows

package services

import (
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/operaodev/golinker"
	"golang.org/x/sys/windows"
)

// Windows caches the GATT services of known BLE devices in the PnP tree even
// when the device is not connected. Reading that cache confirms compatibility
// without opening a BLE connection.
var (
	procSetupDiGetClassDevs      = setupapi.NewProc("SetupDiGetClassDevsW")
	procSetupDiEnumDeviceInfo    = setupapi.NewProc("SetupDiEnumDeviceInfo")
	procSetupDiGetInstanceID     = setupapi.NewProc("SetupDiGetDeviceInstanceIdW")
	procSetupDiDestroyDeviceInfo = setupapi.NewProc("SetupDiDestroyDeviceInfoList")
	bluetoothClassGUID           = windows.GUID{Data1: 0xE0CBF06C, Data2: 0xCD8B, Data3: 0x4647, Data4: [8]byte{0xBB, 0x8A, 0x26, 0x3B, 0x43, 0xF0, 0xF9, 0x74}}

	compatMu    sync.Mutex
	compatCache = map[string]compatEntry{}
)

type compatEntry struct {
	at time.Time
	ok bool
}

func platformClearCompatibilityCache() {
	compatMu.Lock()
	clear(compatCache)
	compatMu.Unlock()
}

type spDeviceInfoData struct {
	Size      uint32
	ClassGUID windows.GUID
	DevInst   uint32
	Reserved  uintptr
}

func platformCompatibleAddress(address string) bool {
	address = strings.ToLower(strings.NewReplacer(":", "", "-", "").Replace(strings.TrimSpace(address)))
	if address == "" {
		return false
	}

	compatMu.Lock()
	if entry, ok := compatCache[address]; ok && time.Since(entry.at) < 5*time.Second {
		compatMu.Unlock()
		return entry.ok
	}
	compatMu.Unlock()

	compatible := lookupCompatibleAddress(address)
	compatMu.Lock()
	compatCache[address] = compatEntry{at: time.Now(), ok: compatible}
	compatMu.Unlock()
	return compatible
}

func lookupCompatibleAddress(address string) bool {
	const digcfPresent = 0x00000002
	info, _, _ := procSetupDiGetClassDevs.Call(uintptr(unsafe.Pointer(&bluetoothClassGUID)), 0, 0, digcfPresent)
	if info == ^uintptr(0) || info == 0 {
		return false
	}
	defer procSetupDiDestroyDeviceInfo.Call(info)

	for index := uint32(0); ; index++ {
		device := spDeviceInfoData{Size: uint32(unsafe.Sizeof(spDeviceInfoData{}))}
		ok, _, _ := procSetupDiEnumDeviceInfo.Call(info, uintptr(index), uintptr(unsafe.Pointer(&device)))
		if ok == 0 {
			return false
		}
		var buf [512]uint16
		ok, _, _ = procSetupDiGetInstanceID.Call(
			info,
			uintptr(unsafe.Pointer(&device)),
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)),
			0,
		)
		if ok == 0 {
			continue
		}
		instance := strings.ToLower(windows.UTF16ToString(buf[:]))
		if !strings.Contains(instance, "bthledevice\\{") || !strings.Contains(instance, address) {
			continue
		}
		start := strings.Index(instance, "bthledevice\\{") + len("bthledevice\\{")
		end := strings.IndexByte(instance[start:], '}')
		if end < 0 {
			continue
		}
		if golinker.IsCompatibleService(instance[start : start+end]) {
			return true
		}
	}
}
