import { test, expect } from 'bun:test'
import { isKeyboardState, keys, cap, fnValue, macroIssue, bindingName, fromCode, different } from '../src/keyboard'
import { NativeMouseAPI } from '../src/api'
import type { KeyboardState } from '../src/keyboard'

function initial(): KeyboardState {
  const mapping = Array(126).fill(0)
  for (const k of keys) mapping[k.slot] = k.value
  return {
    active: 3,
    revision: 'a'.repeat(64),
    keys: mapping,
    macros: [],
    macroLocked: false,
    colors: Array(126).fill(0xffffff),
    profiles: [5, 8, 3].map((effect) => ({
      light: { on: true, effect, brightness: 4, speed: 2, direction: 0, random: false, rgb: [255, 0, 0] },
      rate: 4000,
    })),
  }
}

test('MX 8.3 ANSI 键位与固定功能键', () => {
  expect(keys.length).toBe(84)
  expect(new Set(keys.map((k) => k.slot)).size).toBe(84)
  expect(new Set(keys.map((k) => k.code)).size).toBe(84)
  expect(cap(104).value).toBe(fnValue)
  expect(cap(12).value).toBe(0x200004)
  expect(cap(118).name).toBe('Backspace')
  expect(cap(59).name).toBe('Space')
  expect(bindingName(0x200304)).toBe('Ctrl + Shift + A')
  expect(bindingName(0x700100)).toBe('宏 2')
  expect(bindingName(0x200100)).toBe('左 Ctrl')
  const state = initial()
  expect(different(state).length).toBe(0)
  state.keys[3] = fnValue
  expect(different(state).map((k) => k.name)).toEqual(['Caps'])
})

test('录制处理物理键名和成对动作，拒绝超限宏', () => {
  expect(fromCode('KeyA')).toBe(4)
  expect(fromCode('Digit0')).toBe(39)
  expect(fromCode('ControlLeft')).toBe(224)
  expect(fromCode('F5')).toBe(62)
  expect(fromCode('Process')).toBeUndefined()
  const down = { key: 4, down: true, delay: 30 }
  const up = { ...down, down: false }
  expect(macroIssue([down, up])).toBe('')
  for (const steps of [
    [],
    [up],
    [down],
    [down, down],
    [{ ...down, key: 0 }, up],
    [{ ...down, delay: 0 }, up],
    Array(49).fill([down, up]).flat(),
  ]) {
    expect(macroIssue(steps)).toBeTruthy()
  }
})

test('检查三组回包及无线速度，拒绝缺失键位或不合法的宏', () => {
  const s = initial()
  expect(isKeyboardState(s)).toBe(true)
  expect(isKeyboardState({ ...s, active: 4 })).toBe(false)
  expect(isKeyboardState({ ...s, colors: [] })).toBe(false)
  expect(isKeyboardState({ ...s, keys: [0] })).toBe(false)
  expect(isKeyboardState({ ...s, macros: [[{}]] })).toBe(false)
  s.profiles[2]!.rate = 8000
  expect(isKeyboardState(s)).toBe(false)
})

test('管理只使用独立的键盘请求，异常回包无法显示成功', async () => {
  const events = new EventTarget()
  let result: unknown = initial()
  const api = new NativeMouseAPI({
    events,
    submit: async (req) => {
      expect(req).toMatchObject({ action: 'keyboard', deviceId: 'test-kbd', keyboard: { op: 'read' } })
      events.dispatchEvent(new CustomEvent('mouse:response', { detail: { id: req.id, result } }))
      return true
    },
  })
  expect((await api.keyboard('test-kbd', { op: 'read' })).active).toBe(3)
  result = true
  await expect(api.keyboard('test-kbd', { op: 'read' })).rejects.toThrow('无法确认')
  api.dispose()
})
