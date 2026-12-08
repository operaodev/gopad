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
| `appmodel.go` | Shared `appModel`: signals, screens, scanning/connection lifecycle, language and theme persistence, and the configuration model wiring. |
| `home.go` | App shell: sidebar, sidebar items/toggle and `mainContent` switch. |
| `gamepad.go` | Gamepad section: sidebar entry, status screen, available options, characteristics list and connected/off icon. |
| `configuration.go` | Controller configuration navigation, dark sidebar and screen shell. |
| `ui/screens/configuration/` | Configuration editors (sticks, triggers, buttons, vibration, turbo, lights, macros), draft/save state, key palettes, stick tracking and rumble preview. |
| `empty_states.go` | Shared no-controller and Bluetooth-off states. |
| `connection.go` | Connection screen: connected controller, nearby devices list and scan action. |
| `settings.go` | Settings, language and theme screens, plus shared settings rows/options. |
| `account.go` | Account section: sidebar entry, email/password form and sign-in/create-account actions. |
| `components.go` | Shared `cardClass`, `cardHeaderClass`, primary/secondary buttons. |
| `ui/components/` | Pure reusable pieces with props and callbacks, such as tabs, numeric steppers and option rows. |
| `ui/icons/` | Controller key icons (A/B/X/Y, bumpers, triggers and d-pad) shared by the preview and editors. |
| `ui/screens/` | Screen shells and layouts that do not own app state: Connection, Gamepad, Configuration, Settings, Language, Theme and Account. |
| `ui/theme/` | Light and dark palettes, the app theme and shared style tokens. |
| `styles.go` | Short aliases for the `ui/theme` style tokens. |
| `icons.go` | Custom `gamepad-off` SVG. |
| `internal/domain/` | Entities and domain rules: `Gamepad`, errors and the manual search URL. |
| `internal/application/ports/` | Driven ports the use cases depend on, such as `GamepadRepository`. |
| `internal/application/usecases/` | Use cases: get, create and update gamepad information. |
| `internal/infrastructure/storage/` | Adapter that stores gamepad records in `cx.Storage()`. |
| `locales/` | `en.yaml`, `es.yaml` and generated `catalog_gen.go`. |
| `services/` | Bluetooth device service (`DeviceService`, `Device`, protocol detection). |
| `services/protocolservice.go` | Protocol registry, capabilities/config types and session factory. |
| `services/keylinker.go` | KeyLinker (GoLinker) transport and protocol session. |
| `ui_test.go` | UI tests, fake device service and screenshot tests. |
| `app_test.go` | `TestMain`, required for platform target tests. |

### State and rendering

