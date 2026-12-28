# `internal`

This directory contains GoPad's non-UI logic. Packages here have no dependency
on GoPad's visual screens and are grouped by responsibility:

- [`controller/`](controller/README.md): backend-independent configuration
  contract.
- [`controller/keylinker/`](controller/keylinker/README.md): golinker adapter
  implementing that contract.
- [`connection/`](connection/README.md): non-UI BLE device types, scanning
  helpers, GATT transport and remembered-device storage.

Rules:

- Do not import `golinker` outside `internal/controller/keylinker`.
- Keep UI code and NSGo `core.Node` builders out of `internal`.
- New controller backends implement `controller.Session` and live in their own
  adapter package under `internal/controller/`.
