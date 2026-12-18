# services

Bluetooth device integration for GoPad.

This package wraps [SimpleBLE](https://github.com/simpleble/simplegoble) behind a small, concurrency-safe service that the UI can use without touching the Bluetooth API directly.

```go
import "github.com/operaodev/gopad/services"
```

## Overview

`DeviceService` can:

- Power on the first available Bluetooth adapter.
- Scan for nearby BLE peripherals.
- Keep a sorted, de-duplicated list of discovered devices.
- Detect whether a device exposes a known configuration protocol.
- Connect to a compatible device and reject unknown protocols before connecting.
- Cancel an in-flight connection without blocking the UI.
- Report Bluetooth power, discovery, connection and disconnection changes through callbacks.

Only the **KeyLinker** protocol is supported at the moment.

## Quick start

```go
service := services.NewDeviceService()
defer func() { _ = service.Close() }()

service.SetOnDevicesChanged(func(devices []services.Device) {
    for _, device := range devices {
        protocol, compatible := device.GetProtocol()
        _ = protocol
        _ = compatible
    }
})

if err := service.StartScan(); err != nil {
    // ErrBluetoothDisabled, ErrNoAdapter, or a backend error.
    return
}
defer func() { _ = service.StopScan() }()

// Pick an address from service.Devices().
if err := service.Connect(address); err != nil {
    // See "Errors" below.
    return
}
defer func() { _ = service.Disconnect() }()
```

`StartScan` calls `Enable` internally, as do `Scan` and `Connect`. Calling `Enable` yourself is optional but useful to surface adapter errors early.

## Types

### `Device`

```go
type Device struct {
    Identifier  string
    Address     string
    RSSI        int16
    Connectable bool
    Protocol    Protocol
}
```

A snapshot of a discovered peripheral.

### `Device.GetProtocol`

```go
func (d Device) GetProtocol() (Protocol, bool)
```

Returns the detected protocol and whether the device is compatible with a known one. An empty protocol means the device has not been identified yet.

### `Protocol`

```go
type Protocol string

const ProtocolKeyLinker Protocol = "keylinker"
```

Protocol detection uses the GATT service UUIDs registered in `serviceProtocols`. Add future protocols there. Any service UUID that is not registered is treated as an unknown protocol and its connection is rejected.

## Lifecycle

### `NewDeviceService() *DeviceService`

Creates an idle service. It does not touch Bluetooth until `Enable`, `Scan`, `StartScan` or `Connect` is called.

### `Enable() error`

Initializes SimpleBLE, chooses an adapter (preferring one already powered), requests Bluetooth power-on, and registers callbacks. Safe to call more than once.

### `Close() error`

Stops scanning, disconnects the active device, releases every retained peripheral, unregisters callbacks and closes the adapter. The service cannot be reused after `Close`.

## Scanning

| Method | Behavior |
| --- | --- |
| `StartScan() error` | Starts discovery without blocking. |
| `StopScan() error` | Stops discovery. No-op when not scanning. |
| `Scan(duration time.Duration) error` | Runs discovery for `duration` and blocks. Zero or negative uses 5 seconds. |
| `IsScanning() bool` | Reports whether `StartScan` is active. |
| `Devices() []Device` | Returns a sorted copy of discovered devices. |

Devices are sorted by:

1. Known protocol first.
2. Strongest RSSI.
3. Address (stable tie-breaker).

Paired and already-connected peripherals are added to the list when a scan starts, because paired controllers often stop advertising.

### Callbacks

```go
SetOnDeviceFound(func(Device))
SetOnDevicesChanged(func([]Device))
SetOnConnected(func(Device))
SetOnDisconnected(func(Device))
SetOnBluetoothChanged(func(bool))
```

- `OnDeviceFound` fires once when a new device is first stored.
- `OnDevicesChanged` fires with the full list whenever a device is added or its advertisement updates.
- `OnDisconnected` fires on link loss or after `Disconnect`.
- All callbacks run **outside** the service lock, on SimpleBLE's event goroutine. Keep them short and do not block.

## Connecting

### `Connect(address string) error`

Blocks until the attempt finishes.

1. Looks the device up and rejects it if it has no known protocol.
2. Powers on the adapter if needed.
3. Registers the disconnect callback.
4. Connects and discovers GATT services.
5. Confirms the protocol from services, falling back to the advertised protocol.
6. Marks the device connected and emits the connection callback.

Unsupported devices are rejected **before** any connection attempt.

### `CancelConnect()`

Requests cancellation of the in-flight `Connect`. It does not wait for `Connect`, so it is safe to call from the UI goroutine. `Connect` returns `ErrConnectCanceled` once it can release the peripheral.

### `Disconnect() error`

Drops the active connection. No-op when disconnected.

### Queries

```go
BluetoothEnabled() bool
ConnectedDevice() (Device, bool)
```

## Protocol sessions

Once a controller is connected, `OpenProtocol` selects a session from its detected `Protocol`:

```go
session, err := service.OpenProtocol(ctx)
defer session.Close()
```

```go
type ProtocolSession interface {
 Capabilities(ctx context.Context) (*ControllerCapabilities, error)
 FirmwareStatus(ctx context.Context) (*FirmwareStatus, error)
 ReadConfig(ctx context.Context) (*ControllerConfig, error)
 ApplyConfig(ctx context.Context, cfg ControllerConfig) error
 Close() error
}
```

The registry lives in `protocolservice.go`:

```go
var protocolOpeners = map[Protocol]protocolOpener{
 ProtocolKeyLinker: openKeyLinkerProtocol,
}
```

Adding a protocol means adding its constant, an opener and a `ProtocolSession` implementation. Existing sessions do not change.

`ControllerCapabilities` summarizes what the controller exposes: model, firmware version, joysticks, triggers, buttons (as golinker `Button` values), motors, macro slots and names, light zones, turbo, gyroscope, EQ and NFC. It also carries the controller's `VID`/`PID`.

`FirmwareStatus` is read separately because it waits for the background lookup GoLinker starts in `Open`. The UI can render the local capabilities immediately while the firmware cells are loading.

`protocolservice.go` defines GoPad's protocol-agnostic configuration contract and the protocol registry; it does not import golinker. Each protocol implementation registers its opener with `registerProtocol` and translates between its library's types and these shared types (the KeyLinker adapter does this in `keylinker.go` and `keylinker_convert.go`), so the UI never changes when another protocol is added.

`ControllerConfig` uses nil sections to mean **leave unchanged**:

```go
type ControllerConfig struct {
 Buttons   *ButtonMapping
 Sticks    *Joysticks
 Triggers  *Triggers
 Turbo     *TurboMapping
 Vibration *Vibration
 Lights    []Lighting
 Macros    []MacroSlot
}
```

`ApplyConfig` writes only the provided sections through golinker's `WriteButtonMapping`, `WriteJoysticks`, `WriteTriggers`, `WriteTurboMapping`, `WriteVibration`, `WriteLightingZones` and `WriteMacro` calls. GoLinker validates every write against the capabilities and layout it cached during `Open` and preserves undecoded raw bytes and flag bits itself. Macros are written by `MacroSlot.Button` (slots 0-3 map to A, B, X and Y). A macro step is a hold followed by an optional release pause; GoPad saves hardware macros as one-shot (`Loop = false`, `Repeat = 0`).

The KeyLinker implementation lives in `keylinker.go`. It adapts SimpleBLE characteristics to GoLinker's `Transport` (`Write`, `Notifications`, `ServiceUUIDs`), discovers the writable and notifying characteristics of the primary or alternate service, subscribes to notifications, and closes the session on disconnect without owning the BLE connection. `golinker.Open` performs the handshake and caches info, capabilities and every feature; the session's `Read*`/`Write*` methods delegate to those high-level calls.

## Errors

| Error | Meaning |
| --- | --- |
| `ErrBluetoothDisabled` | No adapter is powered on. |
| `ErrNoAdapter` | The system has no Bluetooth adapter. |
| `ErrDeviceNotFound` | The address is not in the scan results. |
| `ErrUnsupportedProtocol` | The device does not expose a known protocol. |
| `ErrConnectCanceled` | `CancelConnect` aborted the connection. |
| `ErrServiceClosed` | The service was closed and cannot be reused. |

Use `errors.Is` to match them.

## Concurrency

`DeviceService` is safe for concurrent use.

- `initMu` serializes `Enable` and `Close`.
- `mu` protects the device map, connection state and callbacks.
- `connectMu` serializes `Connect`, `Disconnect` and protocol probes.
- `cancelMu` guards the cancellation flag separately so `CancelConnect` never waits for `Connect`.

Callbacks may call back into the service. Do not hold external locks while waiting on a connection.

## Protocol detection

The package identifies a device as compatible when it advertises one of the KeyLinker service UUIDs:

- `d7f010e0-660d-46e9-96c3-19c4148bdab5`
- `00010203-0405-0607-0809-0a0b0c0d1912`

For paired peripherals whose advertisement does not expose the service, the service may briefly probe the GATT services. Probes are limited to devices whose name ends in `_APP` or contains `KEYLINKER`, `GAMEPAD` or `CONTROLLER`, and are throttled to once every two seconds per device.

## Testing

```sh
go test ./services
go tool nsgo test -run 'TestDetectProtocol|TestDeviceGetProtocol|TestSortDevices'
```

`deviceservice_test.go` covers protocol detection, device sorting, Bluetooth state notifications and early rejection of unknown protocols.

`TestConnectFirstCompatibleDevice` is a **hardware test**: it needs a working Bluetooth adapter and a compatible controller. It scans, connects and disconnects against real hardware, and skips when no compatible device is found.

`TestProtocolHardware` is opt-in: it opens the protocol session, reads capabilities and configuration, and checks a no-op `ApplyConfig`. Run it with:

```sh
GOPAD_PROTOCOL_HARDWARE=1 go test ./services -run TestProtocolHardware -v
```

## Files

- `deviceservice.go` — service implementation, protocol map and detection helpers.
- `protocolservice.go` — protocol registry and shared session/config types.
- `keylinker.go` — KeyLinker SimpleBLE transport and GoLinker session adapter.
- `keylinker_convert.go` — translation between GoLinker and the agnostic `services` types.
- `deviceservice_test.go` — unit and hardware tests.
