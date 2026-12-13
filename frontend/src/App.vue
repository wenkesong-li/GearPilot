<script setup lang="ts">
import ProfileHistory from './components/ProfileHistory.vue'
import KeyboardPanel from './components/KeyboardPanel.vue'
import BrandIcon from './components/BrandIcon.vue'
import DesktopSettings from './components/DesktopSettings.vue'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { darkTheme, useOsTheme, zhCN, NButton, NCard, NCheckbox, NConfigProvider, NGlobalStyle, NIcon, NInput, NModal, NPagination, NRadioButton, NRadioGroup, NSwitch, NTag, NText } from 'naive-ui'
import { AlertCircle, ChevronDown, Check, Link, Adjustments, Activity, InfoCircle, Keyboard, Mouse, Refresh } from '@vicons/tabler'
import type { MouseDevice, MouseAPI, ProfileValues, Appearance } from './types'
import { vendorNames } from './types'
import { isSnapshot } from './api'
import { createWorkspace } from './workspace'
import { useDeviceTabs } from './deviceTabs'
import { createSettingsDraft } from './drafts'
import { batteryDisplay, dpiPresets, formatDPIRanges, shortName, statusLabel, timeLabel, validateDPIInput, validateRateInput } from './model'
import DPIPresets from './components/DPIPresets.vue'
import DeviceDetails from './components/DeviceDetails.vue'
import { paginateText } from './display'
import { mouseTheme, defaults } from './theme'

const appearance = ref<Appearance>({ ...defaults })
const osTheme = typeof window === 'undefined' ? ref('light') : useOsTheme()
const dark = computed(() => appearance.value.theme === 'system' ? osTheme.value === 'dark' : appearance.value.theme === 'dark')
const skin = computed(() => mouseTheme(appearance.value, dark.value))
onMounted(() => {
  watch(skin, value => {
    const root = document.documentElement
    root.style.colorScheme = dark.value ? 'dark' : 'light'
    root.dataset.theme = root.style.colorScheme
    root.dataset.style = appearance.value.style
    for (const [key, color] of Object.entries(value.colors)) root.style.setProperty('--mc-' + key, color)
  }, { immediate: true })
})

const props = defineProps<{ api: MouseAPI; mode: 'native' | 'demo' | 'unavailable' }>()
const workspace = createWorkspace(props.api), state = workspace.state
const selected = computed(() => workspace.selected())
const settings = ref<InstanceType<typeof DesktopSettings>>()
const devices = computed(() => state.snapshot?.devices ?? [])
const battery = computed(() => selected.value ? batteryDisplay(selected.value.battery) : null)
const autoRefresh = ref(true)
const expanded = ref(true)
const tabLabels = { all: '全部', mouse: '鼠标', keyboard: '键盘' }
const { activeTab, groups, visibleDevices, selectTab } = useDeviceTabs(devices, selected, workspace.select)
const currentType = computed(() => selected.value ? selected.value.kind ?? 'mouse' : activeTab.value)
const keyboard = computed(() => currentType.value === 'keyboard')
const deviceList = ref<HTMLElement>()
watch([activeTab, expanded], () => {
  if (expanded.value) deviceList.value?.querySelector('[aria-pressed=true]')?.scrollIntoView({ block: 'nearest' })
}, { flush: 'post' })
function navigateTabs(event: KeyboardEvent) {
  if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(event.key)) return
  const buttons = Array.from((event.currentTarget as HTMLElement).querySelectorAll<HTMLButtonElement>('button:enabled'))
  const index = buttons.indexOf(event.target as HTMLButtonElement)
  if (index < 0) return
  event.preventDefault()
  const next = event.key === 'Home' ? 0 : event.key === 'End' ? buttons.length - 1
    : (index + (event.key === 'ArrowLeft' ? -1 : 1) + buttons.length) % buttons.length
  buttons[next]?.focus()
  buttons[next]?.click()
}
const syncOpen = ref(false)
const peers = ref<string[]>([])
const syncing = computed(() => peers.value.length > 0)
const candidates = computed(() => groups.value.mouse.filter(d => d.id !== state.selectedId))
const deviceLabels = computed(() => {
  const labels = new Map<string, string>()
  for (const d of devices.value) {
    const identical = devices.value.filter(other => other.name === d.name)
    const number = identical.length > 1 ? '#' + (identical.indexOf(d) + 1) + ' ' : ''
    labels.set(d.id, number + shortName(d))
  }
  return labels
})
function label(d: MouseDevice) { return deviceLabels.value.get(d.id) ?? shortName(d) }
const historyOpen = ref(false)
const { dpiX, dpiY, linked, dpiDirty, rateValue, rateDirty, hasChanges: draftsPending, resetDPI, resetRate, editDPI, editRate, choosePreset } = createSettingsDraft(selected)
const busy = computed(() => state.busy !== '')
const noWrite = computed(() => busy.value || state.stale || selected.value?.status !== 'online')
const dpiValidation = computed(() => selected.value ? validateDPIInput(selected.value, dpiX.value, dpiY.value, linked.value) : { value: null, error: '' })
const rateValidation = computed(() => selected.value ? validateRateInput(selected.value, rateValue.value) : { value: null, error: '' })
const dpiSame = computed(() => candidates.value.every(d => !peers.value.includes(d.id) ||
  (d.dpi.x === dpiValidation.value.value?.x && d.dpi.y === dpiValidation.value.value?.y)) &&
  dpiValidation.value.value?.x === selected.value?.dpi.x && dpiValidation.value.value?.y === selected.value?.dpi.y)
