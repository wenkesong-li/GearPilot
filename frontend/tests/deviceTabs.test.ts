import { expect, test } from 'bun:test'
import { computed, nextTick } from 'vue'
import { useDeviceTabs } from '../src/deviceTabs'
import { createWorkspace } from '../src/workspace'
import { device, snapshot } from './fixtures'

const mouse = device('one')
const other = { ...device('two'), kind: 'mouse' as const }
const keyboard = { ...device('keys'), kind: 'keyboard' as const, vendor: 'cherry' as const }

function setup() {
  const reject = async (): Promise<never> => { throw Error('不应写入设备') }
  const w = createWorkspace({ scan: async () => snapshot(), setDPI: reject, setRate: reject })
  w.background(snapshot([mouse, keyboard, other]), false)
  const tabs = useDeviceTabs(computed(() => w.state.snapshot?.devices ?? []), computed(w.selected), w.select)
  return { ...tabs, w, ids: () => tabs.visibleDevices.value.map(d => d.id) }
}

test('默认展示全部，鼠标标签兼容未标注类型的旧设备，切换时记住各类选择', async () => {
  const { w, activeTab, ids, selectTab } = setup()
  expect(activeTab.value).toBe('all')
  expect(ids()).toEqual(['one', 'keys', 'two'])
  w.select('two')
  await nextTick()
  selectTab('mouse')
  expect(ids()).toEqual(['one', 'two'])
  expect(w.state.selectedId).toBe('two')
  selectTab('keyboard')
  expect(ids()).toEqual(['keys'])
  expect(w.state.selectedId).toBe('keys')
  await nextTick()
  selectTab('all')
  expect(w.state.selectedId).toBe('keys')
  selectTab('mouse')
  expect(w.state.selectedId).toBe('two')
})

test('标签数量跟随刷新，设备断开时保留选择，重新连接后显示原设备', () => {
  const { w, activeTab, groups, ids, selectTab } = setup()
  selectTab('keyboard')
  w.background(snapshot([mouse]), false)
  expect(ids()).toEqual([])
  expect(groups.value.all.length).toBe(1)
  expect(w.state.selectedId).toBe('keys')
  expect(w.selected()).toBeNull()
  w.background(snapshot([other, keyboard]), false)
  expect(activeTab.value).toBe('keyboard')
  expect(ids()).toEqual(['keys'])
  expect(w.selected()?.id).toBe('keys')
})

test('空分类不劫持选择，主动切换到新分类优先选择在线设备', () => {
  const { w, activeTab, selectTab } = setup()
  w.background(snapshot([mouse]), false)
  selectTab('keyboard')
  expect(activeTab.value).toBe('all')
  expect(w.selected()?.id).toBe('one')
  w.background(snapshot([mouse, { ...keyboard, id: 'asleep', status: 'unavailable' }, keyboard]), false)
  selectTab('keyboard')
  expect(w.selected()?.id).toBe('keys')
})
