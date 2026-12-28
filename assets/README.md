# `assets`

App icons and embedded controller SVG artwork.

- `Icon.png` / `Icon-mark.png`: app icon referenced by `nsgo.yaml` and the
  project README.
- `gamepad/`: controller base drawings and button/stick overlays.
- `assets.go`: embeds `gamepad/*.svg` as `assets.Gamepad` so the UI can render
  the artwork on every platform without loading files from disk at runtime.

`go:embed` only allows embedding files below the package directory, so the
small `assets.go` file is required to keep the SVGs in `assets/gamepad/` while
the UI package consumes them.
