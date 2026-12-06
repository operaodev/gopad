# AGENTS.md — GoPad

Instructions for coding agents working in this repository.

## Project

GoPad is a desktop/mobile gamepad configuration app built with **NSGo** (`github.com/nsgo-dev/nsgo`) and **SimpleBLE**. It discovers Bluetooth Low Energy controllers, identifies the KeyLinker protocol, connects to compatible devices, and lets the user manage the connection, language and theme.

The app lives in `gopad/` and is a single Go module:

- Module: `github.com/operaodev/gopad`
- Go: `1.27.4`
- NSGo: `v0.5.0`
- UI package: `package main`
- Device integration package: `gopad/services`

Run every command from `gopad/`.

## Commands

```sh
go tool nsgo dev                                  # run with hot reload
go tool nsgo build -target windows_x64            # build one target
go tool nsgo test                                 # headless tests
go tool nsgo test -target windows -run TestScreenshots
go tool nsgo i18n                                 # regenerate locales
go fmt ./... && go vet ./...                      # format and vet
```

Target UI tests need a platform target. On Windows use `-target windows`; on macOS use `-target macos`.

Screenshots are written to `.nsgo/test/screenshots/<target>/<locale>/` and are ignored by git.

## Architecture

| Path | Responsibility |
| --- | --- |
| `app.go` | Entry point: sets the theme and starts the app model in a 980×760 window. |
| `appmodel.go` | Shared `appModel`: signals, screens, scanning/connection lifecycle, language and theme persistence. |
| `home.go` | App shell: sidebar, sidebar items/toggle and `mainContent` switch. |
| `gamepad.go` | Gamepad section: sidebar entry, status screen, feature grid and connected/off icon. |
| `configuration.go` | Controller configuration sidebar, option navigation and configuration screens. |
| `dashboard.go` | Dashboard: connected controller, empty state and Bluetooth-off state. |
| `connection.go` | Connection screen: connected controller, nearby devices list and scan action. |
| `settings.go` | Settings, language and theme screens, plus shared settings rows/options. |
| `account.go` | Account sidebar popover and panel. |
| `components.go` | Shared `cardClass`, `cardHeaderClass`, primary/secondary buttons. |
| `styles.go` | Theme-aware active surface style. |
| `theme.go` | Light and dark Steam-like palettes. |
| `icons.go` | Custom `gamepad-off` SVG. |
| `locales/` | `en.yaml`, `es.yaml` and generated `catalog_gen.go`. |
| `services/` | Bluetooth device service (`DeviceService`, `Device`, protocol detection). |
| `services/protocolservice.go` | Protocol registry, capabilities/config types and session factory. |
| `services/keylinker.go` | KeyLinker (GoLinker) transport and protocol session. |
| `ui_test.go` | UI tests, fake device service and screenshot tests. |
| `app_test.go` | `TestMain`, required for platform target tests. |

### State and rendering

- `appModel` owns all shared state. Signals come from `core` (`core.NewSignal`, `core.NewCollection`).
- Screens are selected with the `screen` signal: `screenDashboard`, `screenGamepad`, `screenConnection`, `screenSettings`, `screenLanguage`, `screenTheme` and the `screenConfigure*` controller options.
- **Configure** replaces the main sidebar with Joysticks, Triggers, Buttons, Vibration, Turbo, Lights and Macros. The top **GoPad** button returns to the Gamepad screen and main sidebar.
- The main sidebar also starts with a **GoPad** button that opens the dashboard.
- `mainContent` renders the current screen through `core.Dynamic`.
- Use reactive fields for UI that changes: `ClassFunc`, `StyleFunc`, `ContentFunc`, `SVGFunc`, `core.Show`, `core.Dynamic`.
- Reading `m.cx.Env().Window()` or a signal inside those functions tracks changes. Do **not** read signals eagerly while building a static node unless the value is intentionally fixed at mount.
- Sidebar responsiveness is derived from window width (`sidebarNarrow`, `sidebarExpanded`); below 640 px the sidebar collapses and the toggle is hidden.
- The Gamepad sidebar icon follows the controller state: `Gamepad2` while connected or connecting, the custom `gamepadOffIcon` otherwise.
- Persisted preferences use `cx.Storage()`: `"locale"` and `"theme"`.

