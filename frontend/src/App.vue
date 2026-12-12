<script setup lang="ts">
import ProfileHistory from './components/ProfileHistory.vue'
import BrandIcon from './components/BrandIcon.vue'
import DesktopSettings from './components/DesktopSettings.vue'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { darkTheme, useOsTheme, zhCN, NButton, NCard, NConfigProvider, NGlobalStyle, NIcon, NInput, NModal, NPagination, NRadioButton, NRadioGroup, NSwitch, NTag, NText } from 'naive-ui'
import { AlertCircle, Clipboard, Check, ExternalLink, FileText, Adjustments, Activity, InfoCircle, Mouse, Refresh } from '@vicons/tabler'
import type { MouseAPI, ProfileValues, Appearance } from './types'
import { vendorNames } from './types'
import { createWorkspace } from './workspace'
import { createSettingsDraft } from './drafts'
import { batteryDisplay, formatDPIRanges, inDPIRanges, shortName, statusLabel, timeLabel, validateDPIInput, validateRateInput } from './model'
import { deviceReport, paginateText } from './display'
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
const devices = computed(() => state.snapshot?.devices ?? [])
const battery = computed(() => selected.value ? batteryDisplay(selected.value.battery) : null)
const autoRefresh = ref(true)
const historyOpen = ref(false)
const { dpiX, dpiY, linked, dpiDirty, rateValue, rateDirty, hasChanges: draftsPending, resetDPI, resetRate, editDPI, editRate, choosePreset } = createSettingsDraft(selected)
const busy = computed(() => state.busy !== '')
const noWrite = computed(() => busy.value || state.stale || selected.value?.status !== 'online')
const dpiValidation = computed(() => selected.value ? validateDPIInput(selected.value, dpiX.value, dpiY.value, linked.value) : { value: null, error: '' })
const rateValidation = computed(() => selected.value ? validateRateInput(selected.value, rateValue.value) : { value: null, error: '' })
const dpiSame = computed(() => dpiValidation.value.value?.x === selected.value?.dpi.x && dpiValidation.value.value?.y === selected.value?.dpi.y)
const rateSame = computed(() => rateValidation.value.value !== null && rateValidation.value.value === selected.value?.rate.hz)
const dpiBlocked = computed(() => {
  const c = selected.value?.capabilities
  return !c ? '' : c.dpiReadOnly || c.dpiRanges.length === 0 ? c.dpiReason || '当前设备未提供 DPI 设置。' : ''
})
const rateBlocked = computed(() => {
  const c = selected.value?.capabilities
  return !c ? '' : c.rateReadOnly || c.pollRates.length === 0 ? c.rateReason || '当前设备未提供回报率设置。' : ''
})
const presets = computed(() => [400, 800, 1600, 3200].filter(v => selected.value && inDPIRanges(v, selected.value.capabilities.dpiRanges)))
const updatedAt = computed(() => timeLabel(selected.value ? state.deviceUpdatedAt[selected.value.id] || state.snapshot?.scannedAt : state.snapshot?.scannedAt))
async function applyDPI(): Promise<void> {
  const value = dpiValidation.value.value
  if (!value || noWrite.value || dpiSame.value) return
  if (await workspace.applyDPI(value.x, value.y)) resetDPI()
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

function chooseDevice(id: string): void { workspace.select(id) }

const viewerSupport = ref(false), viewerDiagnostic = ref(false), supportBusy = ref(false), supportNotice = ref(''), supportFailure = ref(false)
let viewerSession = 0
const viewerOpen = ref(false), viewerTitle = ref(''), viewerPages = ref<string[]>(['']), viewerPage = ref(1)
function showText(title: string, text: string, support = false): void {
  viewerSession++
  viewerSupport.value = support
  viewerDiagnostic.value = false
  supportNotice.value = ''
  supportFailure.value = false
  viewerTitle.value = title
  viewerPages.value = paginateText(text || '未提供', 26, support ? 5 : 7)
  viewerPage.value = 1
  viewerOpen.value = true
}
function showDeviceDetails(): void { if (selected.value) showText('设备详情', deviceReport(selected.value, updatedAt.value), true) }
const dpiIssue = computed(() => dpiDirty.value && dpiValidation.value.error || dpiBlocked.value || selected.value?.dpi.error || '')
const rateIssue = computed(() => rateDirty.value && rateValidation.value.error || rateBlocked.value || selected.value?.rate.error || '')
const batteryIssue = computed(() => selected.value?.battery.error || selected.value?.capabilities.batteryReason || '')
const feedback = computed(() => state.error || state.notice)
function showFeedback(): void { showText(state.error ? '完整错误信息' : '操作结果', feedback.value + (state.stale ? '\n\n保留的是上次读数，请先刷新再设置。' : ''), !!state.error) }
function showDPIRanges(): void { if (selected.value) showText('DPI 范围', formatDPIRanges(selected.value.capabilities.dpiRanges) + (!linked.value ? '\nY 轴提交时按设备报告单独校验' : '')) }
function reportText(report: import('./types').DiagnosticReport): string {
  return (report.saveError ? '日志保存失败：' + report.saveError + '\n仍可复制本次内存日志。\n\n' : '') + report.text + '\n\n日志位置：' + report.location
}
async function showDiagnostics(): Promise<void> {
  showText('诊断日志', '正在读取本地日志…', true)
  viewerDiagnostic.value = true
  const session = viewerSession
  supportBusy.value = true
  try {
    const report = await props.api.diagnostics()
    if (session === viewerSession) viewerPages.value = paginateText(reportText(report), 26, 5)
  } catch (error) {
    if (session === viewerSession) viewerPages.value = paginateText(String(error instanceof Error ? error.message : error), 26, 5)
  } finally { supportBusy.value = false }
}
async function supportAction(action: 'copy' | 'issue'): Promise<void> {
  if (supportBusy.value) return
  supportBusy.value = true
  const session = viewerSession
  try {
    if (action === 'copy') {
      const report = await props.api.copyDiagnostics()
      if (session !== viewerSession) return
      if (report.saveError) {
        showText('诊断日志', reportText(report), true)
        viewerDiagnostic.value = true
        supportNotice.value = '已复制内存日志，但本地保存失败；完整原因见上方。'
        supportFailure.value = true
        return
      }
      if (viewerDiagnostic.value) { viewerPages.value = paginateText(reportText(report), 26, 5); viewerPage.value = 1 }
      supportNotice.value = '已复制。请在 Issue 的「诊断日志」栏粘贴，发送前检查内容。'
    } else {
      await props.api.openIssue()
      if (session !== viewerSession) return
      supportNotice.value = '已请求浏览器打开反馈页，请粘贴日志并填写复现步骤。'
    }
    supportFailure.value = false
  } catch (error) {
    if (session !== viewerSession) return
    showText('反馈操作失败', String(error instanceof Error ? error.message : error), true)
    supportNotice.value = '操作未完成，可查看完整原因后重试。'
    supportFailure.value = true
  } finally { supportBusy.value = false }
}
const quietStatus = computed(() => {
  if (busy.value) return state.busy === 'scan' ? '正在读取设备…' : '正在设置并读回确认…'
  if (autoRefresh.value && draftsPending.value) return '存在未提交输入，自动刷新已暂停'
  if (state.stale) return '读数待刷新'
  return state.snapshot ? updatedAt.value + ' 已更新' + (autoRefresh.value ? ' · 每 30 秒自动刷新' : '') : '等待设备'
})
function refresh() {
  if (autoRefresh.value && !historyOpen.value && !draftsPending.value) void workspace.scan()
}
watch(() => state.selectedId, id => {
  if (id) void props.api.shell?.('monitor', undefined, id).catch(error => { state.error = String(error) })
})
let refreshTimer: ReturnType<typeof setInterval> | undefined
onMounted(() => {
  void workspace.scan()
  window.addEventListener('mouse:refresh', refresh)
  if (props.mode === 'demo') refreshTimer = setInterval(refresh, 30_000)
})
onBeforeUnmount(() => { window.removeEventListener('mouse:refresh', refresh); clearInterval(refreshTimer); workspace.dispose() })
</script>

<template>
  <NConfigProvider :theme="dark ? darkTheme : null" :theme-overrides="skin.overrides" :locale="zhCN" class="app-provider">
    <NGlobalStyle/>
    <main class="app-frame" :aria-busy="busy" :data-selected-id="state.selectedId" :data-state="selected ? 'ready' : busy ? 'loading' : mode === 'unavailable' ? 'unavailable' : 'empty'">
      <aside class="rail">
        <div class="brand"><img src="./assets/icon.png" width="26" height="26" alt=""><strong>Mouse Control</strong></div>
        <div class="rail-title">我的设备 <span>{{ devices.length }}</span></div>
        <nav aria-label="选择鼠标">
          <button v-for="d in devices" :key="d.id" class="device-link" :aria-pressed="state.selectedId === d.id"
            :title="d.name + ' · ' + d.connection" @click="chooseDevice(d.id)">
            <BrandIcon :vendor="d.vendor"/>
            <span class="device-copy"><strong class="ellipsis">{{ shortName(d) }}</strong>
              <small>{{ vendorNames[d.vendor] }} · {{ state.stale ? '待读取' : statusLabel(d) }}</small>
            </span>
          </button>
          <span v-if="!devices.length" class="rail-hint">{{ busy ? '正在查找…' : '暂无设备' }}</span>
        </nav>
        <div class="rail-footer">
          <NButton text :disabled="mode === 'unavailable' || supportBusy" @click="showDiagnostics"><template #icon><NIcon :component="FileText" :size="17"/></template>诊断日志</NButton>
          <DesktopSettings @appearance="appearance = $event" :api="api" :mode="mode" :devices="devices" @refresh="autoRefresh = $event" @error="state.error = $event"/>
        </div>
      </aside>
      <header class="toolbar">
        <NIcon :component="Mouse" :size="17"/> 设备 <span class="slash">/</span>
        <strong>{{ selected ? vendorNames[selected.vendor] : '概览' }}</strong>
        <NTag v-if="mode === 'demo'" size="small">演示</NTag>
        <div class="toolbar-spacer"/>
        <ProfileHistory v-if="selected" v-model:open="historyOpen" :api="api" :device="selected" :busy="busy"
          :stale="state.stale" :dirty="draftsPending" :restore="restoreProfile"/>
        <NButton text :disabled="!selected" @click="showDeviceDetails"><template #icon><NIcon :component="InfoCircle" :size="16"/></template>设备详情</NButton>
        <NButton text :loading="state.busy === 'scan'" :disabled="busy || mode === 'unavailable'" @click="workspace.scan"><template #icon><NIcon :component="Refresh" :size="16"/></template>刷新</NButton>
      </header>
      <NCard v-if="selected" class="device-summary" content-class="summary-content" content-style="padding: var(--summary-padding)" size="small" :bordered="false">
        <div class="summary-identity"><div class="device-emblem"><BrandIcon :vendor="selected.vendor"/></div><div class="identity-copy">
          <h1 :title="selected.name">{{ shortName(selected) }}</h1>
          <div class="summary-meta"><NTag size="small" :type="selected.status === 'online' && !state.stale ? 'success' : 'warning'" :bordered="false">{{ state.stale ? '待读取' : statusLabel(selected) }}</NTag><NText depth="3" class="connection-label">{{ vendorNames[selected.vendor] }} · {{ selected.connection }}</NText></div>
        </div></div>
        <div class="summary-battery">
          <div class="battery-heading"><NText depth="3" class="secondary-text">剩余电量</NText><NText class="battery-value">{{ selected.capabilities.battery && battery?.hasValue ? battery.value : '未知' }}<span v-if="selected.capabilities.battery && battery?.hasValue">{{ battery.unit }}</span></NText></div>
          <div v-if="selected.battery.percent !== null" class="meter" :class="{ low: battery?.low, charging: selected.battery.charging }" aria-hidden="true"><div :style="{ width: selected.battery.percent + '%' }"/></div>
          <NButton v-if="batteryIssue" text type="warning" size="tiny" class="single-line-button" @click="showText('电量信息', batteryIssue, true)"><span class="ellipsis">{{ batteryIssue }}</span><template #icon><NIcon :component="AlertCircle"/></template></NButton>
          <NText v-else depth="3" class="secondary-text ellipsis">{{ battery?.detail || '设备未提供电量信息' }}</NText>
        </div>
      </NCard>
      <NCard v-else class="device-summary no-device-summary" content-class="summary-content" content-style="padding: var(--summary-padding)" size="small" :bordered="false" role="status"><NIcon :component="Mouse" :size="28"/><NText>{{ busy ? '正在查找鼠标…' : state.selectedId ? '所选鼠标已断开，设备选择已保留' : '未发现可用鼠标' }}</NText></NCard>

      <div v-if="selected" class="settings-grid">
        <NCard class="control-panel" content-class="control-panel-content" content-style="padding: var(--control-padding)" size="small" :bordered="false">
          <div class="panel-heading"><div class="panel-title"><h2><NIcon :component="Adjustments"/>灵敏度</h2><NText depth="3" class="secondary-text">控制指针移动速度</NText></div><div class="reading"><span class="sr-only">当前</span><NText class="readout" :class="{ 'split-readout': selected.dpi.y !== null && selected.dpi.y !== selected.dpi.x }">{{ selected.dpi.error ? '—' : selected.dpi.x?.toLocaleString('zh-CN') ?? '—' }}<span v-if="!selected.dpi.error && selected.dpi.y !== null && selected.dpi.y !== selected.dpi.x"> / {{ selected.dpi.y.toLocaleString('zh-CN') }}</span></NText><NText depth="3" class="secondary-text">DPI</NText></div></div>
          <form class="control-form" @submit.prevent="applyDPI">
            <div class="form-content">
              <div class="field-heading"><label for="dpi-x">目标 DPI</label><div v-if="selected.capabilities.separateAxes" class="axis-control"><NText class="secondary-text">双轴同步</NText><NSwitch :value="linked" size="small" :disabled="noWrite || !!dpiBlocked" aria-label="双轴同步" @update:value="updateLinked"/></div></div>
              <div class="dpi-fields">
                <NInput :value="dpiX" :disabled="noWrite || !!dpiBlocked" :maxlength="5" :status="dpiDirty && dpiValidation.error ? 'error' : undefined" :input-props="{ id: 'dpi-x', inputmode: 'numeric', 'aria-label': linked ? '目标 DPI' : 'X 轴 DPI', 'aria-describedby': 'dpi-range' }" placeholder="输入 DPI" @update:value="updateX"><template v-if="!linked" #prefix>X</template></NInput>
                <NInput v-if="!linked" :value="dpiY" :disabled="noWrite || !!dpiBlocked" :maxlength="5" :status="dpiDirty && dpiValidation.error ? 'error' : undefined" :input-props="{ id: 'dpi-y', inputmode: 'numeric', 'aria-label': 'Y 轴 DPI', 'aria-describedby': 'dpi-range' }" placeholder="Y 轴 DPI" @update:value="updateY"><template #prefix>Y</template></NInput>
              </div>
              <div class="preset-row" aria-label="常用 DPI"><NButton v-for="preset in presets" :key="preset" size="tiny" :type="dpiX === String(preset) ? 'primary' : 'default'" :secondary="dpiX === String(preset)" :disabled="noWrite || !!dpiBlocked" @click="choosePreset(preset)">{{ preset }}</NButton></div>
              <div class="range-row"><NText id="dpi-range" depth="3" class="secondary-text ellipsis">{{ selected.capabilities.dpiRanges.length ? formatDPIRanges(selected.capabilities.dpiRanges) : '未提供 DPI 范围' }}{{ !linked ? ' · Y 轴单独校验' : '' }}</NText><NButton v-if="selected.capabilities.dpiRanges.length" text size="tiny" aria-label="查看完整 DPI 范围" @click="showDPIRanges"><NIcon :component="InfoCircle" :size="15"/></NButton></div>
            </div>
            <div class="panel-footer"><NButton v-if="dpiIssue" text type="warning" size="tiny" class="single-line-button" @click="showText('DPI 状态', dpiIssue, true)"><span class="ellipsis">{{ dpiIssue }}</span><template #icon><NIcon :component="AlertCircle"/></template></NButton><NText v-else depth="3" class="secondary-text">{{ dpiSame ? '已是当前值' : '设置后读回确认' }}</NText><NButton attr-type="submit" type="primary" size="small" :loading="state.busy === 'dpi'" :disabled="noWrite || !dpiValidation.value || dpiSame">应用 DPI</NButton></div>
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
            <div class="panel-footer"><NButton v-if="rateIssue" text type="warning" size="tiny" class="single-line-button" @click="showText('回报率状态', rateIssue, true)"><span class="ellipsis">{{ rateIssue }}</span><template #icon><NIcon :component="AlertCircle"/></template></NButton><NText v-else depth="3" class="secondary-text">{{ rateSame ? '已是当前值' : '设置后读回确认' }}</NText><NButton attr-type="submit" type="primary" size="small" :loading="state.busy === 'rate'" :disabled="noWrite || rateValidation.value === null || rateSame">应用回报率</NButton></div>
          </form>
        </NCard>
      </div>
      <NCard v-else class="empty-panel" content-class="empty-panel-content" content-style="padding: 16px" size="small" :bordered="false" role="status">
        <NIcon :component="mode === 'unavailable' ? AlertCircle : Mouse" :size="32"/>
        <h2>{{ mode === 'unavailable' ? '请运行 Windows 桌面程序' : state.selectedId ? '等待原来的鼠标重新连接' : busy ? '正在检查设备连接' : '连接鼠标后刷新' }}</h2>
        <NText depth="3">{{ mode === 'unavailable' ? '此页面没有连接本机服务。' : state.selectedId ? '也可从顶部明确选择另一只鼠标。' : '支持可访问的 USB、无线接收器与蓝牙鼠标。' }}</NText>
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
    <NModal v-model:show="viewerOpen" preset="card" size="small" :title="viewerTitle" :bordered="false" class="text-viewer" :mask-closable="true" :segmented="{ content: true, footer: 'soft' }">
      <div class="document-page" :class="{ 'support-document': viewerSupport }">{{ viewerPages[viewerPage - 1] }}</div>
      <template #footer><div class="viewer-footer-stack">
        <div v-if="viewerSupport" class="support-actions"><NButton type="primary" size="small" :loading="supportBusy" :disabled="mode === 'unavailable'" @click="supportAction('copy')"><template #icon><NIcon :component="Clipboard"/></template>复制诊断日志</NButton><NButton size="small" :disabled="supportBusy || mode === 'unavailable'" @click="supportAction('issue')"><template #icon><NIcon :component="ExternalLink"/></template>提交 Issue</NButton></div>
        <NText v-if="viewerSupport" :type="supportFailure ? 'warning' : undefined" depth="3" class="support-hint secondary-text" aria-live="polite">{{ supportNotice || '提交 Issue 前，请复制诊断日志并粘贴到反馈页面；发送前检查内容。' }}</NText>
        <div class="viewer-footer"><NText depth="3" class="secondary-text">原文完整保留，可逐页查看</NText><NPagination v-model:page="viewerPage" :page-count="viewerPages.length" simple size="small" aria-label="详情内容分页"/></div></div></template>
    </NModal>
  </NConfigProvider>
</template>
