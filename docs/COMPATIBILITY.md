# GearPilot 兼容性

[返回首页](../README.md) · [按协议查雷蛇型号](MOUSE_PROTOCOL.md) · [罗技接收器](LOGITECH_RECEIVERS.md) · [迈从 0x4D 型号](MCHOSE_PROTOCOL.md) · [VGN、VXE、ATK](VGN_PROTOCOL.md)

## 6.0.0 键鼠电量与连接方式

在「应用设置 → 支持的品牌」选择「键盘」或「鼠标」，输入品牌或型号即可筛选。目录收录 25 个品牌，其中 23 个有键盘条目，另有 Windows 蓝牙通用入口。同名设备的接收器、直连 USB 和蓝牙有时使用不同电量接口。

| 品牌和代表型号 | 读取条件 |
| --- | --- |
| 罗技 MX Keys、MX Mechanical；雷蛇 BlackWidow V3 Pro、DeathStalker V2 Pro | 罗技通过 HID++ 查询直连设备或接收器配对槽。雷蛇按对应的 USB 标识和厂商接口读取。 |
| 华硕 ROG Azoth、Falchion、Claymore II、Strix Scope II 96 | 使用适配的 USB 接口或 OMNI 接收器。OMNI 上配对的键盘和鼠标分别显示各自的读数。 |
| 狼蛛 F75、F87 Pro、F99；黑爵 AK820 Pro、AK820 MAX、AK980 V2；迈从 G75 V2、G87 V2、K99 V3 | 按接收器版本匹配。对于共用硬件标识的型号，界面在产品信息足以区分时显示具体名称。迈从 K87S 除外。 |
| Keychron K5 Max、Q6 Ultra 8K；达尔优 EK75 Pro；赛睿 Apex Pro Mini Wireless、Apex Pro TKL Wireless | 取决于直连接口、接收器和固件。赛睿接收器需能返回有效电量报告。 |
| ATK V75X、VGN N75 Pro、NuPhy Air75 V2 / Halo75 V2、RK R75、洛斐 Flow2、微星 FORGE TKL W | 使用已适配的接收器。其他型号可在设置中查找。iKBC W200 / W210 使用接收器缓存，换电池后可能需重新插拔。 |
| EPOMAKER P75、Redragon K742B、MonsGeek M1 V5 VIA、CIDOO QK104 Pro、WEIKAV Lucky65 V2、Meletrix Zoom75 | 仅匹配[品牌目录](../frontend/src/brandCatalog.ts)与[电量协议表](../go/power_catalog.go)中的具体型号和接口。 |
| 其他蓝牙键盘与鼠标 | Windows 须能确定设备类型并提供有效电量。刷新速度取决于系统和固件。 |
| 华硕 ROG Harpe / Keris / Gladius、达尔优 A980 Pro、Keychron M1 / M2 / M3 / M6 / M7、Akko V9 Dash Pro 等鼠标 | 新增型号提供电量监测。Keychron 鼠标需使用适配的 1K Link 接收器。 |

有读数的设备可显示在托盘和任务栏，并参与低电量提醒。本机只读验证覆盖 MX 8.3、罗技 PRO X SUPERLIGHT 和雷蛇 Viper V3 Pro。其他新增型号依据公开协议和模拟报文适配，尚待逐型号真机验证。

部分无线接收器的查询会唤醒键盘。对于适用的 GLW、ATK 和 CompX 设备，程序只在近期有输入时查询，成功后至少等待 10 分钟，未应答时至少等待 1 分钟。Windows 蓝牙电量取决于系统提供的设备类型和有效读数。设备详情中可查看最近读取时间。

## 键盘板载管理（实验性）

在「我的设备 → 键盘」中选择对应连接。新适配的三款美式布局键盘可以指定基础层或 Fn 组合输出，设置主灯效果、颜色、亮度，录制和绑定宏。界面键位图按键帽标识绘制。点击「预览更改」后核对型号和影响范围，再确认写入。三款的写入测试均使用模拟设备。

