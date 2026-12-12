import { test, expect } from 'bun:test'
import { computed, nextTick } from 'vue'
import { createWorkspace } from '../src/workspace'
import { createSettingsDraft } from '../src/drafts'
import { isSnapshot } from '../src/api'
import { device, snapshot } from './fixtures'

function workspace() {
  const reject = async (): Promise<never> => { throw new Error('不应写入设备') }
  return createWorkspace({ scan: async () => snapshot(), setDPI: reject, setRate: reject })
}

test('休眠和重连期间保留未提交的参数，后台更新电量', async () => {
  const w = workspace()
  const draft = createSettingsDraft(computed(w.selected))
  await w.scan()
  await nextTick()
  draft.choosePreset(1600)
  draft.rateValue.value = 500
  draft.editRate()
  w.background(snapshot([]), true)
  await nextTick()
  expect(w.state.stale).toBe(true)
  expect(draft.dpiX.value).toBe('1600')
  const asleep = device()
  asleep.status = 'unavailable'
  asleep.dpi.x = asleep.dpi.y = asleep.rate.hz = asleep.battery.percent = null
  w.background(snapshot([asleep]), true)
  await nextTick()
  const awake = device()
  awake.battery.percent = 72
  w.background(snapshot([awake]), true)
  await nextTick()
  expect(w.selected()?.battery.percent).toBe(72)
  expect(w.state.stale).toBe(false)
  expect(draft.dpiX.value).toBe('1600')
  expect(draft.rateValue.value).toBe(500)
  expect(draft.hasChanges.value).toBe(true)
})

test('接收器唤醒后采用已确认的完整标识，不跳转到其他设备', async () => {
  const w = workspace()
  const receiver = device('r')
  receiver.status = 'identified'
  w.background(snapshot([receiver]), false)
  const awake = { ...snapshot([device('other'), device('r#slot=1')]), resolved: { from: 'r', to: 'r#slot=1' } }
  expect(isSnapshot(awake)).toBe(true)
  expect(isSnapshot({ ...awake, resolved: { from: 3 } })).toBe(false)
  w.background(awake, false)
  expect(w.selected()?.id).toBe('r#slot=1')
  w.background(snapshot([device('other')]), false)
  expect(w.selected()).toBeNull()
  w.background(awake, false)
  expect(w.selected()?.id).toBe('r#slot=1')
  w.select('other')
  w.background(awake, false)
  expect(w.selected()?.id).toBe('other')
})

test('枚举失败后可自动恢复，手动扫描和关闭优先', async () => {
  const w = workspace()
  const scan = w.scan()
  w.background(snapshot([device('old')]), false)
  await scan
  expect(w.selected()?.id).toBe('usb:one')
  w.background(null, false, '读取超时')
  expect(w.state.stale).toBe(true)
  w.background(snapshot(), false)
  expect(w.state.stale).toBe(false)
  expect(w.state.error).toBe('')
  w.dispose()
  w.background(snapshot([]), false)
  expect(w.selected()?.id).toBe('usb:one')
})
