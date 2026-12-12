<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { NButton, NIcon, NModal, NSwitch, NCheckbox } from 'naive-ui'
import { Settings } from '@vicons/tabler'
import BrandIcon from './BrandIcon.vue'
import { vendorNames } from '../types'
import type { MouseAPI, Preferences, MouseDevice } from '../types'

const props = defineProps<{ api: MouseAPI; mode: string; devices: MouseDevice[] }>()
const emit = defineEmits<{ refresh: [value: boolean]; error: [message: string] }>()
const saved = ref<Preferences>({ startup: false, trayNumber: true, badge: true, progress: true, threshold: 20, refresh: true, close: 'ask' })
const draft = ref({ ...saved.value })
const open = ref(false), confirm = ref(false), remember = ref(false), saving = ref(false)
const error = ref('')
const pages = ['常规', '电量显示', '支持的品牌'] as const
const page = ref<typeof pages[number]>('常规')
const brands = [
  { vendor: 'razer', title: 'Razer', note: '支持电量与充电状态，部分型号可调节 DPI 和回报率。' },
  { vendor: 'logitech', title: 'Logitech', note: '支持 HID++ 设备。电量精度和可调参数取决于设备与接收器。' },
  { vendor: 'mchose', title: 'MCHOSE', note: '实验性只读。部分新协议型号可读取电量、DPI 和回报率。' },
] as const
const toggles = [
  ['startup', '登录 Windows 后启动', '静默启动到系统托盘'],
  ['refresh', '自动刷新', '每 30 秒读取一次，编辑设备参数时暂停'],
  ['trayNumber', '托盘显示电量数字', '关闭后显示应用图标，悬停可查看电量'],
  ['badge', '任务栏数字角标', '在任务栏的应用图标上叠加电量数字'],
  ['progress', '任务栏底部电量条', '窗口打开或最小化到任务栏时显示，样式由 Windows 决定'],
] as const
function ask() {
  remember.value = false
  error.value = ''
  confirm.value = true
}
onMounted(async () => {
  window.addEventListener('mouse:close', ask)
  if (!props.api.shell) return
  try {
    saved.value = await props.api.shell('preferences') as Preferences
    emit('refresh', saved.value.refresh)
  } catch (e) { emit('error', String(e)) }
})
onBeforeUnmount(() => window.removeEventListener('mouse:close', ask))
async function save(next: Preferences) {
  if (props.api.shell) await props.api.shell('savePreferences', next)
  saved.value = { ...next }
  emit('refresh', next.refresh)
}
async function apply(choice?: 'tray' | 'exit' | 'minimize') {
  if (saving.value) return
  saving.value = true
  error.value = ''
  try {
    if (choice) {
      if (remember.value) {
        await save({ ...saved.value, close: choice })
        draft.value.close = choice
      }
      await props.api.shell?.(choice === 'tray' ? 'hide' : choice)
      confirm.value = false
    } else {
      await save(draft.value)
      open.value = false
    }
  } catch (e) { error.value = String(e) }
  finally { saving.value = false }
}
</script>

<template>
  <NButton text :disabled="mode === 'unavailable'" @click="page = '常规'; draft = { ...saved }; error = ''; open = true">
    <template #icon><NIcon :component="Settings"/></template>应用设置
  </NButton>
  <NModal v-model:show="open" preset="card" title="应用设置" size="small" class="preferences" :bordered="false">
    <div class="sections">
      <button v-for="item in pages" :key="item" :aria-pressed="item === page" @click="page = item">{{ item }}</button>
    </div>
    <div v-if="page === '支持的品牌'" class="brand-list">
      <div v-for="b in brands" :key="b.vendor" class="brand-info">
        <BrandIcon :vendor="b.vendor"/>
        <div><strong>{{ b.title }} · {{ vendorNames[b.vendor] }}</strong>
          <span v-if="devices.some(d => d.vendor === b.vendor && d.status === 'online')">已连接</span>
          <small>{{ b.note }}</small>
        </div>
      </div>
    </div>
    <div v-else class="preferences-list">
      <div v-for="[key, name, hint] in (page === '常规' ? toggles.slice(0, 2) : toggles.slice(2))" :key="key" class="preference">
        <div>{{ name }}<small>{{ hint }}</small></div>
        <NSwitch v-model:value="draft[key]" :aria-label="name"/>
      </div>
      <label v-if="page === '电量显示'" class="preference">低电量提醒
        <select v-model.number="draft.threshold">
          <option :value="0">关闭</option>
          <option v-for="n in [10,20,30]" :key="n" :value="n">{{ n }}% 及以下</option>
        </select>
      </label>
      <label v-else class="preference">点击关闭按钮时
        <select v-model="draft.close">
          <option value="ask">每次询问</option><option value="minimize">最小化到任务栏</option><option value="tray">最小化到托盘</option><option value="exit">退出程序</option>
        </select>
      </label>
    </div>
    <template #footer>
      <p v-if="error" role="alert">{{ error }}</p>
      <div class="dialog-buttons"><NButton size="small" @click="open = false">取消</NButton><NButton size="small" type="primary" :loading="saving" @click="apply()">保存设置</NButton></div>
    </template>
  </NModal>
  <NModal v-model:show="confirm" preset="card" title="关闭鼠标工具" class="preferences" :bordered="false">
    <p>最小化到任务栏可保留电量条。最小化到托盘会隐藏任务栏按钮，退出将停止监测。</p>
    <NCheckbox v-model:checked="remember" style="margin-top:16px">记住选择，可在应用设置中更改</NCheckbox>
    <p v-if="error" role="alert">{{ error }}</p>
    <template #footer><div class="dialog-buttons">
      <NButton text @click="confirm = false">取消</NButton>
      <NButton :disabled="saving" @click="apply('exit')">退出程序</NButton>
      <NButton :disabled="saving" @click="apply('minimize')">最小化到任务栏</NButton>
      <NButton type="primary" :disabled="saving" @click="apply('tray')">最小化到托盘</NButton>
    </div></template>
  </NModal>
</template>

<style scoped>
:global(.n-card.preferences) { width: 550px; max-height: calc(100vh - 24px); overflow: auto; }
.preferences-list { display: grid; gap: 12px; }
.preference, .dialog-buttons { display:flex; align-items:center; justify-content:space-between; gap:12px; }
.dialog-buttons { justify-content:flex-end; }
small { display:block; color:#aaaab0; font-size:12px; }
select { color-scheme:dark; color:#eeeeef; background:#232325; border:1px solid #444445; padding:6px; border-radius:6px; width:145px; }
[role=alert] { color:#ffc68d; margin-bottom:8px; }

.sections { display:flex; gap:18px; border-bottom:1px solid #343436; margin-bottom:12px; }
.sections button { background:none; color:#adadb4; border:0; padding:4px 2px 10px; font:inherit; cursor:pointer; }
.sections button[aria-pressed=true] { color:white; box-shadow:inset 0 -2px #ff9463; }
.brand-info { display:flex; align-items:center; gap:18px; padding:12px 6px; }
.brand-info + .brand-info { border-top:1px solid #303033; }
.brand-info .brand-mark { font-size:34px; }
.brand-info span:not(.brand-mark) { margin-left:12px; color:#6cdb9f; font-size:12px; }
.preference small,.brand-info small { margin-top:4px; }
.preferences-list { min-height:222px; align-content:space-evenly; }
.dialog-buttons { gap:9px; }
</style>
