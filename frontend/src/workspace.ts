import { validateDPIInput } from './model'
import { reactive } from 'vue'
import type { MouseAPI, MouseDevice, Mutation, Snapshot, ProfileValues } from './types'
export interface WorkspaceState {
  snapshot: Snapshot | null
  selectedId: string | null
  busy: '' | 'scan' | 'dpi' | 'rate' | 'restore' | 'mode'
  error: string
  notice: string
  stale: boolean
  deviceUpdatedAt: Record<string, string>
}
export function createWorkspace(api: Pick<MouseAPI, 'scan' | 'setMode' | 'setDPI' | 'setRate' | 'restoreProfile' | 'dispose'>) {
  const state = reactive<WorkspaceState>({ snapshot: null, selectedId: null, busy: '', error: '', notice: '', stale: false, deviceUpdatedAt: {} })
  let generation = 0, closed = false
  const selected = (): MouseDevice | null => state.snapshot?.devices.find(d => d.id === state.selectedId) ?? null
  const errorMessage = (error: unknown): string => error instanceof Error ? error.message : '设备操作未完成，请刷新后重试。'
  function acceptSnapshot(snapshot: Snapshot) {
    state.snapshot = snapshot
    state.stale = false
    state.deviceUpdatedAt = {}
    if (state.selectedId === null && snapshot.devices[0]) state.selectedId = snapshot.devices[0].id
    const resolved = snapshot.resolved
    if (resolved && resolved.from === state.selectedId && !selected()
      && snapshot.devices.some(d => d.id === resolved.to && d.status === 'online')) {
      state.selectedId = resolved.to
    }
  }
  // 定时读取不切换 busy 状态，避免中断键盘输入。手动操作结果始终优先。
  function background(snapshot: Snapshot | null, protectSelection: boolean, error = '') {
    if (closed || state.busy) return
    if (!snapshot) {
      state.stale = state.snapshot !== null
      state.error = error || '设备读取失败，将自动重试。'
      return
    }
    if (protectSelection && selected() && !snapshot.devices.some(d => d.id === state.selectedId)) {
      state.stale = true
      return
    }
    if (state.stale || !state.snapshot) state.error = ''
    acceptSnapshot(snapshot)
  }
  async function scan(mode?: 'host' | 'onboard'): Promise<void> {
    if (closed || state.busy) return
    const current = ++generation
    state.busy = mode ? 'mode' : 'scan'; state.error = ''; state.notice = ''
    try {
      const device = selected()
      let snapshot: Snapshot
      if (mode) {
        if (!api.setMode || !device?.capabilities.controlMode || state.stale) throw new Error('当前无法切换控制模式。')
        snapshot = await api.setMode(device.id, mode)
      } else snapshot = await api.scan()
      if (closed || current !== generation) return
      acceptSnapshot(snapshot)
    } catch (error) {
      if (closed || current !== generation) return
      state.error = errorMessage(error); state.stale = state.snapshot !== null
    } finally { if (!closed && current === generation) state.busy = '' }
  }
  async function mutate(kind: 'dpi' | 'rate' | 'restore', operation: (id: string) => Promise<Mutation>, targets: MouseDevice[] = []): Promise<boolean> {
    const device = selected()
    if (closed || state.busy || !device || device.kind === 'keyboard' || device.status !== 'online' || state.stale) return false
    const current = ++generation
    const batch = targets.length ? targets : [device]
    let completed = 0
    state.busy = kind; state.error = ''; state.notice = ''
    try {
      const messages: string[] = []
      for (const { id, name } of batch) {
        const result = await operation(id)
        if (closed || current !== generation) return false
        if (result.device.id !== id) throw new Error('服务返回的设备身份不匹配，请重新刷新。')
        if (state.snapshot) state.snapshot.devices = state.snapshot.devices.map(d => d.id === id ? result.device : d)
        state.deviceUpdatedAt[id] = new Date().toISOString()
        messages.push(name + '：' + result.message)
        completed++
      }
      state.notice = messages.join('\n')
      return true
    } catch (error) {
      if (!closed && current === generation) {
        const progress = targets.length ? '同步已停止，已完成 ' + completed + '/' + batch.length + ' 项。' : ''
        state.error = progress + batch[completed]!.name + '：' + errorMessage(error)
        state.stale = true
      }
      return false
    } finally { if (!closed && current === generation) state.busy = '' }
  }
  async function applyDPI(x: number, y: number, peers: readonly string[] = []): Promise<boolean> {
    if (!peers.length) return mutate('dpi', id => api.setDPI(id, x, y))
    const source = selected()
    if (!source || source.kind === 'keyboard' || closed || state.busy || state.stale) return false
    const targets: MouseDevice[] = []
    state.notice = ''; state.error = ''
    for (const id of new Set([source.id, ...peers])) {
      const matches = state.snapshot?.devices.filter(item => item.id === id) ?? []
      if (matches.length > 1) { state.error = '同步设备身份重复，请重新连接。'; return false }
      const d = matches[0]
      if (d?.kind === 'keyboard') { state.error = '键盘不参与 DPI 同步。'; return false }
      if (!d) { state.error = '同步设备已断开，请重新选择。'; return false }
      const validation = validateDPIInput(d, String(x), String(y), x === y)
      if (!validation.value || validation.value.y !== y) {
        state.error = d.name + '：' + (validation.error || '不支持独立的 X / Y 轴。')
        return false
      }
      if (d.dpi.x !== x || d.dpi.y !== y) targets.push(d)
    }
    if (!targets.length) return true
    return mutate('dpi', async id => {
      const result = await api.setDPI(id, x, y)
      if (result.device.dpi.x !== x || result.device.dpi.y !== y) throw new Error('DPI 读回值不一致，请刷新。')
      return result
    }, targets)
  }
  return {
    state, selected, background, scan: () => scan(), setMode: (mode: 'host' | 'onboard') => scan(mode),
    select(id: string): void { if (state.snapshot?.devices.some(d => d.id === id)) state.selectedId = id },
    applyDPI,
    applyRate(rate: number): Promise<boolean> { return mutate('rate', id => api.setRate(id, rate)) },
    restore(deviceId: string, values: ProfileValues): Promise<boolean> {
      const restore = api.restoreProfile?.bind(api)
      if (state.selectedId !== deviceId || !restore) return Promise.resolve(false)
      return mutate('restore', id => restore(id, values))
    },
    dispose(): void { closed = true; generation++; api.dispose?.() },
  }
}
