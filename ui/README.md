# `ui`

GoPad's user interface package: application shell, shared screens, reusable
components, theme and controller configuration editors.

## Files

| File | Responsibility |
| --- | --- |
| `app.go` | `Root`/`Shutdown`, adaptive `ui.TabShell` navigation, headers and empty states. |
| `appmodel.go` | Shared state, signals, session lifecycle and navigation side effects. |
| `connection.go` | Connection screen and BLE scan/connect orchestration. |
| `controller.go` | UI aliases for the controller contract, controller icons and app mark. |
| `preview.go` | Live controller preview, artwork, button rendering and NSGo gamepad input. |
| `gamepad.go` | Gamepad root screen with Configuration, Special functions and Device cards. |
| `information.go` | Information, characteristics and manual screens. |
| `settings.go` | Settings, language and theme screens. |
| `configuration_sections.go` | Configuration shell, mapping tabs, page header and declarative feature registry. |
| `configuration_model.go` | Draft/baseline state, async load/save and section dispatch. |
| `configuration_controls.go` | Shared controls, key vocabulary, stick tracking and curves. |
| `configuration_mapping.go` | Joysticks, triggers and button mapping editors. |
| `configuration_special.go` | Lights, vibration, turbo and macros editors. |
| `components.go` | Stateless reusable controls: rows, cards, choices, tabs, steppers and direction pads. |
| `theme.go` | Light/dark palettes, `Theme()`, shared style tokens and embedded fonts in `fonts/`. |
| `host_test.go` | Links the NSGo test host so `nsgo test -target` captures real screenshots. |

Tests live in `ui_test.go`, `configuration_test.go`, `controller_test.go`,
`app_test.go` and `host_test.go`.

## Adding a configuration section

1. Add its section ID, value type and capability fields in
   `internal/controller` when needed.
2. Implement reading/writing in each backend adapter that supports it.
3. Register the section in `featureList()` in `configuration_sections.go` with
   group, navigation, icon, title, summary, capability check and editor.
4. Implement its editor and register it in `Model.Editor`.
5. Use `controller.Session` and neutral contract values only.

The registry automatically drives availability, Gamepad cards, Button mapping
tabs, page title and editor dispatch.

## UI conventions

- Keep each screen's node construction in its own root function and reuse
  `components.go`, `theme.go` and `controller.go`.
- Add stable `TestID`s for controls and screens.
- Use reactive `ClassFunc`, `StyleFunc`, `ContentFunc`, `SVGFunc`,
  `core.Show` and `core.Dynamic` for changing state.
- Add new user-facing strings to both `locales/en.yaml` and `locales/es.yaml`,
  then run `go tool nsgo i18n`.
