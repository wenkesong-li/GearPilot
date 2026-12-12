import { expect, test } from 'bun:test'
import { device, snapshot } from './fixtures'
import { currentValues, describe, restoreStatus } from '../src/profiles'
import { createWorkspace } from '../src/workspace'
import { defaults, mouseTheme } from '../src/theme'

test('只恢复已记录参数，并检查双轴与回报率能力', () => {
  const d = device()
  expect(restoreStatus(d, currentValues(d))).toBe('当前使用')
  const profile = { x: 1200, y: 1000, rate: 0 }
  expect(describe(profile)).toBe('X 1200 / Y 1000 DPI')
  expect(restoreStatus(d, profile)).toBe('')
  d.capabilities.separateAxes = false
  expect(restoreStatus(d, profile)).toBe('DPI 不可恢复')
  expect(restoreStatus(d, { x: 0, y: 0, rate: 600 })).toBe('回报率不可恢复')
  d.dpi.error = '读取失败'
  expect(currentValues(d)).toEqual({ x: 0, y: 0, rate: 1000 })
})

test('历史配置不得跨设备写入，恢复后更新工作区', async () => {
  const a = device('a'), b = device('b')
  let writes = 0
  const unexpected = async (): Promise<never> => { throw Error('unexpected') }
  const w = createWorkspace({
    scan: async () => snapshot([a,b]), setDPI: unexpected, setRate: unexpected,
    restoreProfile: async (id, v) => {
      writes++
      const d = device(id)
      d.dpi = { x: v.x, y: v.y, error: '' }
      d.rate.hz = v.rate
      return { device: d, changed: true, message: '已恢复' }
    },
  })
  await w.scan()
  const p = { x: 1600, y: 1500, rate: 500 }
  expect(await w.restore('b', p)).toBe(false)
  expect(writes).toBe(0)
  expect(await w.restore('a', p)).toBe(true)
  expect(currentValues(w.selected()!)).toEqual(p)
  expect(writes).toBe(1)
})

test('明暗主题、强调色和面板样式独立切换', () => {
  const light = mouseTheme(defaults, false)
  const dark = mouseTheme(defaults, true)
  const soft = mouseTheme({ ...defaults, style: 'soft', accent: 'orange' }, true)
  expect(light.colors.ink).not.toBe(dark.colors.ink)
  expect(soft.colors.accent).not.toBe(dark.colors.accent)
  expect(soft.colors.radius).not.toBe(dark.colors.radius)
})