const rateSame = computed(() => rateValidation.value.value !== null && rateValidation.value.value === selected.value?.rate.hz)
const dpiBlocked = computed(() => {
  const c = selected.value?.capabilities
  return !c ? '' : c.dpiReadOnly || c.dpiRanges.length === 0 ? c.dpiReason || '当前设备未提供 DPI 设置。' : ''
})
const rateBlocked = computed(() => {
  const c = selected.value?.capabilities
  return !c ? '' : c.rateReadOnly || c.pollRates.length === 0 ? c.rateReason || '当前设备未提供回报率设置。' : ''
})
const modePrompt = ref(false)
const onboard = computed(() => selected.value?.capabilities.controlMode === 'onboard')
async function switchMode() {
  if (noWrite.value || !selected.value?.capabilities.controlMode) return
  const target = onboard.value ? 'host' : 'onboard'
  modePrompt.value = false
  peers.value = []
  await workspace.setMode(target)
  if (!state.error) { resetDPI(); resetRate() }
  else showFeedback()
}
const customDPI = ref<number[] | null>(null)
const presets = computed(() => selected.value ? dpiPresets(selected.value.capabilities, customDPI.value) : [])
const updatedAt = computed(() => timeLabel(selected.value ? state.deviceUpdatedAt[selected.value.id] || state.snapshot?.scannedAt : state.snapshot?.scannedAt))
async function applyDPI(): Promise<void> {
  const value = dpiValidation.value.value
  if (!value || noWrite.value || dpiSame.value) return
  if (await workspace.applyDPI(value.x, value.y, peers.value)) resetDPI()
  else if (syncing.value && state.error) showFeedback()
}
async function applyRate(): Promise<void> {
  const value = rateValidation.value.value
  if (value === null || noWrite.value || rateSame.value) return
  if (await workspace.applyRate(value)) resetRate()
}
async function restoreProfile(id: string, profile: ProfileValues) {
  const ok = await workspace.restore(id, profile)
  if (ok && state.selectedId === id) { resetDPI(); resetRate() }
  if (!ok && state.error) showFeedback()
  return ok
}
function updateX(value: string): void { dpiX.value = value; editDPI() }
function updateY(value: string): void { dpiY.value = value; editDPI() }
function updateLinked(value: boolean): void { linked.value = value; editDPI() }
function updateRate(value: string | number): void { if (typeof value === 'number') { rateValue.value = value; editRate() } }

