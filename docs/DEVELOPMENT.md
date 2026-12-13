# GearPilot 开发与构建

[功能概览](../README.md) · [设备目录](COMPATIBILITY.md) · [前端](../frontend/README.md) · [第三方声明](THIRD_PARTY_NOTICES.txt)

## 构建环境

Windows 10 / 11 x64、Go 1.23+、Node.js 22.12+、Bun、Python 3.10+ 和 WebView2 Runtime。首次构建需要下载依赖。前端使用 `frontend/bun.lock`，Go 使用 `go/go.sum`。Windows GUI 是内嵌单页，不启动 HTTP 服务。

## 版本与构建

从仓库根目录运行下列 PowerShell 命令。Go 的 `version` 和 `frontend/package.json` 必须一致。演示数据和关于页面直接使用前端包版本，MSI 和文件属性由构建脚本读取同一版本。6.0 对应 `6.0.0` 和标签 `v6.0.0`。

```powershell
python scripts/release-package.py version --tag v6.0.0
python scripts/build-gui.py
python scripts/package-gui.py
go -C go build -trimpath '-ldflags=-s -w' -o ../dist/RazerBattery.exe .
python scripts/stamp_version.py dist/RazerBattery.exe
python -c "import pathlib, subprocess; pathlib.Path('dist/CLI_HELP.txt').write_bytes(subprocess.check_output(['dist/RazerBattery.exe','-h'],stdin=subprocess.DEVNULL,timeout=30))"
python scripts/release-package.py package --tag v6.0.0 --output dist/release-6.0.0
```

- `build-gui.py` 检查字体、安装锁定依赖、运行前端测试与类型检查、内嵌单页并调用 Go。临时 HTML 和图标资源在退出时恢复。已有最新前端产物时可加 `--skip-ui`。单页上限为 1,900,000 字节。
- `package-gui.py` 使用 WiX 3.14 构建当前用户 MSI。找不到本地工具时会下载并检查固定哈希的便携版。安装内容包括程序、桌面与开始菜单快捷方式、使用说明和许可。升级前退出运行中的程序。
- `stamp_version.py` 在 Windows 上写入 EXE 文件版本、产品版本和原始文件名。把版本写入放在打包和校验之前。GUI 构建已自动执行。
- `release-package.py` 要求目标目录为空，防止混用版本。产出 MSI、桌面 ZIP、CLI ZIP、第三方声明与 `SHA256SUMS.txt`，同时检查 ZIP 内每个文件。

直接使用 Go 编译时，`go:embed` 读取仓库中的 `go/gui_assets/index.html`。更新桌面 UI 或版本后，先运行完整 GUI 构建，再执行 `Copy-Item -LiteralPath frontend/dist/index.html -Destination go/gui_assets/index.html` 同步快照。发布版使用上面的构建脚本，以便写入图标、版本信息并验证单页大小。

## 测试

```powershell
go -C go test -count=1 ./...
go -C go test -count=1 -tags gui ./...
go -C go vet -tags gui ./...
python -m unittest discover -s scripts -p 'test_*.py'
node --test scripts/test-mchose-capture.cjs
.\scripts\test-prune-builds.ps1
python scripts/update-ui-font.py
```

常规测试使用模拟传输和 Windows 命名管道。`RAZER_HARDWARE_TEST=1` 允许真实雷蛇设备只读测试。`RAZER_GUI_TEST=1` 使用已构建的 `frontend/dist/index.html`，运行 WebView2、Vue 和原生桥接只读集成测试。`RAZER_SETTINGS_TEST=1` 会改变指定 DeathAdder V4 Pro 的硬件参数后尝试恢复，日常回归保持关闭。实机与模拟验证分开记录在[兼容性表](COMPATIBILITY.md)。

`bun test` 在 `frontend` 目录执行。常用 DPI 需覆盖默认列表、空列表、设备自带档位和步长过滤。GPW3 回归用例在 `logitech_protocol_test.go` 和 `logitech_gpw2_test.go`，验证跨页分段、模式切换、身份变化和读回失败。键盘相关用例覆盖类型筛选、品牌查询、编辑状态、宏步骤限制和设备能力隔离。Go 的 `board75_test.go`、`board75_windows_test.go`、`mx83_test.go` 与 `cherry_windows_test.go` 通过模拟报告验证读写协议。测试通过不能替代特定固件的实机验证。

## 设备通信和界面

