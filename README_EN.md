<img src="frontend/src/assets/icon.png" width="64" height="64" alt="">

# GearPilot · Peripheral Manager

[简体中文](README.md) · [Compatibility](docs/COMPATIBILITY.md) · [User guide in Chinese](docs/GUI_USAGE.txt) · [Report a problem](https://github.com/wenkesong-li/GearPilot/issues/new?template=bug_report.yml)

GearPilot, formerly Mouse Control, shows keyboard and mouse batteries together on Windows. Save and restore mouse DPI and polling rates, or customize keys, Fn functions, lighting and macros on compatible keyboards. The desktop interface is in Chinese.

## Download 6.0.0

**[Windows installer](https://github.com/wenkesong-li/GearPilot/releases/download/v6.0.0/GearPilot-6.0.0-windows-x64.msi)** · **[Portable ZIP](https://github.com/wenkesong-li/GearPilot/releases/download/v6.0.0/GearPilot-6.0.0-windows-x64.zip)** · [CLI ZIP](https://github.com/wenkesong-li/GearPilot/releases/download/v6.0.0/RazerBattery-6.0.0-windows-x64.zip) · [SHA-256 checksums](https://github.com/wenkesong-li/GearPilot/releases/download/v6.0.0/SHA256SUMS.txt) · [Release notes](https://github.com/wenkesong-li/GearPilot/releases/tag/v6.0.0)

> **Upgrading from Mouse Control requires a manual download.** The old updater rejects the repository redirect and expects the previous filenames. Exit the old app from the tray, then install or extract GearPilot. Your app preferences and mouse history carry over. If you ran a local preview, exit it before switching to the release build.

Use **Windows 10 or 11 x64** with the [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/). The desktop application includes the interface and fonts.

- **MSI** installs for the current user and creates desktop and Start menu shortcuts. To run at sign-in, open **应用设置 → 常规** (Settings → General).
- **Portable** users should extract the entire ZIP to a permanent writable directory and run `GearPilot.exe`. If the old copy starts at sign-in, turn that setting off before exiting it and enable it again in the new copy.
- **CLI** retains the name `RazerBattery.exe`. Use the desktop app for onboard keyboard settings. To verify a download, compare PowerShell’s `Get-FileHash` result with the checksums above.

## What changed in 6.0

- [Battery monitoring](#keyboard-and-mouse-batteries) adds device tabs, brand search, more wireless receivers and Windows Bluetooth readings.
- [Keyboard controls](#experimental-keyboard-controls) cover specific AULA F75, AJAZZ AK820 Pro, MCHOSE G75 V2 and CHERRY MX 8.3 TKL interfaces.
- [GPW3 and DPI shortcuts](#gpw3-and-dpi-shortcuts) adds support for variable DPI steps, explicit mode switching and editable shortcuts.

## Keyboard and mouse batteries

Expand **我的设备** (My devices) and switch between **全部 / 键盘 / 鼠标** (All / Keyboards / Mice). Search by brand or model in **应用设置 → 支持的品牌**. Open **设备详情** to check the connection and any read-only restrictions. The screenshots use simulated device data.

![Keyboard tab, connection and battery state](docs/images/multibrand.png)

The catalog covers **25 brands, including 23 with keyboard entries**. Examples include Logitech MX Keys, Razer BlackWidow V3 Pro, ASUS ROG Azoth, Keychron K5 Max and CHERRY MX 8.3 TKL. Bluetooth devices can also appear when Windows provides both device type and battery data. Check the [compatibility table](docs/COMPATIBILITY.md) for specific interfaces and limitations.

With automatic refresh on, GearPilot normally scans every 30 seconds. It retries missing readings every 5 seconds and scans about a second after resume or connection changes. To avoid waking certain wireless keyboards, it queries them only after recent input, waiting at least 10 minutes after a valid reading or a minute after failure. Windows controls Bluetooth battery updates.

## Experimental keyboard controls

Back up the keyboard with its vendor utility and close other drivers first. Choose the correct connection under **键盘**. Battery and configuration interfaces can differ. The table covers ANSI layouts. **All keyboard writes were tested in simulation only.** Battery, keys and profiles were read on a physical CHERRY MX 8.3 TKL.

| Keyboard | Required connection | Controls and limits |
| --- | --- | --- |
| AULA F75 | Wired USB `258A:010C` | Base and Fn mappings, lighting and macros. Supports key and light readback. Test the macro by pressing the key. |
| AJAZZ AK820 Pro | 2.4 GHz receiver `0C45:FDFD` | Base and Fn mappings, lighting and macros. Firmware reserves some Fn combinations. Verify the result manually. |
| MCHOSE G75 V2 | Wired USB `3837:2021` | Base and Fn mappings, lighting and macros in the active profile. Reuses an identical macro or allocates a free slot. |
| CHERRY MX 8.3 TKL, non-Pro | 2.4 GHz receiver `046A:01DB`, revision `0110` | Remapping, moving the Fn key, per-key lighting, macros, three profiles and wireless polling rate. Custom Fn combinations are unavailable. |

> **Writing a macro on F75 or AK820 Pro replaces the entire onboard macro library and can affect other bindings.** Each macro is limited to 96 steps and 30 seconds. Recording requires focus in the recording field. Press Esc or move focus away to stop. Keep sensitive input out of recordings.

Select a key on the diagram and edit the assignment. Review the device and affected settings in **预览更改** before confirming. If the result is uncertain, reload the configuration or test the keys and lighting before attempting another write.

| G75 V2 · Fn mapping | CHERRY MX 8.3 TKL · Onboard controls |
| --- | --- |
| ![Fn and C mapped to F9](docs/images/keyboard75.png) | ![CHERRY keyboard controls](docs/images/keyboard.png) |

## Tray and taskbar batteries

### Battery strip

Open **应用设置 → 任务栏 → 底部电量条** (Settings → Taskbar → Battery strip). Choose automatic, left, right or off. By default the strip shows multiple devices in a free area of the primary display’s bottom taskbar, even when the main window is hidden. Turn off **显示全部设备** to show just the selected device.

![Multiple device batteries and placement controls](docs/images/strip.png)

- The strip avoids application buttons and the notification area. It shows a count when devices do not fit. Hover for names, battery readings and charging status. Click to open the window or right-click to exit.
- The strip hides during full-screen use, while the taskbar is hidden, or when it cannot find enough free space. The tray and application button remain available if enabled. Battery levels without a percentage are never converted to guessed numbers.
- Placement follows the example of [Claude Codex Taskbar](https://github.com/wenkesong-li/claude-codex-taskbar), with an independent Go and Win32 implementation.

### System tray and application button

| System tray | Taskbar → Application button |
| --- | --- |
| ![Separate icons and alerts](docs/images/tray.png) | ![Application button, badge and progress bar](docs/images/battery.png) |

- The shared tray icon shows the selected device. Enable **每台设备一个图标** for separate icons. Hover for a summary with the corresponding device first. Long lists end with a count. Windows may move icons into the overflow menu.
- Under **应用按钮**, control the selected device’s badge, progress bar and whether to keep the button when hiding the window. Windows controls the thumbnail tooltip and the final colors. The progress bar requests yellow at 20% and red at 10% while discharging.
- Keep at least one entry available. Disabling the tray also disables low battery notifications. For a tray-only setup, turn off the strip and then disable the application button.

## Mouse settings and updates

![Mouse DPI and polling rate](docs/images/overview.png)

### GPW3 and DPI shortcuts

**Logitech PRO X SUPERLIGHT 2 (GPW3)** now handles DPI ranges with shared endpoints and varying steps across report pages. In onboard mode, DPI and polling rate are read-only. Select **切换到主机模式** (Switch to host mode) and confirm before applying custom values. Switching back reloads the stored profile.

Add or remove values under **应用设置 → 常用 DPI** and select **保存设置**. The default list runs from 400 to 3200 in steps of 100. Mice share the list. The home screen filters it by the device’s range and step and shows four values per row. Scroll for more. Saving the list leaves hardware settings unchanged. Device-specific stages take priority.

| GPW3 · Onboard mode | DPI shortcuts · Custom values |
| --- | --- |
| ![GPW3 mode switch](docs/images/gpw3.png) | ![Add, remove or reset shortcuts](docs/images/presets.png) |

[PR #1](https://github.com/wenkesong-li/GearPilot/pull/1) reports a read-only check on a physical GPW3 over LIGHTSPEED with nine ranges from 100 to 44000 DPI. Mode changes and DPI writes were simulated.

### Logitech GPW2 and VGN Dragonfly F1 Pro DPI

- **PRO X SUPERLIGHT (GPW2)** shows the active onboard profile’s actual DPI stages. Select an existing stage and apply without rewriting onboard memory. To enter another value, click **板载模式 · 切换** under the mouse name, confirm host mode and apply the new DPI. Returning to onboard mode reloads the stored configuration. Sync and restore never switch modes automatically.
- **Dragonfly F1 Pro** supports wired `3554:F502` and receiver `3554:F503` interfaces when the stage table passes validation. Existing values select a stage. **Other values replace the active stage** in 50 DPI steps from 100 to 26000 with equal axes. This also applies to sync and restore. Close VGN HUB before editing. If stage validation fails, battery reporting remains independent.
- **Validation** covered read-only access to a wired GPW2, including its mode, active index and five stages. Writes for both devices were simulated. No F1 Pro was connected. See the [protocol sources](docs/THIRD_PARTY_NOTICES.txt).

![GPW2 profile stages and mode control](docs/images/gpw2.png)

### Software updates

In GearPilot, open **应用设置 → 软件更新** (Settings → Software updates) to check for a newer version.

- Startup checks are off by default. When enabled, the app checks GitHub for stable releases and marks Settings when an update is available. The request includes no device IDs, model names or profiles.
- The app selects the MSI or portable ZIP based on the running copy. It checks the GitHub asset digests and `SHA256SUMS.txt` before installation. You can cancel a download. Closing the app discards the download.
- Portable updates require a writable directory. If file replacement or process launch fails, the app attempts to restore the old files. Windows Installer handles MSI upgrades. CLI updates are manual.

![Software update settings](docs/images/updates.png)

## Mouse compatibility

| Family | Coverage |
| --- | --- |
| Razer | 127 USB product IDs across mice and receivers. Battery, DPI and polling capabilities vary. Naga V3 Pro and Basilisk V4 HyperSpeed have new read-only USB support. |
| Logitech | HID++ discovery for GPW generations 1–5, G-series, MX and compatible trackballs. PRO X2 SUPERSTRIKE (GPW5) supports read-only USB and LIGHTSPEED queries, including selected onboard profile data. |
| MCHOSE | Original A7 Pro, A7 V2 and V3 variants, and selected A5, K7, L7, M7, G3, G7 and V7 models. Battery, DPI and rate are read-only where available. |
| VGN | F1 Pro has experimental DPI controls. Selected Dragonfly F1, F2, 3 and King variants report battery. F2 Master+ can also report DPI and rate. |
| VXE and ATK | Battery queries for selected R1, MAD R, F1, X1 and A9 devices and NANO receivers. |
| SteelSeries | Battery and charging on selected Aerox, Prime and Rival devices. |
| ASUS ROG, DAREU, Keychron, Akko | Battery readings for selected Harpe, Keris, A980 Pro, M series and V9 Dash Pro interfaces. Keychron requires a compatible 1K Link receiver. |

Wired, receiver and Bluetooth interfaces can differ for the same mouse. GPW2 and Viper V3 Pro passed physical read-only checks. GPW5, A7 Pro and Dragonfly support is primarily based on recorded reports and simulations. [Look up a VID/PID](docs/COMPATIBILITY.md).

![GPW5 preview in the dark layout with read-only controls](docs/images/gpw5.png)

## Mouse profiles and daily use

1. Wake the mouse and click **刷新** (Refresh). Select a mouse in **我的设备** (My devices). Click the section heading to collapse the list.
2. On a writable mouse, set a DPI or polling rate and use its Apply button. The app checks the device and reads the setting back. Refresh after an uncertain result.
3. Open **配置历史** (History) to add a note, restore settings or delete a record. Identical combinations merge. Each device retains all named records and its latest 30 unnamed records. Restoring affects only that device.
4. Open **多设备同步** (Sync) to choose targets for the next DPI changes. The app checks ranges, steps, independent axes and write access. Turn sync off or change the primary device to clear the selection. Polling rate and history restoration remain local to the selected device.
5. Under **应用设置** (Settings), choose startup, automatic refresh, close behavior and battery indicators. Preview the battery strip, tray icons and application button, then save your changes.

![Named settings and restore controls](docs/images/history.png)

**主题与样式** (Appearance) offers system, light and dark themes, four accent colors and two layouts. Closing the window can minimize it, hide it in the tray or exit. You can save your choice.

## Troubleshooting

- **The keyboard shows only battery.** Check the connection, revision and layout listed above. Wake it with a keypress and refresh. Bluetooth battery reporting has no key mapping controls.

- **Only a receiver appears.** Wake the mouse and refresh. Test the receiver and cable separately. A shared receiver ID such as `046D:C54D` cannot identify the paired model on its own.
- **Only battery is available.** Check Device details. Some interfaces expose only battery. For MCHOSE, close M HUB or the browser driver before retrying. The original A7 Pro and A7 V3 use different protocols.
- **Controls are disabled.** Firmware, connection type, an occupied interface or onboard mode can restrict access. GPW5 live readings can lag behind profile changes. The app never switches onboard mode automatically.
- **Reporting a problem.** Include the app version, full device model, connection, USB VID/PID and error text. Redact device paths, serial numbers and personal details.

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

For 6.0.0, use `python scripts/release-package.py package --tag v6.0.0 --output dist/release-6.0.0` for the packaging step.

[Build and packaging](docs/DEVELOPMENT.md) · [Frontend preview](frontend/README.md) · [Browser feasibility](docs/WEB_FEASIBILITY.md) · [Third-party notices](docs/THIRD_PARTY_NOTICES.txt)

Protocol notes cover [Razer](docs/MOUSE_PROTOCOL.md), [Logitech HID++](docs/LOGITECH_PROTOCOL.md), [receiver routing](docs/LOGITECH_RECEIVERS.md), [MCHOSE](docs/MCHOSE_PROTOCOL.md) and [VGN, VXE and ATK](docs/VGN_PROTOCOL.md).

Open **应用设置 → 关于我们** (Settings → About) for [文可颂’s GitHub profile](https://github.com/wenkesong-li) and the [GearPilot repository](https://github.com/wenkesong-li/GearPilot).

![About with separate author and repository links](docs/images/about.png)
