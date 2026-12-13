import { computed, ref, watch, type Ref } from 'vue'
import type { MouseDevice } from './types'

type Kind = NonNullable<MouseDevice['kind']>
type Tab = 'all' | Kind

export function useDeviceTabs(
  devices: Readonly<Ref<MouseDevice[]>>,
  selected: Readonly<Ref<MouseDevice | null>>,
  select: (id: string) => void,
) {
  const activeTab = ref<Tab>('all')
  const groups = computed(() => ({
    all: devices.value,
    mouse: devices.value.filter(d => d.kind !== 'keyboard'),
    keyboard: devices.value.filter(d => d.kind === 'keyboard'),
  }))
  const visibleDevices = computed(() => groups.value[activeTab.value])
  const last: Partial<Record<Kind, string>> = {}
  watch(selected, device => {
    if (device) last[device.kind ?? 'mouse'] = device.id
  }, { immediate: true })

  // 只有用户切换分类才可选择另一台设备。刷新或断开时仍由工作区保留原选择。
  function selectTab(tab: Tab) {
    if (tab === activeTab.value || (tab !== 'all' && !groups.value[tab].length)) return
    activeTab.value = tab
    if (tab === 'all') return
    const list = groups.value[tab]
    if (list.some(d => d.id === selected.value?.id)) return
    const target = list.find(d => d.id === last[tab]) ?? list.find(d => d.status === 'online') ?? list[0]
    if (target) select(target.id)
  }

  return { activeTab, groups, visibleDevices, selectTab }
}