| 层 | 入口和职责 |
| --- | --- |
| 设备枚举 | `go/hid_windows.go` 共用一次 HID 枚举，按物理父节点或容器分组。USB 产品标识不作为唯一设备身份。 |
| 雷蛇 | `catalog.go`、`mouse_catalog.go` 决定每个 PID 的命令、上限和读写权限。详见[雷蛇协议](MOUSE_PROTOCOL.md)。 |
| 罗技 | `logitech_discovery.go` 分配槽位，`logitech_gaming.go` 解析型号，`logitech_gpw2.go` 处理 GPW2 切档以及 GPW2 和 GPW3 的显式模式切换，`logitech_gpw5.go` 处理 GPW5 板载读取。见[协议](LOGITECH_PROTOCOL.md)和[接收器路由](LOGITECH_RECEIVERS.md)。 |
| 迈从 | `mchose_protocol.go` 处理 4D 查询，`mchose_classic.go` 解析 11/12 Feature Report。详见[迈从协议](MCHOSE_PROTOCOL.md)。 |
| 其他协议 | `extra_catalog.go` 选择 USB 协议，`extra_windows.go` 检查集合与报告，`extra_mouse.go` 返回只读快照，`vgn_f1.go` 单独处理蜻蜓 F1 Pro 的 DPI 档位。见[蜻蜓协议](VGN_PROTOCOL.md)。赛睿使用独立的 `steelseries.go`。 |
| 多品牌电量 | `power_catalog.go`、`power_protocol.go`、`power_windows.go` 负责设备表、报文和 Windows 传输，`bluetooth_windows.go` 读取系统提供的蓝牙信息。 |
| CHERRY | `cherry.go` 和 `cherry_windows.go` 处理匹配与电量，`mx83.go`、`mx83_macro.go` 处理 MX 8.3 TKL 配置和宏。 |
| 75% 键盘 | `board75.go`、`board75_layout.go` 定义动作与布局，`board75_windows.go` 匹配接口，`board75_f75.go`、`board75_ak820.go`、`board75_g75.go` 各自处理设备协议。 |
| 桌面服务 | `gui_service.go` 串行处理请求，重新校验身份、范围与读写能力。`profiles.go` 管理设备历史，`shell_windows.go` 管理托盘、启动和设置。 |

前端入口是 `window.mouseNativeSubmit(request)`，最终结果通过 `mouse:response` 按请求 ID 关联。输入框修改不会立即写设备。提交后，后端重新验证设备身份和能力。可以读回的项目还会比对结果。设备断开、身份不一致或超时时保留错误，不把指令转发给其他设备。

键盘设置按型号和连接独立开放。AK820 Pro 无完整配置读回，F75 的宏内容也须手动核验。F75 与 AK820 Pro 写宏会替换整个宏库，保留二次确认和覆盖提示。宏录制仅在录制框中进行。

`HKCU\Software\MouseControl` 保存用户设置。`%LOCALAPPDATA%\MouseControl\profiles` 使用设备身份的 SHA-256 作为文件名，WebView2 缓存单独保存。公开反馈只需要型号、VID/PID、连接方式、版本和错误提示。请勿提交序列号、完整设备 ID、私有路径、凭据或原始用户数据。

## 新增型号

