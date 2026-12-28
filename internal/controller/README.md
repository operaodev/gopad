# `internal/controller`

Backend-independent contract for reading and writing controller configuration.

This package is the boundary between GoPad's UI and any controller protocol. It
does not depend on NSGo UI, golinker, BLE or concrete screens.

## Main types

- `SectionID`: identifies one independently saveable section:
  `buttons`, `sticks`, `triggers`, `vibration`, `turbo`, `lighting`, `macros`.
- `Session`: the interface implemented by every backend adapter:
  - `Info(ctx)` returns controller identity.
  - `Capabilities(ctx)` returns identity and supported features.
  - `ReadSections(ctx, sections)` loads the requested section values once.
  - `Write(ctx, value)` writes exactly one section.
  - `FirmwareStatus(ctx)` reads firmware availability.
  - `Close()` releases the session.
- `Value`: implemented by each section value (`*ButtonMapping`, `*Joysticks`,
  `*Triggers`, `*Vibration`, `*TurboMapping`, `*LightingZones`, `*MacroSlot`).
  Every value exposes `SectionID()` and `Clone()`.
- `Capabilities`: reports supported features and writable sections through
  `Supports(section)` and `WritableMacroSlots()`.
- `Error`: classified contract error with kinds `not_connected`,
  `unsupported`, `busy`, `invalid`, `timeout` and `internal`.

## Adding a backend

1. Create a new adapter package, for example `internal/controller/myprotocol`.
2. Implement `controller.Session`.
3. Convert the backend's values into the contract value types.
4. Expose protocol-specific transport constants only from that adapter.
5. Return contract errors with `controller.Wrap` or `controller.Error`.

The UI and configuration model only depend on `Session` and the value types; a
backend that supports the existing sections needs no UI changes.
