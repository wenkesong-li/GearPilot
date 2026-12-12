import { version } from '../package.json'
import { currentValues, valuesKey, restoreStatus } from './profiles'
import type { MouseAPI, MouseDevice, MouseProfile } from './types'
const demoDevice: MouseDevice = {
  id: 'demo:razer:v4', name: '雷蛇 DeathAdder V4 Pro', vendor: 'razer', connection: '无线接收器', vid: 0x1532, pid: 0xbf, status: 'online',
  battery: { percent: 68, level: '', voltageMV: null, charging: false, chargeText: '未充电', error: '' }, dpi: { x: 1600, y: 1600, error: '' }, rate: { hz: 1000, error: '' },
  capabilities: { battery: true, dpiRanges: [{ min: 100, max: 45000, step: 1 }], separateAxes: true, pollRates: [125, 500, 1000, 2000, 4000, 8000], dpiReadOnly: false, rateReadOnly: false, batteryReason: '', dpiReason: '', rateReason: '' }, notes: ['通用鼠标示意图，不代表产品外观。'],
}
export function createDemoAPI(stress = false): MouseAPI {
  const devices: MouseDevice[] = [structuredClone(demoDevice), { ...structuredClone(demoDevice), id: 'demo:logitech:mx', name: '罗技 MX Master 3S', vendor: 'logitech', connection: 'Bolt 接收器', vid: 0x046d, pid: 0xc548, battery: { percent: null, level: '电量充足', voltageMV: 3900, charging: false, chargeText: '未充电', error: '' }, dpi: { x: 800, y: 800, error: '' }, rate: { hz: null, error: '' }, capabilities: { ...structuredClone(demoDevice.capabilities), dpiRanges: [{ min: 200, max: 8000, step: 50 }], separateAxes: false, pollRates: [], rateReadOnly: true, rateReason: '当前连接未提供回报率设置。' } }]
  if (stress) {
    for (let index = 2; index < 12; index++) devices.push({ ...structuredClone(demoDevice), id: `demo:stress:${index}`, name: `雷蛇 第 ${index + 1} 台演示鼠标` })
    devices[0]!.capabilities.pollRates = [125, 250, 500, 1000, 2000, 4000, 8000]
    devices[0]!.name = '雷蛇 DeathAdder V4 Pro 无线接收器与长型号名称排版验证'
    devices[0]!.notes = ['完整详情开始。' + '本段用于检查长消息滚动显示，所有信息均需可以访问。'.repeat(35) + '完整详情结束。']
    devices[0]!.id = 'demo:stress:' + 'long-device-identity-'.repeat(18)
    const unavailable = devices[2]!
    const error = '设备未应答，可能休眠、关机或超出接收范围；请移动鼠标或检查电源'
    unavailable.status = 'unavailable'
    unavailable.battery = { ...unavailable.battery, percent: null, charging: null, chargeText: '', error }
    unavailable.dpi = { x: null, y: null, error }
    unavailable.rate = { hz: null, error }
  } else {
    const samples = [
      { vendor: 'logitech', name: '罗技 GPW5 · PRO X2 SUPERSTRIKE', vid: 0x046d, pid: 0xc54d, max: 44000, dpi: 800, hz: 4000, percent: 82 },
      { vendor: 'mchose', name: '迈从 A7 Pro', vid: 0x5253, pid: 0x1021, max: 26000, dpi: 1600, hz: 1000, percent: 71 },
      { vendor: 'vgn', name: 'VGN 蜻蜓 F2 Master+', vid: 0x3554, pid: 0xfb56, max: 26000, dpi: 1200, hz: 2000, percent: 56 },
    ] as const
    for (const m of samples) {
      const reason = '此型号仅支持读取，无法修改或同步设置'
      devices.push({ ...structuredClone(demoDevice), id: 'demo:' + m.vendor + ':' + m.pid, name: m.name,
        vendor: m.vendor, vid: m.vid, pid: m.pid, battery: { ...demoDevice.battery, percent: m.percent },
        dpi: { x: m.dpi, y: m.dpi, error: '' }, rate: { hz: m.hz, error: '' },
        capabilities: { ...structuredClone(demoDevice.capabilities), separateAxes: m.vendor === 'logitech',
          dpiRanges: [{ min: 100, max: m.max, step: 50 }], dpiReadOnly: true, rateReadOnly: true,
          dpiReason: reason, rateReason: reason }, notes: ['演示数据，仅用于界面预览。'] })
    }
  }
  const records = new Map<string, MouseProfile[]>()
  function remember(d: MouseDevice, note?: string) {
    const values = currentValues(d)
    const list = records.get(d.id) ?? []
    const old = list.find(p => valuesKey(p) === valuesKey(values))
    const entry = { ...values, note: note ?? old?.note ?? '', savedAt: new Date().toISOString() }
    let unnamed = 0
    records.set(d.id, [entry, ...list.filter(p => p !== old)].filter(p => p.note || ++unnamed <= 30))
  }
  let scans = 0
  if (!stress) {
    const d = structuredClone(demoDevice)
    for (const [dpi, rate, note] of [[800, 1000, '精细绘图'], [2400, 500, '双屏办公'], [1600, 1000, '日常使用']] as const) {
      d.dpi.x = d.dpi.y = dpi
      d.rate.hz = rate
      remember(d, note)
    }
  }
  const wait = (): Promise<void> => new Promise(resolve => setTimeout(resolve, 420))
  return {
    async history(id, action, values, note) {
      const d = devices.find(d => d.id === id)
      if (!d) throw new Error('演示设备已断开')
      const list = records.get(id) ?? []
      if (values) {
        const index = list.findIndex(p => valuesKey(p) === valuesKey(values))
        if (action === 'saveProfile') remember(d, note)
        else if (index < 0) throw new Error('未找到记录')
        else if (action === 'editProfile') list[index]!.note = note ?? ''
        else if (action === 'deleteProfile') list.splice(index, 1)
      }
      return structuredClone(records.get(id) ?? [])
    },
    async restoreProfile(id, values) {
      const d = devices.find(d => d.id === id)
      const p = records.get(id)?.find(row => valuesKey(row) === valuesKey(values))
      if (!d || !p || restoreStatus(d, p)) throw new Error('无法恢复该配置')
      await wait()
      remember(d)
      if (p.x) d.dpi = { x: p.x, y: p.y, error: '' }
      if (p.rate) d.rate = { hz: p.rate, error: '' }
      remember(d)
      return { changed: true, message: '演示：已恢复配置', device: structuredClone(d) }
    },
    async scan() {
      await wait()
      if (stress && scans++ > 0) throw new Error('压力预览的完整错误开始。' + '设备未响应，保留上次读数；不要重发设置，请检查连接。'.repeat(35) + '压力预览的完整错误结束')
      return { version, scannedAt: new Date().toISOString(), devices: structuredClone(devices) }
    },
    async setDPI(id, x, y) { await wait(); const d = devices.find(d => d.id === id); if (!d) throw new Error('演示设备已断开'); const changed = d.dpi.x !== x || d.dpi.y !== y; remember(d); d.dpi = { x, y, error: '' }; remember(d); return { changed, message: '演示：DPI 读回确认', device: structuredClone(d) } },
    async setRate(id, rate) { await wait(); const d = devices.find(d => d.id === id); if (!d) throw new Error('演示设备已断开'); const changed = d.rate.hz !== rate; remember(d); d.rate = { hz: rate, error: '' }; remember(d); return { changed, message: '演示：回报率读回确认', device: structuredClone(d) } },
  }
}
