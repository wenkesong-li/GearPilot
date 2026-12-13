export interface Light {
  on: boolean
  effect: number
  brightness: number
  speed: number
  direction: number
  random: boolean
  rgb: number[]
}
export interface MacroEvent {
  delay: number
  down: boolean
  key: number
}
export interface KeyboardState {
  revision: string
  active: number
  profiles: { light: Light; rate: number }[]
  keys: number[]
  colors: number[]
  macros: MacroEvent[][]
  macroLocked: boolean
}
export interface Binding {
  slot: number
  target: number
  mods: number
  steps?: MacroEvent[]
}
export type KeyboardChange =
  | { op: 'switch' | 'restoreKeys' }
  | { op: 'rate'; rate: number }
  | { op: 'light'; light: Light; colors?: number[] }
  | { op: 'bind'; bind: Binding }
export type KeyboardCommand = { op: 'read' } | (KeyboardChange & { profile: number; revision: string })
export const effects = [
  '辐射',
  '涟漪',
  '单键响应',
  '常亮',
  '自定义',
  '彩虹',
  '波浪',
  '光谱',
  '呼吸',
  '滚动',
  '曲线',
  '扫描',
]
export const rates = [125, 250, 500, 1000, 2000, 4000]
export const mods = ['Ctrl', 'Shift', 'Alt', 'Win']
export const fnValue = 0xa00100
export const fnSlot = 104
export const pages = ['按键映射', 'Fn 功能', '灯光', '宏', '板载配置', '恢复'] as const
export type KeyboardPage = (typeof pages)[number]

function integer(v: unknown, max: number, min = 0): v is number {
  return typeof v === 'number' && Number.isInteger(v) && v >= min && v <= max
}
export function isKeyboardState(v: unknown): v is KeyboardState {
  if (!v || typeof v !== 'object') return false
  const s = v as KeyboardState
  return (
    typeof s.revision === 'string' &&
    /^[a-f0-9]{64}$/.test(s.revision) &&
    integer(s.active, 3, 1) &&
    Array.isArray(s.keys) &&
    s.keys.length === 126 &&
    s.keys.every((k) => integer(k, 0xffffff)) &&
    Array.isArray(s.colors) &&
    s.colors.length === 126 &&
    s.colors.every((k) => integer(k, 0xffffff)) &&
    Array.isArray(s.profiles) &&
    s.profiles.length === 3 &&
    s.profiles.every((p) => {
      const l = p?.light
      return (
        rates.includes(p?.rate) &&
        l &&
        typeof l.on === 'boolean' &&
        typeof l.random === 'boolean' &&
        integer(l.effect, 11) &&
        integer(l.speed, 4) &&
        integer(l.brightness, 4) &&
        integer(l.direction, 1) &&
        Array.isArray(l.rgb) &&
        l.rgb.length === 3 &&
        l.rgb.every((c: unknown) => integer(c, 255))
      )
    }) &&
    typeof s.macroLocked === 'boolean' &&
    Array.isArray(s.macros) &&
    s.macros.length <= 126 &&
    s.macros.every((m) => Array.isArray(m) && !macroIssue(m))
  )
}

export interface Cap {
  x: number
  y: number
  width: number
  slot: number
  label: string
  name: string
  code: number
  value: number
  tone: string
}
export const keys: Cap[] = []
function row(y: number, start: number, labels: string, slots: number[], codes: number[], slate = false) {
  let x = start
  labels.split(' ').forEach((token, i) => {
    const [label = '', units] = token.split(':')
    const width = Number(units ?? 1),
      slot = slots[i]!,
      code = codes[i]!
    const value = slot === fnSlot ? fnValue : 0x200000 | (code >= 224 ? 256 << (code - 224) : code)
    const name = code >= 224 ? (code >= 228 ? '右 ' : '左 ') + label : label === 'Back' ? 'Backspace' : label
    keys.push({
      x: x * 36,
      y,
      width: width * 36 - 2.5,
      slot,
      label,
      name,
      code,
      value,
      tone: ['Esc', 'Enter'].includes(label) ? 'red' : slate ? 'slate' : 'plain',
    })
    x += width
  })
}
const seq = (start: number, n: number, delta = 1) => Array.from({ length: n }, (_, i) => start + i * delta)
row(0, 0, 'Esc', [0], [41])
for (let i = 0; i < 3; i++)
  row(
    0,
    2 + 4.5 * i,
    seq(1 + 4 * i, 4)
      .map((k) => 'F' + k)
      .join(' '),
    seq(18 + i * 36, 4, 9),
    seq(58 + 4 * i, 4),
    i !== 1,
  )
