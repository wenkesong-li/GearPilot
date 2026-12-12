import { validateDPIInput, validateRateInput } from './model'
import type { MouseDevice, ProfileValues } from './types'

export function currentValues(d: MouseDevice): ProfileValues {
  const dpi = !d.dpi.error && d.dpi.x && d.dpi.y
  return { x: dpi ? d.dpi.x! : 0, y: dpi ? d.dpi.y! : 0, rate: d.rate.error ? 0 : d.rate.hz ?? 0 }
}

export function valuesKey(p: ProfileValues) { return [p.x, p.y, p.rate].join('-') }

export function describe(p: ProfileValues) {
  const dpi = p.x === p.y ? p.x : 'X ' + p.x + ' / Y ' + p.y
  return [p.x && dpi + ' DPI', p.rate && p.rate + ' Hz'].filter(Boolean).join('  ·  ') || '暂无读数'
}

export function restoreStatus(d: MouseDevice, p: ProfileValues): string {
  if (d.status !== 'online') return '设备不可用'
  const now = currentValues(d)
  const dpi = p.x !== 0 && (p.x !== now.x || p.y !== now.y)
  const rate = p.rate !== 0 && p.rate !== now.rate
  if (!dpi && !rate) return '当前使用'
  if (dpi && (!now.x || (!d.capabilities.separateAxes && p.x !== p.y) ||
    !validateDPIInput(d, String(p.x), String(p.y), p.x === p.y).value)) return 'DPI 不可恢复'
  if (rate && (!now.rate || !validateRateInput(d, p.rate).value)) return '回报率不可恢复'
  return ''
}
