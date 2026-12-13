# 桌面版与浏览器预览 · 6.0.0

6.0.0 提供 Windows 桌面版与命令行工具。桌面版把 Vue 单页内嵌到 Go 可执行文件中，通过 WebView2 显示。Windows 宿主处理 HID 通信和蓝牙电量读取。

## 如何查看界面

在 [frontend](../frontend/README.md) 中启动开发服务后，访问[演示模式](http://127.0.0.1:5173/?demo=1)。该页面只使用内存中的样本，能预览多设备、鼠标配置历史、只读状态、主题与样式。内置样本覆盖鼠标。键盘配置界面依赖原生桥接或测试用模拟响应。程序安装、托盘、任务栏、登录启动和真实读写需要 Windows 宿主。

![主题和样式预览](images/appearance.png)

## 浏览器适配需要解决的问题

| 可复用内容 | 仍需重新实现或验证的内容 |
| --- | --- |
| Vue 组件、主题、设备能力模型、参数校验、只读状态 | 浏览器设备授权、连接和断开事件、每种协议的报告传输与匹配。 |
| 设备选择、预设、历史组合和备注界面 | 站点存储、设备身份稳定性以及重新配对后的隔离。 |
| 键盘布局、Fn 组合、宏步骤和灯光编辑 | 型号与接口校验、宏库覆盖确认、写后读回和设备断开处理。 |
| 兼容性表和模拟协议用例 | 共享接收器、不同 HID 集合、Feature Report 与无线响应的实物测试。 |

网页预览不申请设备权限。迈从的[可选采集辅助工具](MCHOSE_CAPTURE.md)仅适用于指定的官方页面，不会让本项目预览页获得设备控制权限。

## English

The Windows desktop application embeds a Vue page in WebView2. The local development preview uses sample mouse data only. Keyboard settings require the native bridge or simulated test responses. Browser device permissions, transport, device identity and persistent storage would need separate implementation and hardware validation.
