<img src="frontend/src/assets/icon.png" width="64" height="64" alt="">

# GearPilot · 外设管理

[English](README_EN.md) · [兼容性表](docs/COMPATIBILITY.md) · [使用说明](docs/GUI_USAGE.txt) · [反馈问题](https://github.com/wenkesong-li/GearPilot/issues/new?template=bug_report.yml)

GearPilot（原 Mouse Control）在 Windows 上集中显示键盘和鼠标的电量。可以为鼠标保存多组 DPI 与回报率，为兼容键盘修改键位、Fn 功能、灯光和宏。

## 下载 6.0.0

**[安装版 MSI](https://github.com/wenkesong-li/GearPilot/releases/download/v6.0.0/GearPilot-6.0.0-windows-x64.msi)** · **[免安装 ZIP](https://github.com/wenkesong-li/GearPilot/releases/download/v6.0.0/GearPilot-6.0.0-windows-x64.zip)** · [命令行 ZIP](https://github.com/wenkesong-li/GearPilot/releases/download/v6.0.0/RazerBattery-6.0.0-windows-x64.zip) · [SHA-256 校验值](https://github.com/wenkesong-li/GearPilot/releases/download/v6.0.0/SHA256SUMS.txt) · [发布说明](https://github.com/wenkesong-li/GearPilot/releases/tag/v6.0.0)

> **从 Mouse Control 升级请手动下载。** 旧版更新器无法跟随仓库改名后的重定向，也无法识别新包名。先从托盘退出旧版，再安装或解压新版。原有应用设置和鼠标配置历史会保留。如使用过本地预览版，也建议先退出再换成正式版。

适用于 **Windows 10 / 11 x64**。桌面版需要 [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)，界面和字体随程序提供。

- **安装版**适合日常使用。MSI 安装到当前用户，创建桌面和开始菜单快捷方式。登录启动可在「应用设置 → 常规」中开启。
- **免安装版**请完整解压到可写的固定目录，运行 `GearPilot.exe`。如原来开启了登录启动，请在退出旧版前关闭，换到新目录后重新开启。
- **命令行版**保留 `RazerBattery.exe` 文件名。键盘板载管理请使用桌面版。需要手动核验文件时，用 PowerShell 的 `Get-FileHash` 对照上方校验值。

## 6.0 有哪些变化

- [键鼠电量](#在一处查看键鼠电量)加入键盘和鼠标分类、品牌搜索、更多无线接收器与 Windows 蓝牙电量。
- [键盘管理](#键盘管理实验性)适配狼蛛 F75、黑爵 AK820 Pro、迈从 G75 V2 和樱桃 MX 8.3 TKL 的指定接口。
- [GPW3 和常用 DPI](#gpw3-和常用-dpi)修复分段范围解析，支持手动切换控制模式和编辑快捷档位。

## 在一处查看键鼠电量

「我的设备」可折叠，使用「全部 / 键盘 / 鼠标」切换分类。到「应用设置 → 支持的品牌」输入中文名、英文名或型号，查看适配的连接方式。点击「设备详情」可核对接口和只读原因。下方截图均使用模拟数据展示界面。

![键盘分类、设备电量与当前连接状态](docs/images/multibrand.png)

目录涵盖 **25 个键鼠品牌，其中 23 个有键盘条目**。例如罗技 MX Keys、雷蛇 BlackWidow V3 Pro、华硕 ROG Azoth、Keychron K5 Max 和樱桃 MX 8.3 TKL。Windows 已识别类型且提供电量的蓝牙键鼠也能显示。具体功能取决于型号、固件和连接方式，详见[兼容性表](docs/COMPATIBILITY.md)。

开启「自动刷新」后，正常每 30 秒刷新，掉线或读数无效时每 5 秒重试，系统唤醒或设备连接变化后约 1 秒重新扫描。部分无线键盘会被查询唤醒，程序仅在近期有输入时查询，成功后间隔至少 10 分钟，失败后 1 分钟再试。蓝牙电量由 Windows 更新。

## 键盘管理（实验性）

先用原厂工具备份重要配置，退出其他驱动，再在「键盘」分类选中匹配的连接。电量和板载设置可能走不同接口。下表适用于美式布局，所有键盘写入均只经过模拟测试。樱桃 MX 8.3 TKL 已用实机读取电量、键位和配置。

| 型号 | 管理所需连接 | 能做什么 |
| --- | --- | --- |
| 狼蛛 AULA F75 | USB 有线 `258A:010C` | 基础改键、Fn 组合、灯光和宏。可读回键位与灯光，宏内容需实际触发验证。 |
| 黑爵 AJAZZ AK820 Pro | 2.4 GHz 接收器 `0C45:FDFD` | 基础改键、Fn 组合、灯光和宏。部分 Fn 组合由固件保留，写入后须手动验证。 |
| 迈从 MCHOSE G75 V2 | USB 有线 `3837:2021` | 编辑当前配置的基础层、Fn 组合、灯光和宏。优先复用相同宏，其次使用空闲槽。 |
| 樱桃 CHERRY MX 8.3 TKL 非 Pro | 2.4 GHz 接收器 `046A:01DB`，设备版本 `0110` | 改键、移动 Fn 位置、单键灯光、宏、三组配置及无线回报率。暂不支持自定义 Fn 组合层。 |

> **狼蛛 F75 和黑爵 AK820 Pro 写入一个宏会替换整个板载宏库，其他宏绑定也可能受影响。** 每个宏最多 96 步、30 秒。只在录制框获得焦点时收集按键，按 Esc 或移开焦点停止。请勿录入敏感信息。

在键盘图上选键，编辑后点「预览更改」，核对型号和影响范围再确认写入。若结果未确认，请先重新读取或实际检查按键和背光，避免重复写入。[查看各型号的验证范围和恢复方法](docs/GUI_USAGE.txt)。

| G75 V2 · 设置 Fn 组合 | CHERRY MX 8.3 TKL · 键盘管理 |
| --- | --- |
| ![将 Fn 加 C 设为 F9](docs/images/keyboard75.png) | ![樱桃按键、灯光与板载配置入口](docs/images/keyboard.png) |

## 托盘与任务栏电量

### 底部电量条

在「应用设置 → 任务栏 → 底部电量条」选择自动、靠左、靠右或关闭。默认在主屏底部任务栏的空位显示多只鼠标。收起到托盘后仍可查看电量。关闭「显示全部鼠标」可只看当前鼠标。

![多设备底部电量条与位置选择](docs/images/strip.png)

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

## 鼠标参数与软件更新

![按设备设置鼠标 DPI 和回报率](docs/images/overview.png)

### GPW3 和常用 DPI

**罗技 PRO X SUPERLIGHT 2（GPW3）** 现在可以读取跨页、步长不同的 DPI 区间，修复「DPI 范围终点无效」。板载模式下 DPI 和回报率只读。需要自定义数值时，点击「切换到主机模式」，确认后再应用。切回板载模式会重新加载鼠标中的配置。

在「应用设置 → 常用 DPI」加入或移除快捷值，点击「保存设置」。默认从 400 到 3200，间隔 100。快捷列表由鼠标共用，主页按当前范围和步长筛选，每行四项，可上下滚动。保存列表不会写鼠标。有自带档位的设备优先使用实际档位。

| GPW3 · 板载模式 | 常用 DPI · 自定义快捷值 |
| --- | --- |
| ![GPW3 主机模式切换入口](docs/images/gpw3.png) | ![添加、移除或恢复默认档位](docs/images/presets.png) |

[PR #1](https://github.com/wenkesong-li/GearPilot/pull/1) 记录了 GPW3 LIGHTSPEED 实机只读结果，样机返回 100–44000 DPI 的九段范围。模式切换和 DPI 写入仅通过模拟测试。

### 罗技 GPW2 与蜻蜓 F1 Pro 的 DPI

- **罗技 PRO X SUPERLIGHT（GPW2）**　板载模式会显示当前配置的实际档位。选择档位并应用即可切换，不改写板载配置。要输入其他数值，点击设备名下方的「板载模式 · 切换」，确认切换到主机模式后再应用。切回板载模式会重新加载原配置。同步和历史恢复都不会自动切换模式。
- **VGN 蜻蜓 F1 Pro**　适配有线 `3554:F502` 和接收器 `3554:F503`。程序先校验实际档位表。已有数值直接切档，**自定义数值会改写当前档位**，双轴统一，范围 100–26000，步长 50。同步或恢复也遵循同一规则。操作时请关闭 VGN HUB，避免同时改值。无法确认档位时保留电量读取，停止写入。
- **验证范围**　有线 GPW2 已实机只读验证，检测到板载模式、当前索引和五个 DPI 档位。两款鼠标的写入均为模拟测试，F1 Pro 未连接实物。详见[协议参考来源](docs/THIRD_PARTY_NOTICES.txt)。

![GPW2 板载模式下的五个 DPI 档位和切换入口](docs/images/gpw2.png)

### 软件更新

升级到 GearPilot 后，可在「应用设置 → 软件更新」中检查更新。安装前请先保存设置并完成或撤销未提交的设备编辑。

- 启动时自动检查默认关闭。启用后只查询 GitHub 正式版，发现新版本时在「应用设置」旁提示。检查请求不包含设备型号、设备 ID 或配置历史。
- 桌面版按当前运行位置选择 MSI 或免安装 ZIP，核对 GitHub 的文件摘要和 `SHA256SUMS.txt`。下载中可以取消。校验失败不会安装，退出应用后需要重新下载。
- 免安装版更新需要目录可写。文件替换或启动新进程失败时，程序尝试恢复旧文件。MSI 由 Windows Installer 处理。命令行版仍需手动下载。

![软件更新页面，支持手动检查和启动检查](docs/images/updates.png)

## 鼠标兼容范围

| 品牌 | 代表系列 | 功能与限制 |
| --- | --- | --- |
| 雷蛇 Razer | 毒蝰、炼狱蝰蛇、巴塞利斯蛇、那伽梵蛇 | 127 个鼠标或接收器 USB 标识。按型号开放电量、DPI 和回报率。新增 Naga V3 Pro 与 Basilisk V4 HyperSpeed 的 USB 查询。 |
| 罗技 Logitech | GPW1–5、G102、G304 X、G502、G703、G903、MX | GPW2 可在板载模式切档，GPW2 和 GPW3 可显式切换到主机模式。GPW5 支持有线、LIGHTSPEED 和板载配置读取，暂不写入。 |
| 迈从 MCHOSE | A7 Pro、A7 V2 / V3、A5、K7、L7、M7、G3、G7、V7 | 按协议分别读取。初代 A7 Pro 适配有线和接收器，可读电量、DPI、回报率。部分型号只读电量。 |
| VGN 蜻蜓 | F1、F2、3、King | F1 Pro 实验性支持修改 DPI。F2 Master+ 可读 DPI 和回报率。其他型号按接口读取电量。 |
| VXE / ATK | R1、MAD R、X1、F1、A9、NANO 接收器 | 已列出的 USB 或接收器接口只读电量。 |
| 赛睿 SteelSeries | Aerox、Prime、Rival | 部分型号可读电量与充电状态。 |
| 华硕 ROG、达尔优、Keychron、Akko | Harpe / Keris、A980 Pro、M 系列、V9 Dash Pro | 匹配接口可监测电量。Keychron 需适配的 1K Link 接收器。 |

同一款鼠标的有线、接收器和蓝牙接口可能使用不同协议。**GPW2 和雷蛇 Viper V3 Pro 已通过实机只读验证。GPW5、A7 Pro 和蜻蜓主要通过公开报文与模拟设备验证。** [按 USB 标识查看兼容范围](docs/COMPATIBILITY.md)

![深色圆角面板显示 GPW5 的只读参数](docs/images/gpw5.png)

## 鼠标配置与日常使用

1. **选择设备**　连接鼠标，移动一下唤醒后点击「刷新」。点左侧「我的设备」可以折叠或展开列表。设备详情集中在一个弹窗内，能查看连接方式、只读原因和 USB 标识。
2. **设置参数**　对可写设备，输入 DPI 或选择回报率，点对应的「应用」。程序先核对设备，再写入和读回。相同数值会跳过。若提示结果不确定，先刷新核对。
3. **保存与恢复**　在「配置历史」给当前参数添加备注，例如「精细绘图」。同一设备的相同组合会合并。保留全部带备注的组合和最近 30 条无备注记录。恢复只作用于当前鼠标，且需要对应参数可写。
4. **多设备同步**　在左下角选择同步目标。应用 DPI 时依次检查设备范围、步长、双轴能力与只读状态。关闭同步或切换主设备后只操作当前鼠标。回报率和历史恢复不参与同步。
5. **查看电量**　在「应用设置」的「系统托盘」和「任务栏」中分别预览效果。按需切换多设备显示，保存后生效。

![配置备注与恢复按钮](docs/images/history.png)

「主题与样式」可预览跟随系统、浅色、深色，搭配四种强调色及两种布局。关闭窗口时可选最小化到任务栏、隐藏到托盘或退出，也能记住选择。更多操作见[随包说明](docs/GUI_USAGE.txt)。

## 设备没有读数或无法设置时

- **键盘只有电量**　核对上表的连接方式、设备版本和布局。按键唤醒后点「刷新」。蓝牙电量读取不提供改键功能。

- **只有接收器**　移动鼠标后刷新。若同时插着线和接收器，分别测试两条连接。GPW5 的接收器标识 `046D:C54D` 可能与其他鼠标共用，程序会进一步核对实际型号。
- **有电量、没有 DPI**　查看「设备详情」。部分接口只提供电量。迈从用户可先退出 M HUB 或关闭网页驱动，再刷新。初代 A7 Pro 与 A7 V3 使用不同的控制接口。
- **显示未知或只读**　休眠、占用、非标准报文和固件差异都可能限制读取。没有有效读数时不会补为 0%。工具不自动切换罗技板载模式。
- **反馈问题**　提供软件版本、设备全名、连接方式、VID/PID 和错误文字即可。公开截图前遮住设备 ID、序列号及个人信息。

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

构建 6.0.0 时，打包命令为 `python scripts/release-package.py package --tag v6.0.0 --output dist/release-6.0.0`。

- [构建、测试、打包和参考仓库](docs/DEVELOPMENT.md) · [前端预览](frontend/README.md) · [网页端范围](docs/WEB_FEASIBILITY.md)
- [雷蛇协议与逐型号表](docs/MOUSE_PROTOCOL.md) · [罗技 HID++](docs/LOGITECH_PROTOCOL.md) · [接收器路由](docs/LOGITECH_RECEIVERS.md)
- [迈从协议](docs/MCHOSE_PROTOCOL.md) · [迈从 0x4D 自愿采集说明](docs/MCHOSE_CAPTURE.md) · [蜻蜓、VXE 与 ATK 协议](docs/VGN_PROTOCOL.md)
- [第三方许可与来源](docs/THIRD_PARTY_NOTICES.txt)

「应用设置 → 关于我们」可直接打开[作者文可颂的 GitHub 主页](https://github.com/wenkesong-li)和[软件仓库](https://github.com/wenkesong-li/GearPilot)。

![关于我们中的作者主页与软件仓库](docs/images/about.png)
