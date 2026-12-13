import { describe, expect, test } from 'bun:test'
import { batteryDisplay, dpiPresets, validateDPIInput, validateRateInput } from '../src/model'
import { device } from './fixtures'

describe('设备报告的设置边界', () => {
  test('常用 DPI 每 100 一档，按实际范围和步长过滤', () => {
    const c = device().capabilities
    c.dpiRanges = [{ min: 100, max: 1000, step: 5 }, { min: 1000, max: 2000, step: 10 }, { min: 2000, max: 5000, step: 20 }]
    expect(dpiPresets(c)).toEqual(Array.from({ length: 29 }, (_, i) => 400 + i * 100))
    c.dpiRanges = [{ min: 900, max: 1500, step: 200 }]
    expect(dpiPresets(c)).toEqual([900, 1100, 1300, 1500])
    expect(dpiPresets(c, [900, 1000, 1500, 1700])).toEqual([900, 1500])
    expect(dpiPresets(c, [])).toEqual([])
    expect(dpiPresets(c, null)).toEqual([900, 1100, 1300, 1500])
    c.dpiRanges = [{ min: 100, max: 44000, step: 5 }]
    expect(dpiPresets(c, [875, 44000])).toEqual([875, 44000])
  })
  test('板载及设备自带档位保持原有顺序，不补充额外选项', () => {
    const c = device().capabilities
    c.controlMode = 'onboard'
    c.dpiRanges = [{ min: 400, max: 3200, step: 50 }, { min: 850, max: 850, step: 1 }]
    expect(dpiPresets(c)).toEqual([850])
    c.dpiStages = [1600, 850, 1600]
    expect(dpiPresets(c)).toEqual([1600, 850])
    expect(dpiPresets(c, [900])).toEqual([1600, 850])
  })
  test('连续范围、离散档位、步长与双轴分别校验，不擅自舍入', () => {
    const d = device()
    d.capabilities.dpiRanges = [{ min: 200, max: 12000, step: 50 }, { min: 16000, max: 16000, step: 1 }]
    expect(validateDPIInput(d, '850', '1200', false)).toEqual({ value: { x: 850, y: 1200 }, error: '' })
    expect(validateDPIInput(d, '825', '1200', false).error).toContain('步长')
    expect(validateDPIInput(d, '16000', '', true).value).toEqual({ x: 16000, y: 16000 })
    for (const invalid of ['', '8e2', '800.5', '0', '-800', '65536']) expect(validateDPIInput(d, invalid, '800', false).value).toBeNull()
  })
  test('VXE R1 SE+ 两轴都遵守 10000 DPI 前后的不同步长', () => {
    const d = device()
    d.vendor = 'vxe'
    d.capabilities.dpiRanges = [{ min: 200, max: 10000, step: 50 }, { min: 10100, max: 18000, step: 100 }]
    expect(validateDPIInput(d, '9950', '10100', false).value).toEqual({ x: 9950, y: 10100 })
    expect(validateDPIInput(d, '1600', '10050', false).error).toContain('Y 轴')
    expect(validateDPIInput(d, '1600', '10050', true).value).toEqual({ x: 1600, y: 1600 })
    expect(validateDPIInput(d, '18000', '18100', false).value).toBeNull()
  })
  test('只读、设备离线、不可用档位均不能触发设置', () => {
    const d = device()
    d.capabilities.dpiReadOnly = true
    d.capabilities.dpiReason = '当前模式仅支持读取'
    expect(validateDPIInput(d, '1600', '1600', true).error).toContain('仅支持读取')
    expect(validateRateInput(d, 250).error).toContain('档位')
    d.status = 'unavailable'
    expect(validateRateInput(d, 1000).value).toBeNull()
  })
  test('百分比未知保留等级或电压，不显示0%', () => {
    const b = device().battery
    b.percent = null; b.level = '电量充足'; b.voltageMV = 3900
    expect(batteryDisplay(b).value).toBe('电量充足')
    expect(batteryDisplay(b).detail).toContain('3900 mV')
    b.level = ''; b.voltageMV = null
    expect(batteryDisplay(b).value).toBe('未知')
    b.percent = 0
    expect(batteryDisplay(b).value).toBe('0')
    expect(batteryDisplay(b).unit).toBe('%')
  })
})

test('充电查询失败时保留已读到的百分比或电压', () => {
  const b = device().battery
  b.error = '充电状态查询失败'
  expect(batteryDisplay(b).hasValue).toBe(true)
  expect(batteryDisplay(b).value).toBe('68')
  b.percent = null; b.voltageMV = 3800
  expect(batteryDisplay(b).hasValue).toBe(true)
  b.voltageMV = null
  expect(batteryDisplay(b).hasValue).toBe(false)
})
