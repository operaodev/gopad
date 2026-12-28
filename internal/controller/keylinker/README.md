# `internal/controller/keylinker`

Adapter that implements [`internal/controller`](../README.md) for KeyLinker
controllers through `github.com/operaodev/golinker`.

This is the only GoPad package allowed to import golinker. It translates:

- `golinker.Device` info and capabilities into `controller.Capabilities`.
- golinker read results into neutral contract value types.
- neutral section values into golinker `Write*` calls.
- golinker firmware results into `controller.FirmwareStatus`.
- protocol errors into classified `controller.Error` values.

## Files

- `keylinker.go`: session adapter, conversions, macro slot metadata and
  protocol constants (`ServiceUUID`, `WriteCharUUID`, `NotifyCharUUID`,
  `SecondaryServiceUUID`, `IsCompatibleService`).
- `keylinker_test.go`: round-trip conversion and macro slot mapping tests.

## Transport

`Open(ctx, transport)` accepts a `Transport` with `Write`,
`Notifications` and `ServiceUUIDs`. `internal/connection.Transport` implements
this interface over NSGo BLE, keeping golinker out of the connection package.

## Adding or changing sections

Implement conversion in the adapter when the backend supports the section.
Keep protocol details — such as which firmware slot corresponds to a writable
macro button — inside this package and expose only neutral metadata through
`Capabilities` and `SectionID` values.
