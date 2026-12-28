<p align="center">
  <img src="assets/Icon.png" alt="GoPad icon" width="144" height="144" />
</p>

<h1 align="center">GoPad</h1>

<p align="center">Configure your controller. No accounts, no profiles, just play.</p>

**English** · [Español](README.es.md)

GoPad is a Linux app for configuring compatible Bluetooth controllers. It
reads your controller's current settings, lets you edit them, and writes back
only the section you change.

## Installation

GoPad is currently available for Linux (x64 and ARM64). Download the package
that matches your distribution and architecture from the releases page:

- **AppImage** (portable, any Linux distribution):

  ```sh
  chmod +x gopad-0.1.0-linux-<arch>.AppImage
  ./gopad-0.1.0-linux-<arch>.AppImage
  ```

- **Debian/Ubuntu** (`.deb`):

  ```sh
  sudo apt install ./gopad-0.1.0-linux-<arch>.deb
  ```

- **Arch Linux** (`.pkg.tar.gz`):

  ```sh
  sudo pacman -U ./gopad-0.1.0-linux-<arch>.pkg.tar.gz
  ```

Replace `<arch>` with `x64` for Intel/AMD or `arm64` for ARM.

After installing the `.deb` or Arch package, start **GoPad** from your
application menu or by running `gopad` in a terminal.

## Using GoPad

### 1. Connect your controller

1. Turn on your controller and put it in pairing mode.
2. Open the **Connection** section.
3. Wait for GoPad to scan for nearby controllers.
4. Select **Connect** next to your controller.

Compatible controllers appear with a **Compatible** label. Unsupported devices
are marked **Not compatible**.

Once connected, GoPad shows the controller in the **Connection** section and
enables the configuration options supported by that controller.

### 2. Check the live preview

The **Gamepad** section shows a live preview of your controller. Press buttons,
move the sticks and pull the triggers to verify that GoPad is receiving input.
Supported motion data is displayed below the preview.

### 3. Configure your controller

Available options depend on what your controller supports. Unsupported options
are hidden automatically.

**Button mapping**

- **Joysticks** — adjust stick behavior and response curves.
- **Triggers** — adjust trigger behavior and response curves.
- **Button mapping** — remap physical buttons to different outputs.

When editing a curve, choose a preset (**Default**, **Quick**, **Slow**,
**Smooth**, **Fine** or **Custom**) or drag the two control points. Dragging a
point switches the curve to **Custom**.

To remap a button, select its row and press the button you want to assign.

**Special functions**

- **Lights** — change LED color and zone settings.
- **Vibration** — adjust vibration strength.
- **Turbo mode** — cycle each supported button between **Off**, **Manual** and
  **Automatic**.
- **Macros** — record button and stick sequences. Each step has a minimum hold
  and pause of 20 ms, with 5 ms increments. Macros can repeat, and you can
  clear a macro slot to restore its default.

Each configuration screen has **Reset** and **Save** buttons in the footer.
Edits stay as a draft until you press **Save**, and only the current section is
written to the controller. **Reset** restores that section to the values last
read from the controller.

### 4. View controller information

Open **Information** to see the controller's name, characteristics, firmware
status and supported features. Press **Edit** to set a custom brand and model,
and use **View manual** to search for the controller's manual online.

### 5. Settings

Use **Settings** to switch between English and Spanish, and between light and
dark themes.

## Disconnecting

Open **Connection** and select **Disconnect** to release the controller.