row(45, 0, '~ 1 2 3 4 5 6 7 8 9 0 - =', seq(1, 13, 9), [53, ...seq(30, 10), 45, 46])
row(45, 13, 'Back:2', [118], [42], true)
row(81, 0, 'Tab:1.5', [2], [43], true)
row(81, 1.5, 'Q W E R T Y U I O P [ ] \\:1.5', seq(11, 13, 9), [20, 26, 8, 21, 23, 28, 24, 12, 18, 19, 47, 48, 49])
row(117, 0, 'Caps:1.75', [3], [57], true)
row(
  117,
  1.75,
  "A S D F G H J K L ; ' Enter:2.25",
  [...seq(12, 11, 9), 120],
  [4, 22, 7, 9, 10, 11, 13, 14, 15, 51, 52, 40],
)
row(153, 0, 'Shift:2.25', [4], [225], true)
row(153, 2.25, 'Z X C V B N M , . /', [...seq(22, 10, 9)], [29, 27, 6, 25, 5, 17, 16, 54, 55, 56])
row(153, 12.25, 'Shift:2.75', [121], [229], true)
row(189, 0, 'Ctrl:1.25 Win:1.25 Alt:1.25', [5, 14, 23], [224, 227, 226], true)
row(189, 3.75, 'Space:6.25', [59], [44])
row(189, 10, 'Alt:1.25 Fn:1.25 Menu:1.25 Ctrl:1.25', [95, 104, 113, 122], [230, 0, 101, 228], true)
row(45, 15.28, 'Ins Home PgUp', [7, 16, 25], [73, 74, 75])
row(81, 15.28, 'Del End PgDn', [8, 17, 26], [76, 77, 78])
row(153, 16.28, '↑', [43], [82], true)
row(189, 15.28, '← ↓ →', [35, 44, 53], [80, 81, 79], true)

export const cap = (slot: number) => keys.find((k) => k.slot === slot)!
export const keyName = (code: number) => keys.find((k) => k.code === code)?.name ?? '未知'
export function bindingName(value: number): string {
  const c = keys.find((k) => k.value === value)
  if (c) return c.name
  if (value >> 16 === 0x70) return '宏 ' + (1 + ((value >> 8) & 255))
  if (value >> 16 === 0x20 && value & 255) {
    const parts = mods.filter((_, i) => value & (256 << i))
    if (value & 0xf000) return '其他组合键'
    return [...parts, keyName(value & 255)].join(' + ')
  }
  return '其他映射'
}
export const different = (s: KeyboardState) => keys.filter((k) => s.keys[k.slot] !== k.value)
export function macroIssue(events: MacroEvent[]): string {
  if (!events.length) return '请先录制或添加按键'
  if (events.length > 96) return '每个宏最多 96 步'
  const held = new Set<number>()
  let duration = 0
  for (const e of events) {
    if (!e || typeof e.down !== 'boolean' || !e.key || !keys.some((k) => k.code === e.key)) return '含有不支持的按键'
    if (!integer(e.delay, 5000, 1)) return '每步延时为 1 至 5000 毫秒'
    if (held.has(e.key) === e.down) return '请检查 ' + keyName(e.key) + ' 的按下与抬起顺序'
    if (e.down) held.add(e.key)
    else held.delete(e.key)
    if (held.size > 6) return '最多同时按下 6 个键'
    duration += e.delay
  }
  if (duration > 30000) return '宏总时长不能超过 30 秒'
  return held.size ? '还有按键未抬起' : ''
}
export function fromCode(code: string) {
  const special: Record<string, number> = {
    Backquote: 53,
    Minus: 45,
    Equal: 46,
    BracketLeft: 47,
    BracketRight: 48,
    Backslash: 49,
    Semicolon: 51,
    Quote: 52,
    Comma: 54,
    Period: 55,
    Slash: 56,
    Escape: 41,
    Backspace: 42,
    CapsLock: 57,
    Insert: 73,
    Delete: 76,
    PageUp: 75,
    PageDown: 78,
    ArrowUp: 82,
    ArrowDown: 81,
    ArrowLeft: 80,
    ArrowRight: 79,
    ContextMenu: 101,
    ControlLeft: 224,
    ShiftLeft: 225,
    AltLeft: 226,
    MetaLeft: 227,
    ControlRight: 228,
    ShiftRight: 229,
    AltRight: 230,
  }
  return special[code] ?? keys.find((k) => k.label === code.replace(/^(Key|Digit)/, ''))?.code
}
export const fnCombos: Record<string, string> = {
  Esc: '切换板载配置',
  F1: '静音',
  F2: '音量减',
  F3: '音量加',
  F4: '开关背光',
  F5: '提高亮度',
  F6: '降低亮度',
  F7: '减慢灯效',
  F8: '加快灯效',
  F9: '樱桃软件',
  F10: '搜索',
  F11: '文件管理器',
  F12: '切换灯效',
  End: '单键配色',
  Space: '切换颜色',
  Enter: 'Windows / macOS',
  Ins: '截屏',
  Home: '滚动锁定',
  PgUp: '暂停',
  Back: '长按 5 秒恢复出厂',
  '1': '蓝牙通道 1',
  '2': '蓝牙通道 2',
  '3': '蓝牙通道 3',
  '4': '长按重新配对接收器',
}
