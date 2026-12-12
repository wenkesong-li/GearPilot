# Mouse Control 5.0.0

[简体中文](README.md) · **English** · [Published builds](https://github.com/wenkesong-li/mouse-control/releases) · [Device catalog](docs/COMPATIBILITY.md) · [Report a problem](https://github.com/wenkesong-li/mouse-control/issues/new?template=bug_report.yml)

Check mouse battery, DPI and polling rate on Windows. The system tray and taskbar follow the selected mouse. On supported devices, you can change settings, restore a saved combination or apply the same DPI to several mice.

![Light layout with five devices, battery level, sensitivity and polling rate](docs/images/overview.png)

The desktop UI is in Chinese. Screenshots show the 5.0.0 preview with sample data. Open **设备详情** (Device details) to check what your mouse actually reports.

## Install or upgrade

Use Windows 10 or 11 x64. Exit the previous version from the tray before upgrading. Look for the version tag on the release page. The files built for 5.0.0 are listed below.

| File | Purpose |
| --- | --- |
| `MouseControl-5.0.0-windows-x64.msi` | Per-user installation with a Start menu shortcut. |
| `MouseControl-5.0.0-windows-x64.zip` | Portable desktop build. Extract it and run `MouseControl.exe`. |
| `RazerBattery-5.0.0-windows-x64.zip` | Multi-brand CLI with its original executable name. |
| `SHA256SUMS.txt` | Checksums for the MSI, both archives and third-party notices. |

The GUI requires [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/). Fonts and UI assets are embedded. Go, Node.js and Python are only needed for development.

## Device support in 5.0

| Family | Coverage |
| --- | --- |
| Razer | 127 USB product IDs across mice and receivers. Battery, DPI and polling capabilities vary. Naga V3 Pro and Basilisk V4 HyperSpeed have new read-only USB support. |
| Logitech | HID++ discovery for GPW generations 1–5, G-series, MX and compatible trackballs. PRO X2 SUPERSTRIKE (GPW5) supports read-only USB and LIGHTSPEED queries, including selected onboard profile data. |
| MCHOSE | Original A7 Pro, A7 V2 and V3 variants, and selected A5, K7, L7, M7, G3, G7 and V7 models. Battery, DPI and rate are read-only where available. |
| VGN | Selected Dragonfly F1, F2, 3 and King variants report battery. F2 Master+ can also report DPI and rate. |
| VXE and ATK | Battery queries for selected R1, MAD R, F1, X1 and A9 devices and NANO receivers. |
| SteelSeries | Battery and charging on selected Aerox, Prime and Rival devices. |

A product ID can represent a receiver or a cable connection. One model may have multiple IDs. The 5.0 hardware check used a Razer Viper V3 Pro receiver. GPW5, A7 Pro and Dragonfly support was tested with public protocol records and simulations. See the [compatibility tables](docs/COMPATIBILITY.md) for exact IDs and limitations.

![GPW5 preview in the dark layout with read-only controls](docs/images/gpw5.png)

## Using the desktop app

1. Wake the mouse and click **刷新** (Refresh). Select a mouse in **我的设备** (My devices). Click the section heading to collapse the list.
2. On a writable mouse, set a DPI or polling rate and use its Apply button. The app checks the device and reads the setting back. Refresh after an uncertain result.
3. Open **配置历史** (History) to add a note, restore settings or delete a record. Identical combinations merge. Each device retains all named records and its latest 30 unnamed records. Restoring affects only that device.
4. Open **多设备同步** (Sync) to choose targets for the next DPI changes. The app checks ranges, steps, independent axes and write access. Turn sync off or change the primary device to clear the selection. Polling rate and history restoration remain local to the selected mouse.
5. Under **应用设置** (Settings), choose startup, automatic refresh, close behavior and battery indicators. Keep the app on the taskbar to see its badge or progress bar. Hiding to the tray removes the taskbar button.

| Configuration history | Battery display |
| --- | --- |
| ![Named settings and restore controls](docs/images/history.png) | ![Tray, taskbar and low-battery settings](docs/images/battery.png) |

**主题与样式** (Appearance) offers system, light and dark themes, four accent colors and two layouts. Closing the window can minimize it, hide it in the tray or exit. You can save your choice.

## Troubleshooting

- **Only a receiver appears.** Wake the mouse and refresh. Test the receiver and cable separately. A shared receiver ID such as `046D:C54D` cannot identify the paired model on its own.
- **Only battery is available.** Check Device details. Some interfaces expose only battery. For MCHOSE, close M HUB or the browser driver before retrying. The original A7 Pro and A7 V3 use different protocols.
- **Controls are disabled.** Firmware, connection type, an occupied interface or onboard mode can restrict access. GPW5 live readings can lag behind profile changes. The app never switches onboard mode automatically.
- **Reporting a problem.** Include the app version, full mouse model, connection, USB VID/PID and error text. Redact device paths, serial numbers and personal details.

![MCHOSE A7 Pro details in a single dialog](docs/images/details.png)

## CLI

Extract the CLI archive and run the executable from PowerShell. Without arguments it opens an interactive menu when attached to a console.

```powershell
.\RazerBattery.exe -once
.\RazerBattery.exe -details
.\RazerBattery.exe -watch 30
.\RazerBattery.exe -supported
.\RazerBattery.exe -h
```

For writable devices, select the full ID shown by `-details`. This is required when several mice are connected.

```powershell
.\RazerBattery.exe -device 'full device ID' -set-dpi 1600
.\RazerBattery.exe -device 'full device ID' -set-dpi 1600,1200
.\RazerBattery.exe -device 'full device ID' -set-rate 1000
```

## Development

[Build and packaging](docs/DEVELOPMENT.md) · [Frontend preview](frontend/README.md) · [Browser feasibility](docs/WEB_FEASIBILITY.md) · [Third-party notices](docs/THIRD_PARTY_NOTICES.txt)

Protocol notes cover [Razer](docs/MOUSE_PROTOCOL.md), [Logitech HID++](docs/LOGITECH_PROTOCOL.md), [receiver routing](docs/LOGITECH_RECEIVERS.md), [MCHOSE](docs/MCHOSE_PROTOCOL.md) and [VGN, VXE and ATK](docs/VGN_PROTOCOL.md).

[文可颂 on GitHub](https://github.com/wenkesong-li)
