# InputSwitch

Switch monitor inputs with a single action. InputSwitch is a portable Windows application and a Stream Deck plugin powered by the same DDC/CI engine.

## Download

| Edition | Download |
| :--- | :--- |
| Standalone | [InputSwitch.exe](https://github.com/Rirzon/InputSwitch/releases/latest/download/InputSwitch.exe) |
| Stream Deck | [InputSwitch.streamDeckPlugin](https://github.com/Rirzon/InputSwitch/releases/latest/download/InputSwitch.streamDeckPlugin) |

Choose one edition. Neither requires the other.

## Features

- Automatic monitor detection on every operation
- Toggle and direct input selection
- Configurable inputs and display selection
- Support for duplicate and extended display layouts
- No administrator privileges required
- Local operation without telemetry

## Requirements

- Windows 10 or 11 (x64)
- A monitor that supports DDC/CI input selection
- Stream Deck 7.1 or later for the plugin

## Standalone

Place `InputSwitch.exe` in a permanent location and run it to toggle between DisplayPort 1 and HDMI 1 on the primary display. No installation is required.

To configure the application, open a terminal in its folder and run:

```cmd
InputSwitch.exe settings
```

Other commands:

| Command | Action |
| :--- | :--- |
| `InputSwitch.exe probe` | Inspect available monitors |
| `InputSwitch.exe a` | Select input A |
| `InputSwitch.exe b` | Select input B |
| `InputSwitch.exe help` | Show available commands |

Assign the executable or a shortcut to any macro pad that can launch Windows applications. Settings are stored in `%LOCALAPPDATA%\InputSwitch\settings.json`. Delete this file to reset the defaults. The application exits after each operation.

## Stream Deck

1. Open `InputSwitch.streamDeckPlugin` to install it.
2. Add **InputSwitch > Switch Input** to a key.
3. Select a monitor, mode and input ports.

Each key has independent settings. Refresh monitors after changing the display layout. The button image can display the last accepted input command or be customized manually. The plugin includes its own input engine.

## Compatibility

InputSwitch has been tested with both editions on an ASUS ROG Strix XG27ACG using an Elgato HD60 X in a duplicated display setup. Other monitor models and display layouts have not been verified on physical hardware.

Automatic (Primary) selects a single readable DDC/CI device on the primary logical display. If more than one device matches, the operation stops instead of selecting one arbitrarily. Extended displays can be selected by their Windows display identifier, which may change when devices are reconnected.

Input codes vary by monitor. Custom codes are available for inputs outside the presets. Some monitors stop responding to DDC/CI after switching away from the PC input. InputSwitch cannot control an unreachable monitor. An accepted command does not guarantee a physical input change.

The Windows executable is unsigned. The plugin is distributed independently and has not been reviewed for Elgato Marketplace distribution.

## Build

Install Go 1.23 or later on Windows. Run `build.ps1` from the repository root using PowerShell. The script runs the core tests and creates both release files in `dist`.

## License

[MIT](LICENSE)
