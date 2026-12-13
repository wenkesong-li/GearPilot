import { keys, type MacroEvent } from './keyboard'
import type { MouseDevice } from './types'

export const boards = {
  f75: {
    name: 'AULA F75',
    vendor: 'aula',
    vid: 0x258a,
    pid: 0x010c,
    link: 'USB 有线',
    effects: ['常亮', '呼吸'],
  },
  ak820: {
    name: 'AJAZZ AK820 Pro',
    vendor: 'ajazz',
    vid: 0x0c45,
    pid: 0xfdfd,
    link: '2.4G 接收器',
    effects: ['常亮', '呼吸'],
  },
  g75: {
    name: 'MCHOSE G75 V2',
    vendor: 'mchose',
    vid: 0x3837,
    pid: 0x2021,
    link: 'USB 有线',
    effects: ['静谧', '脉动'],
  },
} as const
export type Board = keyof typeof boards
export const boardPages = ['按键映射', 'Fn 组合', '灯光', '宏'] as const
export type BoardPage = (typeof boardPages)[number]
export type BoardCommand = { model: Board; revision?: string } & (
  | { op: 'bind'; key: number; target: number; fn: boolean }
  | { op: 'light'; brightness: number; effect: number; color: number; speed: number }
  | { op: 'macro'; key: number; steps: MacroEvent[]; replaceBank: boolean }
)
export interface BoardReply {
  revision: string
  message: string
  applied: boolean
  verified: boolean
}

export function isBoardDevice(d: Partial<MouseDevice>) {
  if (!d.board || !Object.hasOwn(boards, d.board)) return false
  const model = boards[d.board]
  return d.kind === 'keyboard' && model.vid === d.vid && model.pid === d.pid && model.vendor === d.vendor
}

export function boardHint(d: MouseDevice) {
  if (isBoardDevice(d)) return '板载改键、Fn 组合、灯光和宏'
  if (d.vendor === 'aula' && /\bF75\b/i.test(d.name)) return 'F75 板载管理请使用 USB 数据线'
  if (d.vendor === 'ajazz' && /AK820\s*Pro/i.test(d.name)) return 'AK820 Pro 板载管理请使用匹配的 2.4G 接收器'
  if (d.vendor === 'mchose' && /G75\s*V2/i.test(d.name)) return 'G75 V2 板载管理请使用 USB 数据线'
  return '当前连接仅支持电量监测'
}

export const targets = keys.filter((k) => k.code >= 4 && k.code <= 82)
export function sourceKeys(model: Board, fn: boolean) {
  return targets.filter((k) => {
    if (k.code === 73) return false
    if (model === 'ak820' && fn && [41, 49, 42, 74].includes(k.code)) return false
    if (model === 'f75' && k.code === 74) return false
    return model !== 'ak820' || k.code !== 77
  })
}
export const colors = ['红', '绿', '蓝', '黄', '紫', '青', '白']
export const swatches = ['#ff0000', '#00ff00', '#0000ff', '#ffff00', '#ff00ff', '#00ffff', '#ffffff']