- `appModel` owns all shared state. Signals come from `core` (`core.NewSignal`, `core.NewCollection`).
- Screens are selected with the `screen` signal: `screenConnection`, `screenGamepad`, `screenGamepadInformation`, `screenGamepadInfo`, `screenSettings`, `screenAccount`, `screenLanguage`, `screenTheme` and the `screenConfigure*` controller options.
- **Configure** collapses the main sidebar to its icon rail and shows a second, tinted sidebar with Joysticks, Triggers, Buttons, Vibration, Turbo, Lights and Macros. Its page back button returns to the Gamepad screen and restores the main sidebar. The editors and configuration state live in `ui/screens/configuration`; `appModel` only wires live services and navigation through `configuration.ModelProps`.
- The main sidebar has no app/dashboard entry: Gamepad, Connection, Settings and Account are the top-level sections.
- Configuration reads `ReadConfig` once per session into a saved baseline and an editable draft. Each screen saves only its own `ControllerConfig` section; **Restablecer** restores that section from the saved baseline.
- Every configuration screen has a fixed footer with **Restablecer** and **Guardar** aligned right. Saving is disabled while clean, invalid or in flight.
- Joystick and trigger curves are `services.AnalogCurve`, golinker's two control points stored as `[x1, y1, x2, y2]` in the 0..255 grid, exactly like KeyLinker. The line runs from `(0,0)` through both points to `(255,255)`; both points drag in X and Y while staying ordered. Use `WithFirst`/`WithSecond` and `Valid` from golinker. Each curve has a preset select (**Default**, **Quick**, **Slow**, **Smooth**, **Fine**, **Custom**) whose values come from `AnalogCurvePreset`; dragging a point switches it to **Custom**.
- Macro editing follows `golinker` limits: 1–16 steps, 20 ms minimum, 5 ms increments, and keys restricted to `MacroLayout`. Each button step is written as a hold row followed by a no-button release/pause row. GoPad writes macros as one-shot (`Loop = 0`); the undecoded loop bytes are not exposed. Slots switch through a tab bar; steps are compact rows and open a dialog for buttons, hold and pause, so the old button matrix is gone.
- **Buttons** lists every physical pair as source → output. Pressing a row opens a dialog that captures the next controller button, with a palette fallback for outputs that cannot be pressed. **Turbo** shows only the supported buttons with the Fluent A/B/X/Y and trigger icons, cycling Off → Manual → Automatic; global keys stay in the stored settings but are not edited. **Lights** hides the zone picker for a single zone, uses square zone tabs for several, and edits color with an HSV area, a hue slider and the R/G/B sliders.
- `mainContent` renders the current screen through `core.Dynamic`.
- Use reactive fields for UI that changes: `ClassFunc`, `StyleFunc`, `ContentFunc`, `SVGFunc`, `core.Show`, `core.Dynamic`.
- Reading `m.cx.Env().Window()` or a signal inside those functions tracks changes. Do **not** read signals eagerly while building a static node unless the value is intentionally fixed at mount.
- Sidebar responsiveness is derived from window width (`sidebarNarrow`, `sidebarExpanded`); below 640 px the sidebar collapses and the toggle is hidden.
- The Gamepad sidebar icon is the app's gamepad mark in every state. Gamepad and Connection icons take the theme accent color while their section is active or a controller is connecting/connected; the rest stay muted.
- The controller preview shows live triggers, sticks and, for Nintendo layouts only, three gyroscope rows (X, Y, Z). Gyroscope data comes from the Windows HID Switch Pro `0x30` reports through `InputService.Motion`; Xbox layouts hide the rows. The HID reader learns the resting bias from still samples and subtracts it, so an idle controller reads near `0.0°/S` like Steam.
- Persisted preferences use `cx.Storage()`: `"locale"` and `"theme"`. Controller brand and model are stored there too, under `gamepad:<normalized Bluetooth address>`, through the gamepad use cases and storage adapter. The **Information** screen shows the Bluetooth address first (always read-only), loads brand and model, and keeps them read-only until **Edit** is pressed. **View manual** is a separate option that opens a manuals.plus search for brand and model.

### UI conventions

- Steam-like dark-first design: flat surfaces, small radii, no glow/neon.
- Use the shared card classes instead of duplicating surfaces:
  - `cardClass` — rounded bordered surface.
  - `cardHeaderClass` — header strip above rows.
- Use `m.activeSurfaceStyle()` for selected sidebar rows, options and open triggers.
- Use `lucide` icons; the app already imports `github.com/nsgo-dev/nsgo/icons/lucide`.
- Keep light and dark variants together in class strings, e.g. `text-[#1b2838] dark:text-[#c6d4df]`.
- Main sections (**Gamepad**, **Connection**, **Settings**) build `pageHeader` without a back button; subsections such as Information, Characteristics, controller configuration, language and theme keep it.
- Add stable `TestID`s for controls and screens. Tests select with `id:`, `label:` and `text:`.
- **UI readability:** write one field per line in every `core` struct literal. Put screen text literals (`TestID`, `Class`, labels) in a local `const`/`var` block at the top of the builder and use those names in the layout tree. Keep builders returning `core.Node`, and pass icon/locale functions directly instead of wrapping them in one-line closures; do not couple UI data to services or state.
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
- Firmware checks live in `golinker.CheckFirmware` / `FetchFirmware`; `FirmwareStatus` is read separately from `Capabilities`, so the characteristics list renders while the vendor API is still loading.
- The Gamepad screen reads `ControllerCapabilities` asynchronously after connecting. Opening the section also prefetches the controller configuration (`ReadConfig`) so **Configure controller** opens with its editors ready. Its **Available options** list opens **Configure controller**, **Information** and the destructive **Disconnect controller** action. Information opens **View characteristics**, then **View manual** last. Characteristics render as a label/value list (protocol, VID, PID, model, firmware, update status and controller features) on `screenGamepadInfo`.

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
