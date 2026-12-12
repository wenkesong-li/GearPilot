# Mouse Control 5.2.0

**简体中文** · [English](README_EN.md) · [下载已发布版本](https://github.com/wenkesong-li/mouse-control/releases) · [查型号](docs/COMPATIBILITY.md) · [反馈问题](https://github.com/wenkesong-li/mouse-control/issues/new?template=bug_report.yml)

在 Windows 上查看鼠标电量、DPI 和回报率。可在底部任务栏和系统托盘同时查看多只鼠标的电量。支持写入的设备还可以保存带备注的配置、恢复历史设置，或把相同的 DPI 应用到多只鼠标。

![浅色简洁分栏下的设备列表、电量和鼠标参数](docs/images/overview.png)

本页截图来自 5.2.0 的界面预览，使用演示数据。设备能读什么、能改什么，以连接后的「设备详情」为准。

## 安装与升级

适用于 **Windows 10 / 11 x64**。先从托盘退出旧版，再选择一种安装方式。发布页以实际标签为准，以下是 5.2.0 的构建文件名。

| 文件 | 使用方式 |
| --- | --- |
| `MouseControl-5.2.0-windows-x64.msi` | 安装到当前用户，在桌面和开始菜单创建快捷方式。适合长期使用和升级。 |
| `MouseControl-5.2.0-windows-x64.zip` | 解压到固定目录，运行 `MouseControl.exe`。适合先试用。 |
| `RazerBattery-5.2.0-windows-x64.zip` | 命令行工具，历史文件名保留，支持多品牌。 |
| `SHA256SUMS.txt` | 用 `Get-FileHash` 核对下载文件。 |

桌面程序使用 [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)。界面与字体已内嵌，无需安装 Go、Node.js 或 Python。登录启动默认关闭。

## 5.2 新功能

### 底部电量条

在「应用设置 → 任务栏 → 底部电量条」选择自动、靠左、靠右或关闭。默认在主屏底部任务栏的空位显示多只鼠标。收起到托盘后仍可查看电量。关闭「显示全部鼠标」可只看当前鼠标。

![多鼠标底部电量条与位置选择](docs/images/strip.png)

- 电量条会避开应用按钮和通知区。空间有限时显示剩余台数。悬停可查看型号、电量和充电状态，单击打开窗口，右击可退出。
- 全屏、任务栏隐藏、空位太小或无法识别按钮边界时，电量条会暂时隐藏。此时可使用托盘或应用按钮。只有电量等级时不会换算成百分比。
- 空位布局参考 [Claude Codex Taskbar](https://github.com/wenkesong-li/claude-codex-taskbar)，使用 Go 和 Win32 独立实现。

### 系统托盘和应用按钮

| 系统托盘 | 任务栏 → 应用按钮 |
| --- | --- |
| ![分设备托盘图标和低电量提醒](docs/images/tray.png) | ![任务栏按钮、常驻、角标和进度条](docs/images/battery.png) |

- 时钟旁默认共用一个图标，显示选中鼠标的电量。开启「每只鼠标一个图标」可分开显示。悬停时优先显示对应设备，再列出其他鼠标，超出提示长度时汇总剩余台数。Windows 可能把部分图标折叠到隐藏区域。
- 「应用按钮」可独立设置选中鼠标的数字角标、按钮进度条和收起后保留按钮。悬停提示由 Windows 控制。按钮进度条在未充电时，20% 及以下请求黄色，10% 及以下请求红色。
- 应用按钮与托盘图标至少保留一个。关闭托盘后低电量提醒也会停用。只想看托盘数字时，可把「底部电量条」设为「关闭」，再关闭「显示任务栏按钮」。

## 设备设置与更新

### 罗技 GPW2 与蜻蜓 F1 Pro 的 DPI

- **罗技 PRO X SUPERLIGHT（GPW2）**　板载模式会显示当前配置的实际档位。选择档位并应用即可切换，不改写板载配置。要输入其他数值，点击设备名下方的「板载模式 · 切换」，确认切换到主机模式后再应用。切回板载模式会重新加载原配置。同步和历史恢复都不会自动切换模式。
- **VGN 蜻蜓 F1 Pro**　适配有线 `3554:F502` 和接收器 `3554:F503`。程序先校验实际档位表。已有数值直接切档，**自定义数值会改写当前档位**，双轴统一，范围 100–26000，步长 50。同步或恢复也遵循同一规则。操作时请关闭 VGN HUB，避免同时改值。无法确认档位时保留电量读取，停止写入。
- **验证范围**　有线 GPW2 已实机只读验证，检测到板载模式、当前索引和五个 DPI 档位。两款鼠标的写入均为模拟测试，F1 Pro 未连接实物。详见[协议参考来源](docs/THIRD_PARTY_NOTICES.txt)。以下分品牌协议文档记录 5.0 的实现，5.1 新增能力以本节为准。

![GPW2 板载模式下的五个 DPI 档位和切换入口](docs/images/gpw2.png)

### 软件更新

从 5.0.0 或更早版本升级时，先手动下载一次 5.2.0。5.1.0 及以上版本可在「应用设置 → 软件更新」点「检查更新」。发现新版后可阅读说明，点「下载更新」查看进度，校验完成后点「安装并重启应用」。请先保存设置，完成或撤销未提交的参数编辑。

- 启动时自动检查默认关闭。启用后只查询 GitHub 正式版，发现新版本时在「应用设置」旁提示。检查请求不包含鼠标型号、设备 ID 或配置历史。
- 桌面版按当前运行位置选择 MSI 或免安装 ZIP，核对 GitHub 的文件摘要和 `SHA256SUMS.txt`。下载中可以取消。校验失败不会安装，退出应用后需要重新下载。
- 免安装版更新需要目录可写。文件替换或启动新进程失败时，程序尝试恢复旧文件。MSI 由 Windows Installer 处理。命令行版仍需手动下载。

![软件更新页面，支持手动检查和启动检查](docs/images/updates.png)

## 设备支持

| 品牌 | 代表系列 | 功能与限制 |
| --- | --- | --- |
| 雷蛇 Razer | 毒蝰、炼狱蝰蛇、巴塞利斯蛇、那伽梵蛇 | 127 个鼠标或接收器 USB 标识。按型号开放电量、DPI 和回报率。新增 Naga V3 Pro 与 Basilisk V4 HyperSpeed 的 USB 查询。 |
| 罗技 Logitech | GPW1–5、G102、G304 X、G502、G703、G903、MX | GPW2 支持板载切档与主机模式。GPW5 增加有线、LIGHTSPEED 和板载配置读取，暂不写入。 |
| 迈从 MCHOSE | A7 Pro、A7 V2 / V3、A5、K7、L7、M7、G3、G7、V7 | 按协议分别读取。初代 A7 Pro 适配有线和接收器，可读电量、DPI、回报率。部分型号只读电量。 |
| VGN 蜻蜓 | F1、F2、3、King | F1 Pro 实验性支持修改 DPI。F2 Master+ 可读 DPI 和回报率。其他型号按接口读取电量。 |
| VXE / ATK | R1、MAD R、X1、F1、A9、NANO 接收器 | 已列出的 USB 或接收器接口只读电量。 |
| 赛睿 SteelSeries | Aerox、Prime、Rival | 部分型号可读电量与充电状态。 |

同一款鼠标的有线、接收器和蓝牙连接可能使用不同协议。目录中的标识包含多种连接方式，不能按标识数量推算鼠标数量。**5.0 的实机验证使用雷蛇 Viper V3 Pro 无线版。GPW5、A7 Pro 和蜻蜓主要通过公开报文与模拟设备验证。** [按 USB 标识查看兼容范围](docs/COMPATIBILITY.md)

![深色圆角面板显示 GPW5 的只读参数](docs/images/gpw5.png)

## 日常使用

1. **选择设备**　连接鼠标，移动一下唤醒后点击「刷新」。点左侧「我的设备」可以折叠或展开列表。设备详情集中在一个弹窗内，能查看连接方式、只读原因和 USB 标识。
2. **设置参数**　对可写设备，输入 DPI 或选择回报率，点对应的「应用」。程序先核对设备，再写入和读回。相同数值会跳过。若提示结果不确定，先刷新核对。
3. **保存与恢复**　在「配置历史」给当前参数添加备注，例如「精细绘图」。同一设备的相同组合会合并。保留全部带备注的组合和最近 30 条无备注记录。恢复只作用于当前鼠标，且需要对应参数可写。
4. **多设备同步**　在左下角选择同步目标。应用 DPI 时依次检查设备范围、步长、双轴能力与只读状态。关闭同步或切换主设备后只操作当前鼠标。回报率和历史恢复不参与同步。
5. **查看电量**　在「应用设置」的「系统托盘」和「任务栏」中分别预览效果。按需切换多设备显示，保存后生效。

![配置备注与恢复按钮](docs/images/history.png)

「主题与样式」可预览跟随系统、浅色、深色，搭配四种强调色及两种布局。关闭窗口时可选最小化到任务栏、隐藏到托盘或退出，也能记住选择。更多操作见[随包说明](docs/GUI_USAGE.txt)。

## 读不到鼠标时

- **只有接收器**　移动鼠标后刷新。若同时插着线和接收器，分别测试两条连接。GPW5 的接收器标识 `046D:C54D` 可能与其他鼠标共用，程序会进一步核对实际型号。
- **有电量、没有 DPI**　查看「设备详情」。部分接口只提供电量。迈从用户可先退出 M HUB 或关闭网页驱动，再刷新。初代 A7 Pro 与 A7 V3 使用不同的控制接口。
- **显示未知或只读**　休眠、占用、非标准报文和固件差异都可能限制读取。没有有效读数时不会补为 0%。工具不自动切换罗技板载模式。
- **反馈问题**　提供软件版本、鼠标全名、连接方式、VID/PID 和错误文字即可。公开截图前遮住设备 ID、序列号及个人信息。

![迈从 A7 Pro 的单窗口设备详情](docs/images/details.png)

## 命令行

在解压后的 CLI 目录用 PowerShell 运行。无参数启动可进入交互菜单。

```powershell
.\RazerBattery.exe -once
.\RazerBattery.exe -details
.\RazerBattery.exe -watch 30
.\RazerBattery.exe -supported
.\RazerBattery.exe -h
```

多只鼠标连接时，修改参数需要使用 `-details` 输出的完整设备 ID。以下命令只适用于允许写入的设备。

```powershell
.\RazerBattery.exe -device '完整设备 ID' -set-dpi 1600
.\RazerBattery.exe -device '完整设备 ID' -set-dpi 1600,1200
.\RazerBattery.exe -device '完整设备 ID' -set-rate 1000
```

## 开发与资料

构建 5.2.0 时，打包命令为 `python scripts/release-package.py package --tag v5.2.0 --output dist/release-5.2.0`。下面的开发文档以 5.0.0 为例。

- [构建、测试、打包和参考仓库](docs/DEVELOPMENT.md) · [前端预览](frontend/README.md) · [网页端范围](docs/WEB_FEASIBILITY.md)
- [雷蛇协议与逐型号表](docs/MOUSE_PROTOCOL.md) · [罗技 HID++](docs/LOGITECH_PROTOCOL.md) · [接收器路由](docs/LOGITECH_RECEIVERS.md)
- [迈从协议](docs/MCHOSE_PROTOCOL.md) · [迈从 0x4D 自愿采集说明](docs/MCHOSE_CAPTURE.md) · [蜻蜓、VXE 与 ATK 协议](docs/VGN_PROTOCOL.md)
- [第三方许可与来源](docs/THIRD_PARTY_NOTICES.txt)

作者　文可颂 · [GitHub](https://github.com/wenkesong-li)
