# `internal/connection`

Non-UI Bluetooth Low Energy connection primitives used by GoPad.

## What belongs here

- `types.go`: `Device`, `Protocol` and connector errors.
- `ble.go`: scan options for compatible KeyLinker services, conversion from
  NSGo scan results to `Device`, and BlueZ busy/already-connected checks.
- `transport.go`: `Transport`, the GATT frame channel that discovers the
  compatible service, subscribes to notifications and exposes `Write`,
  `Notifications` and `ServiceUUIDs`.
- `storage.go`: remembered controller identity in NSGo storage.

## What does not belong here

Screens, `core.Node` builders, notices and application navigation state live
in `ui/connection.go`. This package provides the low-level connection logic
that the UI orchestrates.

The transport is consumed by the KeyLinker adapter, while the UI talks to the
adapter through `internal/controller.Session`.
