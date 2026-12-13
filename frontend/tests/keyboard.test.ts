import { expect, test } from 'bun:test'
import { isSnapshot } from '../src/api'
import { createWorkspace } from '../src/workspace'
import { deviceReport } from '../src/display'
import { shortName } from '../src/model'
import { device, snapshot } from './fixtures'
import type { MouseDevice } from '../src/types'

function keyboard(): MouseDevice {
  const d = device('receiver')
  d.kind = 'keyboard'
  d.vendor = 'cherry'
  d.name = 'CHERRY MX 8.3 TKL Wireless'
  d.vid = 0x046a
  d.pid = 0x01db
  d.capabilities.dpiReadOnly = d.capabilities.rateReadOnly = true
  d.capabilities.dpiRanges = []
  d.capabilities.pollRates = []
  d.dpi.x = d.dpi.y = d.rate.hz = null
  d.battery.percent = 44
  return d
}

test('樱桃设备详情显示电量、连接和充电状态，隐藏鼠标参数', () => {
  const key = keyboard()
  expect(isSnapshot(snapshot([key, device()]))).toBe(true)
  expect(shortName(key)).toBe('MX 8.3 TKL')
  const report = deviceReport(key)
  expect(report.vendor).toBe('樱桃')
  expect(report.readings.map(r => r.value)).toEqual(['44%', '未充电', '无线接收器'])
  expect(JSON.stringify(report)).not.toMatch(/DPI|回报率/)
  expect(isSnapshot(snapshot([{ ...key, kind: 'mouse' }]))).toBe(false)
})

test('键盘与鼠标同时在线时禁止误写和同步到键盘', async () => {
  const key = keyboard()
  let writes = 0
  const reject = async (): Promise<never> => { writes++; throw new Error('unexpected write') }
  const w = createWorkspace({ scan: async () => snapshot([key, device()]), setDPI: reject, setRate: reject, restoreProfile: reject })
  await w.scan()
  expect(await w.applyDPI(1600, 1600)).toBe(false)
  expect(await w.applyRate(500)).toBe(false)
  expect(await w.restore(key.id, { x: 1600, y: 1600, rate: 500 })).toBe(false)
  w.select('usb:one')
  expect(await w.applyDPI(1600, 1600, [key.id])).toBe(false)
  expect(writes).toBe(0)
  w.select(key.id)
  w.background(snapshot([device(), { ...key, battery: { ...key.battery, percent: 47 } }]), false)
  expect(w.selected()?.battery.percent).toBe(47)
  w.dispose()
})
