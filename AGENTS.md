# AGENTS.md — GoPad

Instructions for coding agents working in this repository.

## Project

GoPad is a desktop/mobile gamepad configuration app built with **NSGo** (`github.com/nsgo-dev/nsgo`) and a pluggable controller configuration contract. It discovers Bluetooth Low Energy controllers through NSGo BLE, configures compatible KeyLinker controllers through the golinker adapter, and reads controller input from NSGo's `gamepad.Pads` / `gamepad.State` API.

The project is a single Go module at the repository root:

- Module: `github.com/operaodev/gopad`
- Go: `1.27.5`
- NSGo: `v0.8.0`
- UI package: `package main`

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
| `app.go` | Minimal NSGo entry point: exports `Root`, runs `main` and delegates to `ui`. |
| `ui/app.go` | UI `Root`/`Shutdown`, adaptive `ui.TabShell` navigation, headers and shared empty states. |
| `ui/appmodel.go` | Shared `appModel`: signals, session lifecycle, capability/firmware loading, navigation side effects and preferences. |
| `ui/connection.go` | Connection screen and BLE scan/connect orchestration. |
| `ui/controller.go` | UI aliases for the contract, controller icons and the app mark. |
| `ui/preview.go` | Live controller preview, embedded SVG artwork, button rendering and NSGo gamepad input. |
| `ui/gamepad.go` | Gamepad root screen grouped into Configuration, Special functions and Device. |
| `ui/information.go` | Information screen, characteristics and manual identity. |
| `ui/settings.go` | Settings, language and theme screens. |
| `ui/configuration_sections.go` | Configuration shell, in-page mapping tabs, page header and the declarative feature registry. |
| `ui/configuration_model.go` | Configuration model: draft/baseline, async load/write, validation and section dispatch. |
| `ui/configuration_controls.go` | Shared configuration controls, key vocabulary, live stick tracking and analog curves. |
| `ui/configuration_mapping.go` | Joysticks, Triggers and Button mapping editors. |
| `ui/configuration_special.go` | Lights, Vibration, Turbo and Macros editors. |
| `ui/components.go` | Stateless reusable UI controls: rows, feature cards, choices, tabs, steppers, direction pads and buttons. |
| `ui/theme.go` | Light/dark palettes, `Theme()`, shared style tokens, embedded fonts and active-surface helper. |
| `ui/ui_test.go` | UI tests, fake device service and screenshot tests. |
| `ui/configuration_test.go` | Unit tests for configuration state, macro keys and stick helpers. |
| `ui/controller_test.go` | BLE error classification and gamepad input mapping tests. |
| `internal/controller/` | Backend-independent contract: sections, value types, capabilities, session interface and classified errors. |
| `internal/controller/keylinker/` | The only adapter importing `golinker`; translates KeyLinker reads/writes to the controller contract. |
| `internal/connection/` | Non-UI BLE device types, scan filtering, connection error classification, control transport and remembered-device storage. |
| `assets/` | App icons and embedded controller SVG artwork (`assets.Gamepad`). |
| `locales/` | `en.yaml`, `es.yaml` and generated `catalog_gen.go`. |
| `ui/app_test.go` | `TestMain` required for platform target tests. |

### State and rendering

