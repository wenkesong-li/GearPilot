# GearPilot 前端

Vue 3、TypeScript、Naive UI、Vite。Windows 应用通过 WebView2 显示内嵌单页。设备扫描和写入由 Go 执行。

下列截图使用模拟设备，演示桌面原生接口接入后的显示效果。

![浅色主界面](../docs/images/overview.png)

## 运行

在 `frontend` 目录中使用 Node.js 22.12+ 和 Bun。

```powershell
bun install --frozen-lockfile
bun test
bun run build
bun run dev
```

[演示入口](http://127.0.0.1:5173/?demo=1)包含雷蛇、MX Master 3S、GPW5、迈从 A7 Pro 与蜻蜓 F2 Master+。配置历史使用演示记录。追加 `&stress=1` 可检查 12 台设备、长名称、滚动详情、读取失败及陈旧状态。生产构建移除演示入口，普通浏览器打开成品不会读取真实键鼠。键盘编辑和类型筛选可通过模拟原生响应测试，开发演示入口只提供鼠标样例。

## 界面与状态

| 文件 | 负责内容 |
| --- | --- |
| `src/App.vue` | 可折叠设备列表、键鼠分类、当前设备、电量、DPI、回报率、同步与单窗口详情。 |
| `src/components/DesktopSettings.vue` | 登录启动、关闭动作、主题、任务栏显示、品牌列表和关于页面。 |
| `src/deviceTabs.ts`、`src/brandCatalog.ts` | 键鼠分类计数、品牌与型号搜索、连接条件。 |
| `src/components/DPIPresetSettings.vue`、`DPIPresets.vue` | 编辑共享快捷值，按型号、范围和步长过滤。`null` 表示默认列表，空数组表示隐藏快捷值。 |
| `src/components/KeyboardPanel.vue`、`KeyboardLayout.vue`、`KeyboardManager.vue`、`src/keyboard.ts` | 电量面板、CHERRY 键位和配置管理。 |
| `src/components/Board75Layout.vue`、`Board75Manager.vue`、`src/board75.ts` | F75、AK820 Pro、G75 V2 的物理布局、基础层、Fn 组合、灯光和写入确认。 |
| `src/components/MacroEditor.vue` | 焦点内录制、手动编辑、时长与步骤限制。 |
| `src/components/BrandIcon.vue` | 本地品牌图标及 VGN、VXE、ATK 的文字标识。 |
| `src/components/ProfileHistory.vue` | 保存、备注、恢复和删除。展示设备可用性及恢复受限原因。 |
| `src/types.ts` 与 `src/api.ts` | 品牌表、请求类型、响应验证。只接受品牌表自有属性，避免未知品牌进入组件。 |
| `src/workspace.ts`、`src/drafts.ts` | 设备选择、并发状态、未应用的输入和异步结果归属。 |
| `src/model.ts`、`src/profiles.ts` | 显示格式、范围校验、只读限制和可恢复性。 |
| `src/theme.ts`、`src/style.css` | 主题、强调色、面板样式、尺寸与布局。 |

在原生模式下，`window.mouseNativeSubmit` 接收请求。前端根据请求 ID 等待 `mouse:response`。设备断开时保持选中身份，避免把修改转移到同名设备。默认刷新间隔为 30 秒，编辑参数或执行操作时暂缓。变更 DPI 和回报率需要分别应用。

| 外观设置 | 支持的品牌 |
| --- | --- |
| ![主题和样式](../docs/images/appearance.png) | ![品牌分类与型号筛选](../docs/images/brands.png) |

## 界面检查

- 在默认 900 × 548 和最小 760 × 440 客户区检查布局、滚动与键盘焦点。检查品牌分类和搜索，验证切换设备或断开时不会把编辑交给另一台设备。
- 浅色和深色各检查一次。只读设备须保留读数，并解释为什么不能应用。无有效电量时不要显示 0%。
- 对照[键盘兼容性](../docs/COMPATIBILITY.md)检查改键、Fn、灯光和宏。确认 F75、AK820 Pro 的覆盖提示可见，失焦停止录制，取消确认不发送写入。
- 在 GPW3 板载模式中检查切换确认与取消，在主机模式中检查快捷值的添加、移除、恢复和滚动。切到键盘后不显示鼠标控制项。
- 用模拟数据更新 `docs/images` 中的配图，保留演示模式自带标识，并在文档中标明数据来源。中英文首页共用同一组图片。
- `bun run build` 先执行 `vue-tsc --noEmit`，再产出单文件 `dist/index.html`。完整桌面构建见[开发说明](../docs/DEVELOPMENT.md)。

## 字体资源

`src/fonts.css` 引用 `MouseUISans.woff2`，字重 400–700。缺字时回退到系统字体。在仓库根目录执行 `python scripts/update-ui-font.py` 检查字符覆盖和哈希。

新增文字后，准备 [Noto Sans SC 原始字体与 OFL](https://github.com/google/fonts/tree/main/ofl/notosanssc)，分别保存为 `.cache/fonts/NotoSansSC.ttf`、`.cache/fonts/OFL.txt`。安装 fonttools 与 brotli 后执行 `python scripts/update-ui-font.py --refresh`。同步保留字体、`font-manifest.json` 和许可。普通构建无需字体转换工具。