1. 核对每种连接的 USB 标识、用途页、报告 ID、长度和校验方式。共享标识需增加产品名或协议身份验证。
2. 优先实现只读查询。错误、超时、休眠、回显和身份变化都要有测试。未知百分比不填零。
3. 写入必须另行核对命令语义、持久化和读回可靠性。只读限制同时在后端、历史恢复和同步中生效。
4. 同步更新适用的 CLI 目录、前端品牌验证、设置页、兼容性表及[参考来源](THIRD_PARTY_NOTICES.txt)。界面新增汉字后根据[字体资源说明](../frontend/README.md#字体资源)更新子集。

## 持续集成与发布

[Windows 工作流](../.github/workflows/windows.yml)在 main 提交、PR、手动触发及 v 开头的标签上构建。普通构建只生成附件，保留 7 天。版本标签与源码一致时，发布任务核对资产 SHA-256 并拒绝覆盖已有 Release。本地打包不会推送标签或发布文件。

6.0.0 首次以 GearPilot 名称发布。安装版沿用旧 MSI 的 `UpgradeCode`。保留旧设置路径和命令行程序名，桌面版与更新器使用 `GearPilot-<版本>-windows-x64.msi` 和同名 ZIP。旧更新器不接受仓库重定向或新包名，因此首页和发布说明须注明首次手动升级。核验发布时应同时检查正式版标签、下载文件的 SHA-256、压缩包中的帮助与第三方声明。

`scripts/prune-builds.ps1` 是独立的构建清理工具，默认只预演。保留批次和归档清单示例见 `scripts/test-prune-builds.ps1`。本地构建不需要运行清理。

## 代码来源与参考仓库

本桌面版由文可颂在 [Vex9th/mouse-control](https://github.com/Vex9th/mouse-control/tree/f59925ac5c5e2eec40304a40e209fb93dea17c46) 的基础上开发。上游提供了 Windows HID 通信、设备支持、CLI 和 Vue 桌面界面的基础实现。桌面版增加了键鼠电量、键盘板载管理、配置历史、多设备 DPI 同步和 MSI 安装。[PR #1](https://github.com/wenkesong-li/GearPilot/pull/1) 贡献了 GPW3 分段范围、控制模式和常用 DPI 设置。

| 项目 | 在本项目中的用途 |
| --- | --- |
| [OpenRazer](https://github.com/openrazer/openrazer) | 核对雷蛇型号、USB 标识和 DPI、电量、回报率命令。 |
| [Logitech HID++ 文档](https://github.com/Logitech/cpg-docs)、[Solaar](https://github.com/pwr-Solaar/Solaar)、[Linux HID 驱动](https://github.com/torvalds/linux/tree/master/drivers/hid) | 核对罗技 HID++ 功能、接收器、电量和配对信息。 |
| [libratbag](https://github.com/libratbag/libratbag)、[Rivalcfg](https://github.com/flozz/rivalcfg) | 核对罗技设置接口，以及赛睿型号、接口号和电量报文。 |
| [迈从 M HUB](https://www.mchose.com.cn/#/connectDevice) | 参考官方网页驱动公开的设备识别和状态查询协议。 |
| [OpenSnek](https://github.com/gh123man/OpenSnek/tree/ab9fbc2/OpenSnek/Sources) 与 [MyFinder](https://github.com/wushuai0802/myfinder-device-battery/tree/main/engine/providers) | 雷蛇 USB 事务 ID，迈从和蜻蜓接收器与电量协议。 |
| [OpenMouse](https://github.com/OpenMouse-Project/mouse-protocol)、[linux-superstrike](https://github.com/mclol0/linux-superstrike)、[logi-dpi](https://github.com/zzj3720/logi-dpi) | G 系列 USB 标识、无线档位查询、GPW5 板载配置和实时读数限制。 |
| [mchose-tray](https://github.com/LORQAQ/mchose-tray)、[mchose-linux](https://github.com/alexfrih/mchose-linux)、[HaloBattery](https://github.com/HeyOkay/HaloBattery) | 早期迈从 Feature Report、型号和 A7 Pro 实测数据。 |
| [vgn-battery](https://github.com/zerobeyondlogic/vgn-battery)、[Wireless Device Battery Monitor](https://github.com/ferloom/Wireless-Device-Battery-Monitor)、[Battery Hub](https://github.com/battery-hub/battery-hub) | VGN、VXE、ATK 和早期迈从的电量查询、集合与校验。 |
| [F75 Web Driver](https://github.com/vinicenter/aula-f75-webdriver)、[Keylux](https://github.com/SibteProf/keylux)、[AK820 Pro Driver](https://github.com/igordev96/AJAZZ-AK820-Pro-Driver)、[GLW 协议记录](https://github.com/open-he-mchose/docs/tree/main/protocols/glw) | 三款 75% 键盘的报告格式、层和宏语义。G75 V2 的资料部分来自其他 GLW 设备。 |
| [cherry-utility-linux](https://github.com/0n113/cherry-utility-linux)、[PeriHub](https://github.com/hex-dump/perihub)、[PeripheralBattery](https://github.com/wyixiang/PeripheralBattery) | CHERRY 无线键盘设备标识、EVision 配置和电量。官方手册及具体资料版本见[第三方声明](THIRD_PARTY_NOTICES.txt)。 |
| [T3 Code](https://github.com/pingdotgg/t3code) | 桌面界面布局和视觉风格参考。 |

各协议对应的版本、文件和字段记录在同目录的协议说明及[第三方声明](THIRD_PARTY_NOTICES.txt)中。发行包随附依赖与字体的许可文本及品牌标识来源。上述上游版本未提供明确的项目级许可证，公开分发衍生版本前，应向上游确认授权范围。[GitHub 仓库许可说明](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/licensing-a-repository)

## English quick reference

Run the build and test commands above from the repository root on Windows x64. The release version is checked against both Go and the frontend package. The GUI embeds the production HTML and uses WebView2. The MSI is per-user. The release script creates two ZIP archives, an MSI copy, notices and checksums in an empty directory. Publishing is a separate tag-triggered workflow. Hardware tests are opt-in.
