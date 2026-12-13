# VGN、VXE 与 ATK 电量及蜻蜓 F1 Pro 档位 · 6.0.0

完整标识见[兼容性表](COMPATIBILITY.md)。运行时根据 [USB 目录](../go/extra_catalog.go)选择候选协议，在 [Windows 传输层](../go/extra_windows.go)复核实际描述符，再由[解析器](../go/extra_mouse.go)检查回复。仅以下 F1 Pro 接口提供 DPI 设置。此组协议不修改回报率。VGN N75 Pro 和 ATK V75X 等键盘电量走独立的[键鼠电量接口表](../go/power_catalog.go)。

## 识别与收发

仅命中 VID/PID 还不够。用途页、用途、报告标识和 Windows 报告长度必须匹配。表中所有偏移从报告首字节开始，未编号报告包含 Windows 的前导 0。十六进制字段未标注进制前缀。

| 设备族 | Usage Page / Usage | 长度 | 读取与校验 |
| --- | --- | --- | --- |
| CompX，含部分蜻蜓 F1、F2、R1、MAD R、ATK | FF02 / 0002 | 17 | `08 04` 查询，回复状态为 0，整帧字节和低八位为 55。偏移 6 为百分比，7 为充电状态。偏移 8–9 为大端毫伏值，仅保留 2000–5000。 |
| 早期蜻蜓 F1 `25A7:FA7C` | FF02 / 0002 和 FF01 / 0000 | 17 | 产品名须为 VGN F1，制造商为 Compx。同一物理 USB 父节点的唯一 Feature 08 与 Input 09 成对使用。输入包须通过校验且电量在 1–100。 |
| 蜻蜓 3 SE、Pro 等 | FF01 / 0010 | 65 | `00 55 30` 查询，回复命令为 30，偏移 9、10 为电量与状态。 |
| 蜻蜓 3 Turbo、MINI、RT+、F1 V5 等 | FFC1 / 0001 | 64 | `B3 06` 查询，`B4 06` 回复。偏移 20 的低七位为电量，高位为充电标志。 |
| 蜻蜓 F1 V2 Extreme、Falcon 3 | FFA0 / 0002 | 33 | `A0 02 25` 回复的偏移 3 为百分比。 |
| 蜻蜓 King | FF10 / 0010 | 64 | 报告 20 的偏移 8 须为 08，偏移 17 为百分比。 |
| ATK NANO、部分 X1 V2 | FF05 / 0001 | 64 | 请求以 `08 7D 72` 开始，回复须为 `08 72` 且命令 07 匹配，偏移 7 为百分比。 |

设备无响应、通道重复、校验失败或未知状态都不能产生虚构的读数。没有可靠充电标志时保留未知状态。不同型号可共用接收器，优先使用明确的产品名。只有标准鼠标集合且产品名称明确时，未列出的型号才显示识别卡片，程序不会猜测查询命令。

## F1 Pro 的档位与 DPI

[档位协议](../go/vgn_f1.go)限定有线 `3554:F502` 和无线接收器 `3554:F503`。其他 F1 变体及共用 CompX 电量报文的设备不复用此写入逻辑。

1. 检查配置头、校验值、档位数、当前索引和每档 DPI。无法确认档位表时保留独立的有效电量。
2. 目标值需在 100–26000 范围内，步长 50，X/Y 相同。已有数值只切换索引。**新数值会覆盖当前档位**，同步和恢复也使用此逻辑。
3. 写入前再次比对配置，写入后核对目标档位和其他档位。若配置改变或应答不确定，退出 VGN HUB 并刷新，避免重复写入。

[模拟测试](../go/vgn_f1_test.go)覆盖档位和异常回复，未完成 F1 Pro 实机写入验证。

## F2 Master+ 的额外读取

只对 `3554:FB56` 和 `3554:FB57` 读取配置。`08 08` 从地址 0 读取六字节，每两个字节的和取低八位须等于 55。三个字段分别表示回报率代码、档位数和当前索引。随后在 `0C + 4 × 索引` 读取四字节的档位，验证重复的低字节与校验和，按 50 DPI 步长还原。任一配置检查失败时保留独立的有效电量。

## 测试与参考

[模拟测试](../go/extra_mouse_test.go)覆盖查询、回显、校验失败、异常电量及 F2 Master+ 配置。[Windows 测试](../go/extra_windows_test.go)验证用途页、长度和报告 ID 筛选。以上设备仍需不同固件的 Windows 实机测试。

参考 [VGN Battery](https://github.com/zerobeyondlogic/vgn-battery)、[OpenMouse](https://github.com/OpenMouse-Project/mouse-protocol)、[MyFinder](https://github.com/wushuai0802/myfinder-device-battery/tree/main/engine/providers)、[Wireless Device Battery Monitor](https://github.com/ferloom/Wireless-Device-Battery-Monitor/tree/main/src/drivers) 和 [Battery Hub](https://github.com/battery-hub/battery-hub/tree/main/src/main/hid/drivers)。
