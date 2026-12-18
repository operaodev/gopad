# AGENTS.md — GoPad

Instructions for coding agents working in this repository.

## Project

GoPad is a desktop/mobile gamepad configuration app built with **NSGo** (`github.com/nsgo-dev/nsgo`) and **SimpleBLE**. It discovers Bluetooth Low Energy controllers, identifies the KeyLinker protocol, connects to compatible devices, and lets the user manage the connection, language and theme.

The project is a single Go module at the repository root:

- Module: `github.com/operaodev/gopad`
- Go: `1.27.5`
- NSGo: `v0.7.0`
- UI package: `package main`
- Device integration package: `services` (`github.com/operaodev/gopad/services`)

Run every command from the repository root.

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
| `home.go` | App shell: sidebar, sidebar items/toggle and the `base.Nav` stack rendered through `ui.NavPage`/`ui.NavHeader`. |
| `gamepad.go` | Gamepad section: sidebar entry, status screen, available options, characteristics list and connected/off icon. |
| `configuration.go` | Controller configuration navigation, dark sidebar and screen shell. |
| `ui/screens/configuration/` | Configuration editors (sticks, triggers, buttons, vibration, turbo, lights, macros), draft/save state, key palettes, stick tracking and rumble preview. |
| `empty_states.go` | Shared no-controller and Bluetooth-off states. |
| `connection.go` | Connection screen: connected controller, nearby devices list and scan action. |
| `settings.go` | Settings, language and theme screens, plus shared settings rows/options. |
| `account.go` | Account section: sidebar entry, email/password form and sign-in/create-account actions. |
| `components.go` | Shared `cardClass`, `cardHeaderClass`, primary/secondary buttons. |
| `ui/components/` | Pure reusable pieces with props and callbacks, such as tabs, numeric steppers, option rows and direction pads. |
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
- Navigation is a `base.NewNav[appRoute]` stack in `appModel` (`m.nav`). Main sidebar sections use `nav.SetRoutes` with a root `appRoute{Screen: ...}`; subpages (Gamepad Information/Characteristics, Language/Theme, Configuration) use `nav.Push`; configuration options switch in place with `nav.Replace(configRoute(section))` so Back always returns to Gamepad. Back buttons use `popRoute`/`nav.Pop(1)`, system back pops the stack and `OnDismiss` runs `afterRoutePopped`. Side effects (preview, scanning, stick tracking, button capture, `Reset`/`Ensure`, `OnDismiss`) are synced from the top route.
- **Configure** is one route `screenConfigure` whose `appRoute.Section` selects Joysticks, Triggers, Buttons, Vibration, Turbo, Lights or Macros. It collapses the main sidebar to its icon rail and shows a second tinted sidebar; its back button pops the configuration route and the main sidebar expands again. The editors and configuration state live in `ui/screens/configuration`; `appModel` only wires live services and navigation through `configuration.ModelProps`.
- The main sidebar has no app/dashboard entry: Gamepad, Connection, Settings and Account are the top-level sections.
- Configuration reads `ReadConfig` once per session into a saved baseline and an editable draft. Each screen saves only its own `ControllerConfig` section; **Restablecer** restores that section from the saved baseline.
- Every configuration screen has a fixed footer with **Restablecer** and **Guardar** aligned right. Saving is disabled while clean, invalid or in flight.
- Joystick and trigger curves are `services.AnalogCurve`, golinker's two control points stored as `[x1, y1, x2, y2]` in the 0..255 grid, exactly like KeyLinker. The line runs from `(0,0)` through both points to `(255,255)`; both points drag in X and Y while staying ordered. `Valid` comes from golinker; the editing helpers (`AnalogCurvePreset`, `AnalogCurvePoint`, `AnalogCurvePresetOf`, `withFirstCurve`/`withSecondCurve`) live in `ui/screens/configuration/curve.go`, with preset curve values re-exported as `services.AnalogCurveDefault`…`AnalogCurveFine`. Each curve has a preset select (**Default**, **Quick**, **Slow**, **Smooth**, **Fine**, **Custom**); dragging a point switches it to **Custom**.
- `protocolservice.go` defines GoPad's protocol-agnostic configuration contract: `Button`, `ButtonMapping`/`ButtonMappingEntry`, `Joysticks`/`JoystickSide` (`Exchange`, `ReverseX/ReverseY`), `Triggers`/`TriggerSide`, `TurboMapping` (entries plus `TurboSpeed` 1..30), `Vibration` (`Motors` with `Percent` 0..1, `ShutdownAfter`, `ShutdownInfinite`), `Lighting`, `Macro`/`MacroSlot`, `ControllerCapabilities` and `ControllerConfig`. The UI depends only on these types; adding or changing a protocol means implementing a `ProtocolSession` adapter (see `keylinker.go` and `keylinker_convert.go`) and registering its opener with `registerProtocol`, without changing UI code or exposing protocol wire codes to it.
- Macro editing follows `golinker` limits: 1-16 steps, 20 ms minimum, 5 ms increments, and keys restricted to GoPad's local `MacroLayout` default palette (golinker no longer exports the firmware layout). Each step can hold buttons, the left and right sticks' eight directions, and the d-pad; d-pad diagonals become two adjacent direction bits. Each event step is written as a hold row followed by a no-button release/pause row. GoPad writes macros as one-shot (`Loop = false`, `Repeat = 0`). Slots switch through a tab bar and only A/B/X/Y-backed slots are editable because `WriteMacro(ctx, button, macro)` addresses slots by button. A **Clear macro** action resets the selected slot to one empty step; steps are compact rows and open a dialog for buttons, directions, hold and pause, so the old button matrix is gone. Each row has a trash button and the step editor has another; both ask for confirmation. The step editor closes from its X button, Escape, or the backdrop. Hold and pause steppers disable their minus at the minimum (20 ms hold, 0 ms pause).
- **Buttons** lists every physical entry as source → output, and lights the source in accent while the shared live input service reports that button pressed. Pressing a row opens a dialog that captures the next controller button, with a palette fallback for outputs that cannot be pressed. **Turbo** shows the supported mapping entries with the Fluent A/B/X/Y and trigger icons, cycling Off → Manual → Automatic; global keys are not part of the new mapping type. **Lights** hides the zone picker for a single zone, uses square zone tabs for several, and edits color with an HSV area, a hue slider and the R/G/B sliders.
- `mainContent` renders `m.nav.Stack` (an `core.Stack` internally) and `pageForRoute` wraps each page with `ui.NavPage` + `ui.NavHeader`; page titles use `TitleFunc`, and subpages pass `OnBack`/`BackLabel` for the header back button. Do not build page headers from views in navigation pages.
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
- Main sections (**Gamepad**, **Connection**, **Settings**) are root pages without a header back button; subsections such as Information, Characteristics, controller configuration, language and theme are pushed pages whose `ui.NavHeader`/system header shows the back button. Titles live in `ui.NavHeader`; subtitles and body copy render inside the page content.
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
- `ControllerConfig` uses nil sections (and empty `Lights`/`Macros`) to mean "leave unchanged"; `ApplyConfig` writes only the provided sections through golinker's `Write*` methods and includes macros as `[]services.MacroSlot`.
- `golinker.Open` performs the handshake, loads device info, capabilities and every feature cache, and starts the firmware HTTP lookup in the background. `FirmwareStatus` calls `ReadFirmware`, which waits for that lookup, so it is read separately from `Capabilities` and the characteristics list renders while the vendor API is still loading. `keylinker.go` adapts SimpleBLE (`ServiceUUIDs`, write/notify characteristic discovery, both primary and alternate services), registers the KeyLinker opener, and delegates protocol work to golinker; `keylinker_convert.go` translates between golinker's types and the agnostic `services` types.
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
