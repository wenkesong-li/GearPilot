import type { MouseDevice } from './types'
import { vendorNames } from './types'

export function paginateText(text: string, columns = 26, rows = 7): string[] {
  if (!Number.isInteger(columns) || columns < 2 || !Number.isInteger(rows) || rows < 1) throw new Error('分页尺寸无效')
  const pages: string[] = []
  let page = '', line = 1, column = 0
  for (const char of text.match(/\r\n|./gsu) ?? []) {
    const newline = char === '\n' || char === '\r' || char === '\r\n'
    // 按全格保守预算，不能假定比例字体里的 ASCII 都只有半个汉字宽。
    const width = char === '\t' ? 4 : 1
    const nextLine = newline || column + width > columns ? line + 1 : line
    if (page && nextLine > rows) { pages.push(page); page = ''; line = 1; column = 0 }
    page += char
    if (newline) { line++; column = 0 }
    else { if (column + width > columns) { line++; column = 0 }; column += width }
  }
  if (page || !pages.length) pages.push(page)
  return pages
}

function access(readOnly: boolean, count: number) {
  return readOnly ? '只读' : count ? '可设置' : '未提供'
}

function hex(value: number) { return value.toString(16).toUpperCase().padStart(4, '0') }

export function deviceReport(d: MouseDevice) {
  const { battery: b, capabilities: c, dpi, rate } = d
  const charge = b.chargeText || (b.charging === null ? '充电状态未知' : b.charging ? '正在充电' : '未充电')
  const voltage = b.voltageMV === null ? '' : b.voltageMV + ' mV'
  const power = b.percent === null ? b.level || voltage || '未知' : b.percent + '%'
  const axes = dpi.x === dpi.y ? String(dpi.x ?? '未知') : 'X ' + (dpi.x ?? '未知') + ' / Y ' + (dpi.y ?? '未知')
  const readings = [
    { title: '电量', value: power, detail: [charge, b.level, voltage].filter(v => v && v !== power).join(' · ') },
    { title: '当前 DPI', value: axes, detail: access(c.dpiReadOnly, c.dpiRanges.length) + (c.separateAxes ? ' · 支持独立双轴' : ' · 不支持独立双轴') },
    { title: '回报率', value: rate.hz === null ? '未知' : rate.hz + ' Hz', detail: access(c.rateReadOnly, c.pollRates.length) },
  ]
  const fields = [
    { label: 'DPI 范围', value: c.dpiRanges.map(r => r.min === r.max ? String(r.min) : r.min + '–' + r.max + '，步长 ' + r.step).join(' / ') || '未提供' },
    { label: '回报率档位', value: c.pollRates.length ? c.pollRates.join(' / ') + ' Hz' : '未提供' },
    { label: 'VID / PID', value: hex(d.vid) + ' / ' + hex(d.pid) },
    { label: '设备 ID', value: d.id },
  ]
  const messages = new Map<string, string[]>()
  for (const [label, ...reasons] of [
    ['电量', b.error, c.batteryReason],
    ['DPI', dpi.error, c.dpiReason],
    ['回报率', rate.error, c.rateReason],
  ] as const) {
    for (const reason of new Set(reasons)) {
      if (reason) messages.set(reason, [...(messages.get(reason) ?? []), label])
    }
  }
  const issues = Array.from(messages, ([message, labels]) => labels.join('、') + ' · ' + message)
  return { vendor: vendorNames[d.vendor], readings, fields, issues, notes: d.notes }
}