### UI conventions

- Steam-like dark-first design: flat surfaces, small radii, no glow/neon.
- Use the shared card classes instead of duplicating surfaces:
  - `cardClass` — rounded bordered surface.
  - `cardHeaderClass` — header strip above rows.
- Use `m.activeSurfaceStyle()` for selected sidebar rows, options and open triggers.
- Use `lucide` icons; the app already imports `github.com/nsgo-dev/nsgo/icons/lucide`.
- Keep light and dark variants together in class strings, e.g. `text-[#1b2838] dark:text-[#c6d4df]`.
- Add stable `TestID`s for controls and screens. Tests select with `id:`, `label:` and `text:`.
- Keep accessibility metadata (`LabelFunc`, `Role`, `Selected`, `LiveRegion`) when editing controls.

### Localization

1. Add or edit the key in **both** `locales/en.yaml` and `locales/es.yaml`.
2. Run `go tool nsgo i18n`.
3. Use the generated function through `locales.<Key>(m.cx)`.

Never edit `locales/catalog_gen.go` by hand; it is generated. Keep Spanish and English complete and in sync.

## Device service

`services.DeviceService` wraps SimpleBLE:

- `Device` is a discovered peripheral snapshot: name, address, RSSI, connectability and `Protocol`.
- Only KeyLinker is currently supported (`ProtocolKeyLinker`). Protocol detection is UUID-based and case-insensitive.
- `Connect` rejects devices without a known protocol **before** attempting a connection.
- `StartScan` is non-blocking; `StopScan` ends it; `Scan(duration)` blocks.
- `Connect` blocks; `CancelConnect` is asynchronous and does not wait for `Connect`.
- `Close` is final and releases adapters/peripherals.
- Callbacks run outside the service lock (on SimpleBLE's event goroutine). Keep them short and hand work to the app via `cx.Post`.
- `OpenProtocol` selects a `ProtocolSession` from the connected device's detected protocol. Register new protocols in `protocolOpeners`; never branch on protocols inside existing sessions.
- `ControllerConfig` uses nil sections to mean "leave unchanged"; `ApplyConfig` writes only non-nil sections and already includes macros.
- Firmware checks live in `golinker.CheckFirmware` / `FetchFirmware`; `FirmwareStatus` is read separately from `Capabilities`, so the grid renders while the vendor API is still loading.
- The Gamepad screen reads `ControllerCapabilities` asynchronously after connecting and renders a 3/2/1 responsive grid: protocol first, then VID, PID, model, firmware, update status and the controller features.

The app depends on the `deviceConnector` interface in `appmodel.go`, not the concrete service, so tests use `fakeDeviceService` from `ui_test.go`. Keep that interface in sync when adding methods used by the UI.

### Testing the service

- Unit tests that do not touch hardware live in `services/deviceservice_test.go`.
- `TestConnectFirstCompatibleDevice` needs a real Bluetooth adapter and a compatible controller; it skips when none is found.
- `TestProtocolHardware` exercises capabilities and configuration against real hardware. Run it with `GOPAD_PROTOCOL_HARDWARE=1`; it also skips when no compatible controller is found.
- `go tool nsgo test` runs the headless suite. Run target UI tests separately with `-target`.

## Change checklist

Before finishing a change:

```sh
go fmt ./...
go build ./...
go vet ./...
go tool nsgo test
```

If locales changed:

```sh
go tool nsgo i18n
```

If UI changed:

```sh
go tool nsgo test -target windows -run 'TestScreenshots|TestScreenshotNarrow'
```

Review the generated screenshots when the change is visual.

## Rules of thumb

- Keep UI code split by feature; do not return everything to `home.go`.
- Prefer small, focused files over growing one screen file.
- Add tests next to the behavior they cover; UI tests belong in `ui_test.go`.
- Do not introduce dependencies without a clear need; the app is pinned to NSGo releases.
- Preserve the existing localization and theme persistence behavior.
- Comments and exported identifiers in `services` are in English.