| 型号 | 配置通道 | 写入与验证 |
| --- | --- | --- |
| 狼蛛 AULA F75 | USB 有线 `258A:010C`，特征报告 6，520 字节 | 校验灯光配置签名与基础层键位。改键、Fn 层和灯光可读回。宏绑定可读回，宏内容需按键验证。 |
| 黑爵 AJAZZ AK820 Pro | 2.4G `0C45:FDFD`，接口 03，33 字节报告 | 需要在线电量回复和握手。逐键发送修改，部分 Fn 键由固件保留。设备不提供完整设置读回，需实际验证。 |
| 迈从 MCHOSE G75 V2 | USB 有线 `3837:2021`，GLW 接口 | 读取出厂矩阵和当前配置后编辑，写后读回。按已有内容复用宏或分配空闲槽。GLW 公开实测资料主要来自 Jet75-II，G75 V2 支持属实验性。 |
| CHERRY MX 8.3 TKL | 2.4G `046A:01DB`，设备版本 `0110`，ANSI | 改键、移动 Fn 位置、灯光、宏、配置和回报率。已真机读取，写入为模拟测试。 |

**F75 和 AK820 Pro 写入宏会替换整个板载宏库。** 请先备份。若写入中断，部分更改可能已经生效。其他同名硬件版本和共享接收器请按实际布局和连接核对。

| F75 · 选择键位 | F75 · 确认改动范围 |
| --- | --- |
| ![美式布局的 F75 键位图](images/layout.png) | ![改键确认页](images/confirm.png) |
| **G75 V2 · 灯效预览** | **AK820 Pro · 编辑宏** |
| ![灯效、颜色、亮度与速度](images/lighting.png) | ![宏步骤及覆盖提示](images/macro.png) |

以上截图使用模拟设备。宏录制限 96 步、30 秒，焦点离开录制框时停止。常规刷新不会应用未确认的编辑。若设备切换配置或断开连接，先重新读取，再决定是否继续。CHERRY 的 Fn 移位、三组配置与恢复方式见[随包说明](GUI_USAGE.txt)。

