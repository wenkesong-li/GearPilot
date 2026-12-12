# Mouse Control 5.0.0 兼容性

[返回首页](../README.md) · [按协议查雷蛇型号](MOUSE_PROTOCOL.md) · [罗技接收器](LOGITECH_RECEIVERS.md) · [迈从 0x4D 型号](MCHOSE_PROTOCOL.md) · [VGN、VXE、ATK](VGN_PROTOCOL.md)

## 如何核对自己的鼠标

打开「设备详情」，记录型号、连接方式和 VID / PID。在本页及对应品牌协议页查找十六进制编号，例如 `5253:1021`。同一个接收器能配不同的鼠标，有线和无线也常用不同编号。没有相应控制通道时，识别卡片只显示设备名与原因。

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
| 雷蛇 Viper V3 Pro 无线 `1532:00C1` | 5.0 Windows 本机查询 | 取得电量、充电状态、双轴 DPI 与回报率。未更改硬件参数。 |
| 雷蛇 DeathAdder V4 Pro 无线 `1532:00BF` | 既有项目记录 | 电量和参数读取，CLI 修改 DPI 与回报率后恢复并读回。 |
| GPW5 `046D:C54D` / `046D:C0A8` | 协议模拟 | 无线长报告、直连地址回退、短电量回复、板载配置和只读限制。 |
| 迈从 A7 Pro `5253:1021` / `5253:0010` | 公开报文回放、模拟收发 | 71% 电量、1600 DPI、1000 Hz 样例，另测休眠、切换配对和配置变化。 |
| 蜻蜓、VXE、ATK、其他迈从和赛睿 | 描述符与协议测试 | 覆盖各协议的有效帧和异常帧，未完成逐型号真机测试。 |

## 雷蛇

[127 个 USB 标识的逐项能力表](MOUSE_PROTOCOL.md)包含 76 个电量查询条目、112 个 DPI 读取条目和 111 个回报率条目。4 个新增 DPI 条目只读。早期鼠标、接收器、同一鼠标的有线与无线连接各占一个标识。

## 罗技

下表是有线设备名称映射。无线鼠标按接收器槽位、HID++ 型号信息及名称解析，不能用接收器 PID 推断鼠标型号。名单外的 HID++ 鼠标和轨迹球也可动态发现。GPW5 仅查询，其他型号根据设备能力和板载模式决定能否写入。见 [HID++ 细节](LOGITECH_PROTOCOL.md)。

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

## 迈从与蜻蜓等新增 USB 接口

5.0 新增的 110 组 VID/PID 包括迈从 41 组、VGN 46 组、VXE 9 组和 ATK 14 组。下表按名称归并。同一行可能包含鼠标本体、不同接收器，或配对后才能区分的型号。均为实验性读取。另有 14 款迈从新协议型号和 3 个共用接收器，见 [0x4D 目录](MCHOSE_PROTOCOL.md)。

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

请在[问题模板](https://github.com/wenkesong-li/mouse-control/issues/new?template=bug_report.yml)中给出产品全名、连接方式、软件与固件版本、VID/PID 和已尝试的操作。截图请遮住序列号、完整设备路径和个人信息。键盘、耳机、按键映射、宏、灯效和固件升级不在当前范围。

## English

Search this page for the VID and PID shown under Device details. A shared receiver ID alone cannot identify a paired mouse. The tables describe known interfaces. Capability checks and a valid reply determine which values are displayed. Read-only parameters cannot be synced or restored. Only the Viper V3 Pro was physically tested during this update.