- `appModel` owns all shared state. Signals come from `core` (`core.NewSignal`, `core.NewCollection`).
- The main shell has three tabs: Gamepad, Connection and Settings. Each tab owns a `base.NewNav[shellRoute]` stack in `appModel` (`gamepadNav`, `connectionNav`, `settingsNav`), rendered through `ui.NavPage`/`ui.NavHeader`; subpages push routes and set `OnDismiss` to reconcile side effects. `appModel.mainTab` selects the visible section.
- The Gamepad screen is ordered into **Configuration** (Button mapping entry for Joysticks, Triggers and Button mapping), **Special functions** (independent Lights, Vibration, Turbo mode and Macros cards) and **Device** (Information and Disconnect). Special cards are shown only when the connected controller capabilities support that section.
- Every configuration option pushes the Gamepad subpage `routeGamepadConfiguration`. Only **Button mapping** shares a segmented sub-navigation between its supported sections (Joysticks, Triggers, Button mapping), shown as in-page tabs on desktop and as a bar above the main bottom bar on phones; **Lights**, **Vibration**, **Turbo mode** and **Macros** open as standalone pages without that subnavigation. There is no second sidebar: the main navigation is an NSGo `ui.TabShell`. Within Button mapping, switching sections updates `configurationSection` in place; the page title and editor follow the selected section while Back returns to Gamepad.
- The feature registry in `ui/configuration_sections.go` is the single place for section metadata, availability, navigation group, titles, summaries and editor dispatch. Adding a feature should register it there instead of adding parallel switches in `ui/gamepad.go`, `ui/configuration_model.go` and the editor files. The editors and configuration state live in the `configuration_*.go` files; `appModel` wires live sessions and navigation through `configuration.ModelProps`.
- The main navigation has no app/dashboard entry: Gamepad, Connection and Settings are the top-level sections around an NSGo `ui.TabShell`.
- The UI and configuration model only talk to `internal/controller.Session`. They read supported sections through capabilities, call `ReadSections` once per session into a saved baseline and editable draft, and call `Write` with exactly one section value. **Restablecer** restores that section from the saved baseline. Never import `golinker` (or another protocol library) outside `internal/controller/keylinker`.
- Every configuration screen has a fixed footer with **Restablecer** (secondary, disabled while clean) and **Guardar** (primary, disabled while clean, invalid or in flight) aligned right. The footer shows pending changes with an amber dot and confirms `Saved`; on phones the main bottom tab bar stays visible while editing.
- Joystick and trigger curves are `controller.AnalogCurve`, the contract's two control points stored as `[x1, y1, x2, y2]` in the 0..255 grid. The line runs from `(0,0)` through both points to `(255,255)`; both points drag in X and Y while staying ordered. `Valid` comes from the contract; the editing helpers (`AnalogCurvePreset`, `AnalogCurvePoint`, `AnalogCurvePresetOf`, `withFirstCurve`/`withSecondCurve`) live in `ui/configuration_controls.go`, with preset curve values exported by `internal/controller`. Each curve has a preset select (**Default**, **Quick**, **Slow**, **Smooth**, **Fine**, **Custom**); dragging a point switches it to **Custom**.
- Controller configuration values are neutral contract types aliased in `ui/controller.go`: `Button`, `ButtonMapping`, `Joysticks`, `Triggers`, `TurboMapping`, `Vibration`, `Lighting`, `Macro`, `StickDirection` and their constants. The KeyLinker adapter fills capability identity and writable macro slot metadata; the UI never needs to know protocol slot button rules.
- Macro editing follows the contract limits: 1-16 steps, 20 ms minimum, 5 ms increments, and keys restricted to GoPad's local `MacroLayout` default palette. Each step can hold buttons, the left and right sticks' eight directions, and the d-pad; d-pad diagonals become two adjacent direction bits. Each event step is written as a hold row followed by a no-button release/pause row. Macros can repeat: the Repeat switch sets `Loop` and the repeat interval stepper writes `Repeat` (5 ms increments, maximum 4095 × 5 ms); disabling Repeat clears `Repeat` to zero. Slots switch through a tab bar and only slots the adapter marks writable are editable. A **Clear macro** action asks for confirmation and resets the selected slot to the default one-step macro for its button (100 ms hold, 20 ms pause), matching golinker `ResetMacros`; steps are compact rows and open a dialog for buttons, directions, hold and pause, so the old button matrix is gone. Each row has a trash button and the step editor has another; both ask for confirmation. Each macro editor shows a compact horizontal step strip with visible scrolling (mouse wheel and arrow buttons scroll it horizontally one step at a time, clamped to the current step count, with arrows disabled at the first/last step), numbered steps with button/stick tokens, hold and pause timing icons with milliseconds, and a repeat badge when enabled. The step editor closes from its X button, Escape, or the backdrop. Hold and pause steppers disable their minus at the minimum of 20 ms.
- **Button mapping** lists every physical entry as source → output, and lights the source in accent while NSGo `gamepad.State` reports that button pressed. Pressing a row opens a dialog that captures the next controller button, with a palette fallback for outputs that cannot be pressed. **Turbo** shows the supported mapping entries with the Fluent A/B/X/Y and trigger icons, cycling Off → Manual → Automatic; global keys are not part of the new mapping type. **Lights** hides the zone picker for a single zone, uses square zone tabs for several, and edits color with an HSV area, a hue slider and the R/G/B sliders.
- `mainContent` renders `m.nav.Stack` (an `core.Stack` internally) and `pageForRoute` wraps each page with `ui.NavPage` + `ui.NavHeader`; page titles use `TitleFunc`, and subpages pass `OnBack`/`BackLabel` for the header back button. Do not build page headers from views in navigation pages.
- Use reactive fields for UI that changes: `ClassFunc`, `StyleFunc`, `ContentFunc`, `SVGFunc`, `core.Show`, `core.Dynamic`.
- Reading `m.cx.Env().Window()` or a signal inside those functions tracks changes. Do **not** read signals eagerly while building a static node unless the value is intentionally fixed at mount.
- The adaptive shell is an NSGo `ui.TabShell` sized with `Widths`: below 640 px a bottom tab bar, from 640 px a leading icon rail, and from 900 px a sidebar on desktop. Sections keep their state and navigation stacks as the form changes. On phones the main bottom tab bar stays visible while editing; Button mapping docks its section sub-navigation directly above it and hides the desktop in-page tabs.
- Phone layout checks use `m.phoneLayout()`; do not add width-based sidebar state. The Gamepad tab icon is the app's gamepad mark.
- The controller preview, live stick tracking, button capture and rumble use NSGo's gamepad API directly: `gamepad.Pads` selects the controller and `gamepad.State` reads the frame's buttons, axes and motion. The preview follows the OS gamepad source even without a KeyLinker connection, so a controller connected through Linux evdev or Windows gamepads appears without a KeyLinker link; KeyLinker options stay hidden until a device is connected. Motion samples come from `gamepad.Pad.Motion` converted from radians to degrees per second, and Xbox layouts hide the gyroscope rows.
- Persisted preferences use `cx.Storage()`: `"locale"`, `"theme"` and `"gamepadManual"`. The **Information** screen loads brand and model and keeps them read-only until **Edit** is pressed, shows the connected controller characteristics and supported features, and offers **View manual** as a separate option that opens a manuals.plus search for brand and model.

