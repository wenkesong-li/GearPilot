import { expect, test } from 'bun:test'
import { deviceReport, paginateText } from '../src/display'
import { device } from './fixtures'

test('长原文按字符宽度与行数分页，不丢失空白或拆开 Unicode 字符', () => {
  for (const source of ['设备身份错误。'.repeat(90), 'usb:'.repeat(500), '\n'.repeat(60), '🖱️鼠标\r\n'.repeat(50)]) {
    const pages = paginateText(source, 40, 5)
    expect(pages.length).toBeGreaterThan(1)
    expect(pages.join('')).toBe(source)
    expect(pages.every(page => Array.from(page).length <= 40 * 5)).toBe(true)
    expect(pages.every(page => !/^[\uDC00-\uDFFF]|[\uD800-\uDBFF]$/.test(page))).toBe(true)
  }
})

test('设备报告保留完整 ID、未知电量以及所有错误与备注', () => {
  const d = device('receiver/'.repeat(120))
  d.battery.percent = null
  d.battery.error = '充电状态未应答'
  d.dpi.error = 'DPI 原始错误'
  d.notes = ['说明一', '说明二']
  const report = deviceReport(d)
  expect(report.fields.find(f => f.label === '设备 ID')?.value).toBe(d.id)
  expect(report.readings[0]?.value).toBe('未知')
  expect(report.issues).toEqual(['电量 · 充电状态未应答', 'DPI · DPI 原始错误'])
  expect(report.notes).toEqual(d.notes)
})

test('设备详情保留只读能力、品牌、非百分比电量和独立双轴读数', () => {
  const d = device('mchose:one')
  d.vendor = 'mchose'
  d.capabilities.dpiReadOnly = d.capabilities.rateReadOnly = true
  d.capabilities.dpiReason = d.capabilities.rateReason = '实验性支持，当前只读'
  d.battery.percent = null
  d.battery.voltageMV = 3900
  d.dpi = { x: 800, y: 1200, error: '' }
  const { vendor, issues, readings } = deviceReport(d)
  expect(vendor).toBe('迈从')
  expect(issues).toEqual(['DPI、回报率 · 实验性支持，当前只读'])
  expect(readings[0]?.value).toBe('3900 mV')
  expect(readings[1]?.value).toBe('X 800 / Y 1200')
  expect(readings[1]?.detail).toContain('只读')
  expect(readings[2]?.detail).toBe('只读')
})
