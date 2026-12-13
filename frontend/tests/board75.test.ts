import { test, expect } from 'bun:test'
import { boards, isBoardDevice, sourceKeys, type Board } from '../src/board75'
import { NativeMouseAPI } from '../src/api'

test('键盘型号与连接标识需同时匹配，黑爵保留的 Fn 组合无法选中', () => {
  for (const board of Object.keys(boards) as Board[]) {
    const device = { ...boards[board], board, kind: 'keyboard' as const }
    expect(isBoardDevice(device)).toBe(true)
    expect(isBoardDevice({ ...device, kind: 'mouse' })).toBe(false)
    expect(isBoardDevice({ ...device, pid: 0 })).toBe(false)
    expect(isBoardDevice({ ...device, vendor: 'generic' })).toBe(false)
  }
  expect(sourceKeys('ak820', true).some((k) => [41, 49, 42, 74].includes(k.code))).toBe(false)
  expect(sourceKeys('ak820', false).some((k) => k.code === 42)).toBe(true)
  expect(sourceKeys('f75', false).some((k) => k.code === 74)).toBe(false)
})

test('预览与确认的回复必须匹配，区分已发送和读回核对', async () => {
  const events = new EventTarget()
  const revision = 'b'.repeat(64)
  const draft = { model: 'ak820', op: 'bind', key: 4, target: 5, fn: true } as const
  let result = { applied: false, verified: false, revision, message: '预览' }
  const api = new NativeMouseAPI({
    events,
    submit: async (request) => {
      expect(request.action).toBe('onboard')
      events.dispatchEvent(new CustomEvent('mouse:response', { detail: { id: request.id, result } }))
      return true
    },
  })
  expect((await api.onboard('demo', draft)).applied).toBe(false)
  await expect(api.onboard('demo', { ...draft, revision })).rejects.toThrow()
  result = { ...result, applied: true, message: '已发送' }
  expect((await api.onboard('demo', { ...draft, revision })).verified).toBe(false)
  await expect(api.onboard('demo', { ...draft, revision: 'a'.repeat(64) })).rejects.toThrow()
  api.dispose()
})