const viewerOpen = ref(false), viewerTitle = ref(''), viewerPages = ref<string[]>(['']), viewerPage = ref(1)
function showText(title: string, text: string): void {
  viewerTitle.value = title
  viewerPages.value = paginateText(text || '未提供', 26, 7)
  viewerPage.value = 1
  viewerOpen.value = true
}
const detailsOpen = ref(false)
const dpiIssue = computed(() => dpiDirty.value && dpiValidation.value.error || dpiBlocked.value || selected.value?.dpi.error || '')
const rateIssue = computed(() => rateDirty.value && rateValidation.value.error || rateBlocked.value || selected.value?.rate.error || '')
const batteryIssue = computed(() => selected.value?.battery.error || selected.value?.capabilities.batteryReason || '')
const feedback = computed(() => state.error || state.notice)
function showFeedback(): void { showText(state.error ? '完整错误信息' : '操作结果', feedback.value + (state.stale ? '\n\n保留的是上次读数，请先刷新再设置。' : '')) }
function showDPIRanges(): void { if (selected.value) showText('DPI 范围', formatDPIRanges(selected.value.capabilities.dpiRanges) + (!linked.value ? '\nY 轴提交时按设备报告单独校验' : '')) }
const quietStatus = computed(() => {
  if (busy.value) return state.busy === 'scan' ? '正在读取设备…' : '正在设置并读回确认…'
  if (state.stale) return autoRefresh.value ? '读数待刷新 · 将自动重试' : '读数待刷新'
  if (autoRefresh.value && draftsPending.value) return '自动刷新中 · 保留未提交输入'
  if (autoRefresh.value && props.mode === 'native' && state.snapshot &&
    (selected.value?.status !== 'online' || devices.value.some(d => d.status !== 'online' ||
      (d.capabilities.battery && d.battery.percent === null && !d.battery.level)))) return '等待设备响应 · 每 5 秒重试'
  return state.snapshot ? updatedAt.value + ' 已更新' + (autoRefresh.value ? ' · 每 30 秒自动刷新' : '') : '等待设备'
})
function receiveSnapshot(event: Event) {
  if (props.mode !== 'native' || !autoRefresh.value) return
  const detail = (event as CustomEvent<{ result?: unknown; error?: unknown }>).detail
  if (!detail) return
  const protect = draftsPending.value || historyOpen.value || modePrompt.value
  if (typeof detail.error === 'string' && detail.error) workspace.background(null, protect, detail.error)
  else if (isSnapshot(detail.result)) workspace.background(detail.result, protect)
}
function refresh() {
  if (autoRefresh.value && !detailsOpen.value && !syncOpen.value && !historyOpen.value && !modePrompt.value && !draftsPending.value) void workspace.scan()
}
watch(() => state.selectedId, id => {
  peers.value = []
  if (id) void props.api.shell?.('monitor', undefined, id).catch(error => { state.error = String(error) })
})
watch(devices, list => {
  if (syncing.value && [state.selectedId, ...peers.value].some(id => !list.some(d =>
    d.id === id && d.status === 'online' && !d.capabilities.dpiReadOnly && d.capabilities.dpiRanges.length))) {
    peers.value = []
    state.notice = '有设备断开或不可写，已关闭多设备同步。'
  }
})
let refreshTimer: ReturnType<typeof setInterval> | undefined
onMounted(() => {
  void workspace.scan()
  window.addEventListener('mouse:snapshot', receiveSnapshot)
  if (props.mode === 'demo') refreshTimer = setInterval(refresh, 30_000)
})
onBeforeUnmount(() => { window.removeEventListener('mouse:snapshot', receiveSnapshot); clearInterval(refreshTimer); workspace.dispose() })
</script>