### UI conventions

- The visual system is the “calibration bench” theme in `ui/theme.go`: graphite surfaces, Manrope for UI text and JetBrains Mono for numeric readouts, both embedded in `ui/fonts` and registered in `newAppModel`. Cyan (`accent`) is reserved for live state, focus, active selection and primary actions; amber marks unsaved changes; red is destructive. Use the shared tokens (`Card`, `CardHeader`, `MonoValue`, `SectionLabel`, `PrimaryButton`, `Badge`, `Footer`, etc.) instead of raw palette colors.

- Dark-first instrument styling: flat surfaces, moderate radii, no glow/neon.
- Use the shared card classes instead of duplicating surfaces:
  - `cardClass` — rounded bordered surface.
  - `cardHeaderClass` — header strip above rows.
- Use `m.activeSurfaceStyle()` for selected rows, options and open triggers.
- Use `lucide` icons; the app already imports `github.com/nsgo-dev/nsgo/icons/lucide`.
- Keep light and dark variants together in class strings, e.g. `text-[#1b2838] dark:text-[#c6d4df]`.
- Main sections (**Gamepad**, **Connection**, **Settings**) are root pages without a header back button; subsections such as Information, controller configuration, language and theme are pushed pages whose `ui.NavHeader`/system header shows the back button. Titles live in `ui.NavHeader`; subtitles and body copy render inside the page content.
- Add stable `TestID`s for controls and screens. Tests select with `id:`, `label:` and `text:`.
- **UI readability:** write one field per line in every `core` struct literal. Put screen text literals (`TestID`, `Class`, labels) in a local `const`/`var` block at the top of the builder and use those names in the layout tree. Keep builders returning `core.Node`, and pass icon/locale functions directly instead of wrapping them in one-line closures; do not couple UI data to transport/device state.
- Keep accessibility metadata (`LabelFunc`, `Role`, `Selected`, `LiveRegion`) when editing controls.

### Localization

1. Add or edit the key in **both** `locales/en.yaml` and `locales/es.yaml`.
2. Run `go tool nsgo i18n`.
3. Use the generated function through `locales.<Key>(m.cx)`.

Never edit `locales/catalog_gen.go` by hand; it is generated. Keep Spanish and English complete and in sync.

## KeyLinker and input

- Bluetooth discovery and connections use NSGo's `ble` package directly in `connection.go`. The app scans for the KeyLinker service UUIDs exposed by `internal/controller/keylinker` and adapts the connected GATT characteristics to the session transport; there is no `services` package.
- GoPad owns the BLE lifecycle end-to-end through NSGo `ble`. Never import `godbus` or any BlueZ D-Bus API directly, and never shell out to `bluetoothctl`, `busctl` or other external Bluetooth helpers.
- `internal/controller/keylinker` is the only package importing `golinker`. It opens `golinker.Open`, caches info/capabilities/firmware, maps `Read*`/`Write*` methods to `controller.Session`, and classifies errors for the contract. The UI only sees neutral values and section IDs.
- A new controller backend should implement `internal/controller.Session` and convert its values to the contract types; existing editors and screens should not need modifications. Contract and conversion tests live in `internal/controller/` and `internal/controller/keylinker/`.
- `golinker.Open` performs the handshake, loads device info, capabilities and every feature cache, and starts the firmware HTTP lookup in the background. `FirmwareStatus` waits for that lookup, so the characteristics list renders while firmware information is still loading.
- Live input goes through `gamepad.Pads` (to identify the relevant controller) and `gamepad.State` (for the current frame's buttons, axes and motion) in `ui/preview.go`. Rumble uses `gamepad.Rumble`; there are no platform HID readers.
- Tests inject a `deviceConnector` and a fake `controller.Session` through `newAppModel` and `ui_test.go`; production uses `newAppModel(cx, nil)` with NSGo BLE and the KeyLinker adapter.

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
go tool nsgo test -target windows -run 'TestScreenshot'
```

Review the generated screenshots when the change is visual.

## Rules of thumb

- Keep UI code split by feature; build each screen's node in its own root file and reuse shared pieces from `components.go`, `controller.go`, `preview.go` and `theme.go`.
- Prefer small, focused files over growing one screen file.
- Add tests next to the behavior they cover; UI tests belong in `ui_test.go`.
- Do not introduce dependencies without a clear need; the app is pinned to NSGo releases.
- Preserve the existing localization and theme persistence behavior.