配置协议参考 [F75 Web Driver](https://github.com/vinicenter/aula-f75-webdriver)、[Keylux](https://github.com/SibteProf/keylux/blob/main/docs/PROTOCOL.md)、[AK820 Pro Driver](https://github.com/igordev96/AJAZZ-AK820-Pro-Driver)、[AK820 协议记录](https://gist.github.com/TheJenos/9d5116a1dd6896388b4fb6f5fbf66ce7)、[M HUB](https://support.mchose.store/hc/en-us/articles/49078340935700-Getting-Started-with-MCHOSE-M-HUB) 和 [GLW 协议记录](https://github.com/open-he-mchose/docs/tree/main/protocols/glw)。

![多台键盘和鼠标的设备列表，使用模拟设备演示](images/multibrand.png)

协议依据见 [HaloBattery 设备报文](https://github.com/HeyOkay/HaloBattery/blob/3c325277767f73c5fe8ed639d0428bb901940454/docs/protocols.md)、[Wireless Device Battery Monitor 驱动目录](https://github.com/ferloom/Wireless-Device-Battery-Monitor/tree/904ebad879192a3b506772aec81640d40db61de5/src/drivers)、[Solaar HID++](https://github.com/pwr-Solaar/Solaar/blob/master/lib/logitech_receiver/hidpp20.py) 和 [OpenRazer 键盘驱动](https://github.com/openrazer/openrazer/blob/master/driver/razerkbd_driver.c)。

## 如何核对设备

打开「设备详情」，记录型号、连接方式和 VID / PID。在本页及对应品牌协议页查找十六进制编号，例如 `5253:1021`。同一个接收器可能配对不同型号的键盘或鼠标，有线和无线也常用不同编号。没有相应控制通道时，识别卡片只显示设备名与原因。

| 界面状态 | 如何理解 |
| --- | --- |
| 已连接 | 至少有一项有效读数，其他功能仍可能不可用。 |
| 仅识别 | 可以确定设备或接收器的身份，当前没有匹配的读取接口。 |
| 暂不可用 | 控制通道被占用、设备休眠或响应不符合协议。先唤醒，再刷新。 |
| 只读 | 可查看有效读数。不能在此接口上修改、同步或恢复相应参数。 |

![应用设置中的品牌和代表型号](images/brands.png)

## 实际验证范围

| 设备 | 验证方式 | 结果 |
| --- | --- | --- |
| CHERRY MX 8.3 TKL `046A:01DB` | Windows 实机只读、模拟写入 | 读取电量、键位和配置。灯光、改键、宏和回报率写入尚无真机验证。 |
| AULA F75、AJAZZ AK820 Pro、MCHOSE G75 V2 | 模拟设备与界面测试 | 基础改键、Fn 组合、灯光和宏。具体接口和验证限制见上表。 |
| 罗技 GPW2 有线 | Windows 实机只读、模拟写入 | 读取到板载模式、当前档位和五个 DPI 值。主机模式切换和切档均未实机写入。 |
| 蜻蜓 F1 Pro `3554:F502` / `3554:F503` | 模拟收发 | 校验档位、切档、自定义 DPI 写入和读回。未用实机写入。 |
| 雷蛇 Viper V3 Pro 无线 `1532:00C1` | Windows 本机查询 | 取得电量、充电状态、双轴 DPI 与回报率。未更改硬件参数。 |
| 雷蛇 DeathAdder V4 Pro 无线 `1532:00BF` | 既有项目记录 | 电量和参数读取，CLI 修改 DPI 与回报率后恢复并读回。 |
| GPW3 PRO X SUPERLIGHT 2 | [PR #1](https://github.com/wenkesong-li/GearPilot/pull/1) 提供的 LIGHTSPEED 实机只读结果、模拟报文 | 样机读到 100–44000 DPI 的九段范围和当前 800 DPI。切换控制模式、写入与读回只经过模拟测试。 |
| GPW5 `046D:C54D` / `046D:C0A8` | 协议模拟 | 无线长报告、直连地址回退、短电量回复、板载配置和只读限制。 |
| 迈从 A7 Pro `5253:1021` / `5253:0010` | 公开报文回放、模拟收发 | 71% 电量、1600 DPI、1000 Hz 样例，另测休眠、切换配对和配置变化。 |
| 蜻蜓、VXE、ATK、其他迈从和赛睿 | 描述符与协议测试 | 覆盖各协议的有效帧和异常帧，未完成逐型号真机测试。 |

## 雷蛇

[127 个 USB 标识的逐项能力表](MOUSE_PROTOCOL.md)包含 76 个电量查询条目、112 个 DPI 读取条目和 111 个回报率条目。4 个新增 DPI 条目只读。早期鼠标、接收器、同一鼠标的有线与无线连接各占一个标识。

## 罗技

下表是有线设备名称映射。无线鼠标按接收器槽位、HID++ 型号信息及名称解析，不能用接收器 PID 推断鼠标型号。名单外的 HID++ 鼠标和轨迹球也可动态发现。GPW2 可切换板载档位，GPW3 板载模式只读，两者都可在界面确认后切换主机模式。GPW5 仅查询，其他型号根据设备能力和板载模式决定能否写入。见 [HID++ 细节](LOGITECH_PROTOCOL.md)。

| PID · VID 046D | 型号 |
| --- | --- |
| `C07D` | G502 Proteus Core |
| `C07E` | G402 Hyperion Fury |
| `C07F` | G302 Daedalus Prime |
| `C080` | G303 Daedalus Apex |
| `C081` | G900 Chaos Spectrum |
| `C082` | G403 Wireless |
| `C083` | G403 |
| `C084` | G203 Prodigy |
| `C085` | G Pro |
| `C086` | G903 LIGHTSPEED |
| `C087` | G703 |
| `C088` | G PRO Wireless (GPW1) |
| `C089` | G102 LIGHTSYNC |
| `C08B` | G502 HERO |
| `C08C` | G Pro HERO |
| `C08D` | G502 LIGHTSPEED |
| `C08E` | MX518 Legendary |
| `C08F` | G403 HERO |
| `C090` | G703 HERO |
| `C091` | G903 HERO |
| `C092` | G203 LIGHTSYNC |
| `C094` | PRO X SUPERLIGHT (GPW2) |
| `C095` | G502 X PLUS |
| `C096` | G705 |
| `C097` | G303 Shroud Edition |
| `C098` | G502 X LIGHTSPEED |
| `C099` | G502 X |
| `C09A` | PRO 2 LIGHTSPEED (GPW4) |
| `C09B` | PRO X SUPERLIGHT 2 (GPW3) |
| `C09D` | G102 LIGHTSYNC |
| `C09F` | PRO X SUPERLIGHT 2c (GPW4) |
| `C0A0` | PRO X SUPERLIGHT 2 DEX (GPW4) |
| `C0A7` | G304 X / G305 X LIGHTSPEED |
| `C0A8` | GPW5 · PRO X2 SUPERSTRIKE |
| `C0A9` | PRO X3 SUPERSTRIKE |
| `C332` | G502 Proteus Spectrum |

## 迈从、VGN、VXE 和 ATK 鼠标接口

以下 110 组 VID/PID 包括迈从 41 组、VGN 46 组、VXE 9 组和 ATK 14 组。下表按名称归并。同一行可能包含鼠标本体、不同接收器，或配对后才能区分的型号。以实验性读取为主。蜻蜓 F1 Pro 还可[切换或改写当前 DPI 档位](VGN_PROTOCOL.md)。另有 14 款迈从新协议型号和 3 个共用接收器，见 [0x4D 目录](MCHOSE_PROTOCOL.md)。

### 迈从

| 鼠标或接收器 | VID:PID |
| --- | --- |
| 迈从 A5 Pro | `2023:F017` |
| 迈从 A5 Pro / Pro Max | `2023:F013`、`2023:F015` |
| 迈从 A5 Pro Max | `2023:F018`、`2023:F019` |
| 迈从 A5 Ultra / G3 Ultra 4K / 8K | `0BDA:4762` |
| 迈从 A5 V2 Ultra | `3837:100C`、`41E4:1101`、`41E4:1102` |
| 迈从 A7 Pro | `5253:0010` |
| 迈从 A7 Pro 接收器 | `5253:1021` |
| 迈从 A7 Ultra | `5253:0011`、`5253:1011` |
| 迈从 A7 V2 Pro | `3837:4018` |
| 迈从 A7 V2 Pro+ | `3837:4023` |
| 迈从 A7 V2 Ultra | `3837:4019` |
| 迈从 A7 V2 Ultra+ | `3837:4021` |
| 迈从 A7X Ultra | `3837:1009` |
| 迈从 G3 V2 | `3837:418C`、`3837:4245` |
| 迈从 G7 | `A8A5:2255` |
| 迈从 K7 Ultra | `3837:4150` |
| 迈从 K7 Ultra 接收器 | `3837:1001` |
| 迈从 L7 Pro | `5253:00B0` |
| 迈从 L7 Pro+ | `3837:4015` |
| 迈从 L7 Ultra | `5253:00B1` |
| 迈从 M7 Ultra | `5253:0031` |
| 迈从 V3 鼠标 | `3837:403A`、`3837:403B`、`3837:403D`、`3837:403E`、`3837:4041` |
| 迈从 V3 鼠标接收器 | `3837:101C` |
| 迈从 V7 Pro | `3837:101D` |
| 迈从 共用无线接收器 | `3837:100A`、`3837:100B`、`3837:1020`、`5253:100A`、`5253:100B`、`5253:1020` |
| 迈从 鼠标 | `3837:4022` |

### VGN

| 鼠标或接收器 | VID:PID |
| --- | --- |
| VGN Falcon 3 Extreme | `391D:102E`、`391D:1A2A` |
| VGN Falcon 3 Extreme+ | `391D:1037`、`391D:1A29` |
| VGN 无线鼠标 | `391D:1A09`、`391D:1A0A`、`391D:1A14`、`391D:1A16` |
| VGN 蜻蜓 3 MINI Turbo | `391D:103C`、`391D:1A35` |
| VGN 蜻蜓 3 MINI Turbo+ | `391D:103D`、`391D:1A36` |
| VGN 蜻蜓 3 Pro | `391D:1A03` |
| VGN 蜻蜓 3 RT+ | `391D:1045`、`391D:1A3E` |
| VGN 蜻蜓 3 SE | `391D:1A01` |
| VGN 蜻蜓 3 Turbo | `391D:1023`、`391D:1A20` |
| VGN 蜻蜓 3 Turbo+ | `391D:1024`、`391D:1A21` |
| VGN 蜻蜓 F1 | `25A7:FA7C` |
| VGN 蜻蜓 F1 MOBA / Pro Max | `3554:F505`、`3554:F506` |
| VGN 蜻蜓 F1 Pro | `3554:F502`、`3554:F503` |
| VGN 蜻蜓 F1 V2 Extreme | `391D:101B`、`391D:1A18` |
| VGN 蜻蜓 F1 V5 Air Turbo | `391D:1042`、`391D:1A3B` |
| VGN 蜻蜓 F1 V5 Air Turbo+ | `391D:1043`、`391D:1A3C` |
| VGN 蜻蜓 F1 V5 Turbo | `391D:1025`、`391D:1A22` |
| VGN 蜻蜓 F1 V5 Turbo+ | `391D:1026`、`391D:1A23` |
| VGN 蜻蜓 F1S | `3554:F50A` |
| VGN 蜻蜓 F2 Master GT | `391D:102D`、`391D:1032` |
| VGN 蜻蜓 F2 Master+ | `3554:FB56`、`3554:FB57` |
| VGN 蜻蜓 F2 Pro Max | `3554:FB3D`、`3554:FB3E` |
| VGN 蜻蜓 King | `372E:10AC`、`372E:10AD`、`9981:6002`、`9981:7002` |

### VXE

| 鼠标或接收器 | VID:PID |
| --- | --- |
| VXE MAD R | `373B:103F`、`373B:104D` |
| VXE MAD R Major Plus | `373B:1040`、`373B:104C` |
| VXE R1 / SE / SE+ | `3554:F58E`、`3554:F58F` |
| VXE R1 Pro / Pro Max | `3554:F58A`、`3554:F58C` |
| VXE R1 SE+ | `373B:1085` |

### ATK

| 鼠标或接收器 | VID:PID |
| --- | --- |
| ATK A9 Ultimate | `373B:11B6`、`373B:11D9` |
| ATK F1 Pro Max | `373B:1086` |
| ATK F1 Ultimate | `373B:102E`、`373B:1031`、`373B:1087` |
| ATK NANO 接收器 | `373B:1216`、`373B:1263`、`373B:1264`、`373B:12DC`、`373B:133F` |
| ATK X1 Pro | `373B:1088` |
| ATK X1 Pro Max | `373B:1089` |
| ATK X1 V2 | `373B:12E9` |


## 赛睿

赛睿支持试验性电量与充电查询。接收器和 USB 线使用的命令可能不同。

| VID:PID | 型号 | 连接 |
| --- | --- | --- |
| `1038:1726` | Rival 650 Wireless | 无线接收器 |
| `1038:172B` | Rival 650 Wireless | 有线 |
| `1038:1830` | Rival 3 Wireless | 无线接收器 |
| `1038:1838` | Aerox 3 Wireless | 无线接收器 |
| `1038:183A` | Aerox 3 Wireless | 有线 |
| `1038:1840` | Prime Wireless | 无线接收器 |
| `1038:1842` | Prime Wireless | 有线 |
| `1038:1848` | Prime Mini Wireless | 无线接收器 |
| `1038:184A` | Prime Mini Wireless | 有线 |
| `1038:1852` | Aerox 5 Wireless | 无线接收器 |
| `1038:1854` | Aerox 5 Wireless | 有线 |
| `1038:1858` | Aerox 9 Wireless | 无线接收器 |
| `1038:185A` | Aerox 9 Wireless | 有线 |
| `1038:185C` | Aerox 5 Wireless Destiny 2 | 无线接收器 |
| `1038:185E` | Aerox 5 Wireless Destiny 2 | 有线 |
| `1038:1860` | Aerox 5 Wireless Diablo IV | 无线接收器 |
| `1038:1862` | Aerox 5 Wireless Diablo IV | 有线 |
| `1038:1872` | Rival 3 Wireless Gen 2 | 无线接收器 |
| `1038:1874` | Aerox 9 Wireless WoW | 无线接收器 |
| `1038:1876` | Aerox 9 Wireless WoW | 有线 |
| `1038:1878` | Aerox 3 Wireless CS2 Dragon Lore | 无线接收器 |
| `1038:187A` | Aerox 3 Wireless CS2 Dragon Lore | 有线 |

## 反馈未识别型号

请在[问题模板](https://github.com/wenkesong-li/GearPilot/issues/new?template=bug_report.yml)中给出产品全名、连接方式、软件与固件版本、VID/PID 和已尝试的操作。截图请遮住序列号、完整设备路径和个人信息。键盘设置和连接要求详见[使用说明](GUI_USAGE.txt)。

## English

Search this page for the VID and PID shown under Device details. A shared receiver ID alone cannot identify a paired mouse. The tables describe known interfaces. Capability checks and a valid reply determine which values are displayed. Read-only parameters cannot be synced or restored. Physical read-only checks covered the CHERRY MX 8.3 TKL, Logitech GPW2 and Razer Viper V3 Pro. Keyboard writes were simulated. AULA F75 and AJAZZ AK820 Pro replace the entire macro library when saving one macro. See the [English connection guide](../README_EN.md#experimental-keyboard-controls) before editing.