<template>
  <NConfigProvider :theme="dark ? darkTheme : null" :theme-overrides="skin.overrides" :locale="zhCN" class="app-provider">
    <NGlobalStyle/>
    <main class="app-frame" :aria-busy="busy" :data-selected-id="state.selectedId" :data-state="selected ? 'ready' : busy ? 'loading' : mode === 'unavailable' ? 'unavailable' : 'empty'">
      <aside class="rail">
        <div class="brand"><img src="./assets/icon.png" width="29" height="29" alt=""><strong>GearPilot</strong></div>
        <button class="rail-title" :aria-expanded="expanded" aria-controls="device-nav" @click="expanded = !expanded">
          我的设备 <span v-if="!expanded">{{ devices.length }}</span><NIcon :component="ChevronDown" :size="16"/>
        </button>
        <nav v-show="expanded" id="device-nav" aria-label="选择设备">
          <div class="device-tabs" role="tablist" aria-label="设备类型" @keydown="navigateTabs">
            <button v-for="(name, tab) in tabLabels" :key="tab" :id="'device-tab-' + tab" role="tab"
              :aria-selected="tab === activeTab" :tabindex="tab === activeTab ? 0 : -1" aria-controls="device-list"
              :disabled="busy || (tab !== 'all' && tab !== activeTab && !groups[tab].length)"
              @click="selectTab(tab)">{{ name }}<span>{{ groups[tab].length }}</span></button>
          </div>
          <div id="device-list" ref="deviceList" role="tabpanel" :aria-labelledby="'device-tab-' + activeTab">
            <button v-for="d in visibleDevices" :key="d.id" class="device-link" :disabled="busy" :aria-pressed="state.selectedId === d.id"
              :title="d.name + ' · ' + d.connection" @click="workspace.select(d.id)">
              <BrandIcon :vendor="d.vendor"/>
              <span class="device-copy"><strong class="ellipsis">{{ label(d) }}</strong>
                <small>{{ d.kind === 'keyboard' ? vendorNames[d.vendor] + '键盘' : vendorNames[d.vendor] }} · {{ state.stale ? '待读取' : d.kind === 'keyboard' && d.battery.percent != null ? d.battery.percent + '%' : statusLabel(d) }}</small>
              </span>
            </button>
            <span v-if="!visibleDevices.length" class="rail-hint">{{ busy ? '正在查找…' : activeTab === 'all' ? '暂无设备' : '暂无' + tabLabels[activeTab] }}</span>
          </div>
        </nav>
        <div class="rail-footer">
          <div v-if="!keyboard" class="sync-entry">
            <NButton text :disabled="busy || !selected" @click="syncOpen = true">
              <template #icon><NIcon :component="Link"/></template>{{ syncing ? '同步 · ' + (peers.length + 1) + ' 台' : '多设备同步' }}
            </NButton>
            <NSwitch v-if="syncing" size="small" aria-label="关闭多设备同步" :disabled="busy" :value="true" @update:value="peers = []"/>
          </div>
          <DesktopSettings ref="settings" :device="selected ?? undefined" :pending="!!draftsPending || busy" @appearance="appearance = $event" @presets="customDPI = $event" :api="api" :mode="mode" :devices="devices" @refresh="autoRefresh = $event" @error="state.error = $event"/>
        </div>
      </aside>
      <header class="toolbar">
        <NIcon :component="keyboard ? Keyboard : Mouse" :size="17"/> {{ currentType === 'all' ? '设备' : tabLabels[currentType] }} <span class="slash">/</span>
        <strong>{{ selected ? vendorNames[selected.vendor] : '概览' }}</strong>
        <NTag v-if="mode === 'demo'" size="small">演示</NTag>
        <div class="toolbar-spacer"/>
        <ProfileHistory v-if="selected && !keyboard" v-model:open="historyOpen" :api="api" :device="selected" :busy="busy"
          :stale="state.stale" :dirty="draftsPending" :restore="restoreProfile"/>
        <NButton text :disabled="!selected" @click="detailsOpen = true"><template #icon><NIcon :component="InfoCircle" :size="16"/></template>设备详情</NButton>
        <NButton text :loading="state.busy === 'scan'" :disabled="busy || mode === 'unavailable'" @click="workspace.scan"><template #icon><NIcon :component="Refresh" :size="16"/></template>刷新</NButton>
      </header>
      <NCard v-if="selected" class="device-summary" content-class="summary-content" content-style="padding: var(--summary-padding)" size="small" :bordered="false">
        <div class="summary-identity"><div class="device-emblem"><BrandIcon :vendor="selected.vendor"/></div><div class="identity-copy">
          <h1 :title="selected.name">{{ label(selected) }}</h1>
          <div class="summary-meta"><NTag size="small" :type="selected.status === 'online' && !state.stale ? 'success' : 'warning'" :bordered="false">{{ state.stale ? '待读取' : statusLabel(selected) }}</NTag><NText depth="3" class="connection-label">{{ vendorNames[selected.vendor] }} · {{ selected.connection }}</NText>
            <NButton v-if="selected.capabilities.controlMode" size="tiny" secondary type="primary" :disabled="noWrite" @click="modePrompt = true">{{ onboard ? '板载模式' : '主机模式' }} · 切换</NButton>
          </div>
        </div></div>
        <div v-if="selected.board && !selected.capabilities.battery" class="summary-battery">
          <NText strong>板载管理</NText>
          <NText depth="3" class="secondary-text">选择下方按键开始编辑</NText>
        </div>
        <div v-else class="summary-battery">
          <div class="battery-heading"><NText depth="3" class="secondary-text">剩余电量</NText><NText class="battery-value">{{ selected.capabilities.battery && battery?.hasValue ? battery.value : '未知' }}<span v-if="selected.capabilities.battery && battery?.hasValue">{{ battery.unit }}</span></NText></div>
          <div v-if="selected.battery.percent !== null" class="meter" :class="{ low: battery?.low, charging: selected.battery.charging }" aria-hidden="true"><div :style="{ width: selected.battery.percent + '%' }"/></div>
          <NButton v-if="batteryIssue" text type="warning" size="tiny" class="single-line-button" @click="showText('电量信息', batteryIssue)"><span class="ellipsis">{{ batteryIssue }}</span><template #icon><NIcon :component="AlertCircle"/></template></NButton>
          <NText v-else depth="3" class="secondary-text ellipsis">{{ battery?.detail || '设备未提供电量信息' }}</NText>
        </div>
      </NCard>
      <NCard v-else class="device-summary no-device-summary" content-class="summary-content" content-style="padding: var(--summary-padding)" size="small" :bordered="false" role="status"><NIcon :component="keyboard ? Keyboard : Mouse" :size="28"/><NText>{{ busy ? '正在查找设备…' : state.selectedId ? '所选设备已断开，设备选择已保留' : '未发现可用设备' }}</NText></NCard>

      <KeyboardPanel v-if="selected && keyboard" :key="selected.id" :api="api" :device="selected" :stale="state.stale" :prefs="settings?.saved"
        @open="settings?.showPage($event)"/>
      <div v-else-if="selected" class="settings-grid">
        <NCard class="control-panel" content-class="control-panel-content" content-style="padding: var(--control-padding)" size="small" :bordered="false">
          <div class="panel-heading"><div class="panel-title"><h2><NIcon :component="Adjustments"/>灵敏度</h2><NText depth="3" class="secondary-text">控制指针移动速度</NText></div><div class="reading"><span class="sr-only">当前</span><NText class="readout" :class="{ 'split-readout': selected.dpi.y !== null && selected.dpi.y !== selected.dpi.x }">{{ selected.dpi.error ? '—' : selected.dpi.x?.toLocaleString('zh-CN') ?? '—' }}<span v-if="!selected.dpi.error && selected.dpi.y !== null && selected.dpi.y !== selected.dpi.x"> / {{ selected.dpi.y.toLocaleString('zh-CN') }}</span></NText><NText depth="3" class="secondary-text">DPI</NText></div></div>
          <form class="control-form" @submit.prevent="applyDPI">
            <div class="form-content">
              <div class="field-heading"><label for="dpi-x">目标 DPI</label><div v-if="selected.capabilities.separateAxes" class="axis-control"><NText class="secondary-text">双轴同步</NText><NSwitch :value="linked" size="small" :disabled="noWrite || !!dpiBlocked" aria-label="双轴同步" @update:value="updateLinked"/></div></div>
              <div class="dpi-fields">
                <NInput :value="dpiX" :disabled="noWrite || !!dpiBlocked" :maxlength="5" :status="dpiDirty && dpiValidation.error ? 'error' : undefined" :input-props="{ id: 'dpi-x', inputmode: 'numeric', 'aria-label': linked ? '目标 DPI' : 'X 轴 DPI', 'aria-describedby': 'dpi-range' }" placeholder="输入 DPI" @update:value="updateX"><template v-if="!linked" #prefix>X</template></NInput>
                <NInput v-if="!linked" :value="dpiY" :disabled="noWrite || !!dpiBlocked" :maxlength="5" :status="dpiDirty && dpiValidation.error ? 'error' : undefined" :input-props="{ id: 'dpi-y', inputmode: 'numeric', 'aria-label': 'Y 轴 DPI', 'aria-describedby': 'dpi-range' }" placeholder="Y 轴 DPI" @update:value="updateY"><template #prefix>Y</template></NInput>
              </div>
              <NButton v-if="onboard && selected.capabilities.dpiReadOnly" size="small" secondary type="primary"
                :disabled="noWrite" @click="modePrompt = true">切换到主机模式</NButton>
              <DPIPresets v-else :key="selected.id" :values="presets" :value="dpiX" :disabled="noWrite || !!dpiBlocked" @choose="choosePreset"/>
              <div class="range-row"><NText id="dpi-range" depth="3" class="secondary-text ellipsis">{{ selected.capabilities.dpiRanges.length ? formatDPIRanges(selected.capabilities.dpiRanges) : '未提供 DPI 范围' }}{{ !linked ? ' · Y 轴单独校验' : '' }}</NText><NButton v-if="selected.capabilities.dpiRanges.length" text size="tiny" aria-label="查看完整 DPI 范围" @click="showDPIRanges"><NIcon :component="InfoCircle" :size="15"/></NButton></div>
            </div>
            <div class="panel-footer"><NButton v-if="dpiIssue" text type="warning" size="tiny" class="single-line-button" @click="showText('DPI 状态', dpiIssue)"><span class="ellipsis">{{ dpiIssue }}</span><template #icon><NIcon :component="AlertCircle"/></template></NButton><NText v-else depth="3" class="secondary-text">{{ dpiSame ? '已是当前值' : selected.capabilities.dpiStages ? (presets.includes(Number(dpiX)) ? '切换已有档位' : '将修改当前档位') : onboard ? '切换已有档位' : selected.vendor === 'vxe' ? '将修改当前档位' : '设置后读回确认' }}</NText><NButton attr-type="submit" type="primary" size="small" :loading="state.busy === 'dpi'" :disabled="noWrite || !dpiValidation.value || dpiSame">{{ syncing ? '同步 ' + (peers.length + 1) + ' 台' : '应用 DPI' }}</NButton></div>
          </form>
        </NCard>
        <NCard class="control-panel" content-class="control-panel-content" content-style="padding: var(--control-padding)" size="small" :bordered="false">
          <div class="panel-heading"><div class="panel-title"><h2><NIcon :component="Activity"/>回报率</h2><NText depth="3" class="secondary-text">向电脑报告的频率</NText></div><div class="reading"><span class="sr-only">当前</span><NText class="readout">{{ selected.rate.error ? '—' : selected.rate.hz?.toLocaleString('zh-CN') ?? '—' }}</NText><NText depth="3" class="secondary-text">Hz</NText></div></div>
          <form class="control-form" @submit.prevent="applyRate">
            <div class="form-content">
              <div class="field-heading"><span>目标回报率</span><NText depth="3" class="secondary-text">Hz</NText></div>
              <NRadioGroup :value="rateValue" :disabled="noWrite || !!rateBlocked" size="small" class="rate-options" :class="{ 'many-rates': selected.capabilities.pollRates.length > 6 }" aria-label="目标回报率" @update:value="updateRate"><NRadioButton v-for="rate in selected.capabilities.pollRates" :key="rate" :value="rate">{{ rate.toLocaleString('zh-CN') }}</NRadioButton></NRadioGroup>
              <NText v-if="!selected.capabilities.pollRates.length" depth="3" class="secondary-text">设备未提供可设置档位</NText>
              <NText depth="3" class="secondary-text rate-note">更高的回报率通常会增加耗电。</NText>
            </div>
            <div class="panel-footer"><NButton v-if="rateIssue" text type="warning" size="tiny" class="single-line-button" @click="showText('回报率状态', rateIssue)"><span class="ellipsis">{{ rateIssue }}</span><template #icon><NIcon :component="AlertCircle"/></template></NButton><NText v-else depth="3" class="secondary-text">{{ rateSame ? '已是当前值' : '设置后读回确认' }}</NText><NButton attr-type="submit" type="primary" size="small" :loading="state.busy === 'rate'" :disabled="noWrite || rateValidation.value === null || rateSame">应用回报率</NButton></div>
          </form>
        </NCard>
      </div>
      <NCard v-else class="empty-panel" content-class="empty-panel-content" content-style="padding: 16px" size="small" :bordered="false" role="status">
        <NIcon :component="mode === 'unavailable' ? AlertCircle : keyboard ? Keyboard : Mouse" :size="32"/>
        <h2>{{ mode === 'unavailable' ? '请运行 Windows 桌面程序' : state.selectedId ? '等待原设备重新连接' : busy ? '正在检查设备连接' : '连接设备后刷新' }}</h2>
        <NText depth="3">{{ mode === 'unavailable' ? '此页面没有连接本机服务。' : state.selectedId ? '也可在左侧选择其他设备。' : '可在「应用设置」中查看支持的键盘和鼠标。' }}</NText>
        <NButton v-if="mode !== 'unavailable'" size="small" :disabled="busy" @click="workspace.scan"><template #icon><NIcon :component="Refresh"/></template>重新查找</NButton>
      </NCard>
      <footer class="status-bar" :role="state.error ? 'alert' : 'status'">
        <NButton v-if="feedback" text size="tiny" :type="state.error ? 'warning' : 'success'" class="feedback-button" :aria-label="state.error ? '查看完整错误信息' : '查看操作结果'" @click="showFeedback"><template #icon><NIcon :component="state.error ? AlertCircle : Check"/></template><span class="ellipsis">{{ feedback }}</span><span class="feedback-more">查看</span></NButton>
        <NText v-else depth="3" class="status-copy secondary-text">{{ quietStatus }}</NText>
        <div v-if="selected && !state.stale && selected.battery.percent !== null" class="bottom-battery">
          <span class="cell"><i :style="{ width: selected.battery.percent + '%' }"/></span>
          {{ selected.battery.charging ? '充电中 · ' : '' }}{{ selected.battery.percent }}%
        </div>
      </footer>
    </main>
    <NModal v-model:show="modePrompt" preset="card" size="small" class="text-viewer" :title="onboard ? '切换到主机模式？' : '切换回板载模式？'" :bordered="false">
      <p v-if="onboard">切换到主机模式后可输入自定义 DPI，板载按键和回报率设置可能暂时不生效。切回板载模式会重新加载鼠标中的配置。</p>
      <p v-else>将恢复鼠标中的板载参数，主机模式下设置的 DPI 可能不再生效。</p>
      <p>只切换当前鼠标的控制模式，不改写板载配置。切换后将清除未提交的输入并关闭多设备同步。</p>
      <template #footer><div class="viewer-footer"><NButton @click="modePrompt = false">取消</NButton><NButton type="primary" :disabled="noWrite" @click="switchMode">确认切换</NButton></div></template>
    </NModal>
    <DeviceDetails v-if="selected" v-model:open="detailsOpen" :device="selected" :updated-at="updatedAt" :stale="state.stale"/>
    <NModal v-model:show="syncOpen" preset="card" size="small" title="多设备 DPI 同步" class="sync-dialog" :bordered="false">
      <strong>当前设备 · {{ selected && label(selected) }}</strong>
      <p class="sync-note">勾选其他鼠标开启同步，点击主界面的应用按钮才会写入。切换当前设备或重启后关闭。历史恢复与回报率仅作用于当前设备。</p>
      <p v-if="noWrite || dpiBlocked">当前鼠标暂不可设置 DPI。</p>
      <p v-else-if="!candidates.length">请连接另一只支持调整 DPI 的鼠标。</p>
      <div v-else class="sync-list">
        <NCheckbox v-for="d in candidates" :key="d.id" :checked="peers.includes(d.id)"
          :disabled="d.status !== 'online' || d.capabilities.dpiReadOnly || !d.capabilities.dpiRanges.length"
          @update:checked="on => peers = on ? [...peers, d.id] : peers.filter(id => id !== d.id)">
          {{ label(d) }} · {{ d.connection }} · {{ d.status !== 'online' ? '离线' : d.capabilities.dpiReadOnly || !d.capabilities.dpiRanges.length ? '只读' : (d.dpi.x ?? '未知') + ' DPI' }}
        </NCheckbox>
      </div>
      <template #footer><div class="sync-entry">
        <NButton size="small" :disabled="!syncing" @click="peers = []">关闭同步</NButton>
        <NButton size="small" type="primary" @click="syncOpen = false">完成</NButton>
      </div></template>
    </NModal>
    <NModal v-model:show="viewerOpen" preset="card" size="small" :title="viewerTitle" :bordered="false" class="text-viewer" :mask-closable="true" :segmented="{ content: true, footer: 'soft' }">
      <div class="document-page">{{ viewerPages[viewerPage - 1] }}</div>
      <template #footer><div class="viewer-footer-stack">
        <div class="viewer-footer"><NText depth="3" class="secondary-text">原文完整保留，可逐页查看</NText><NPagination v-model:page="viewerPage" :page-count="viewerPages.length" simple size="small" aria-label="详情内容分页"/></div></div></template>
    </NModal>
  </NConfigProvider>
</template>
