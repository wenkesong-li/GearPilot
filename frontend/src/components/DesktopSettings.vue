<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { NButton, NIcon, NModal, NSwitch, NCheckbox } from 'naive-ui'
import { Settings } from '@vicons/tabler'
import type { MouseAPI, Preferences } from '../types'

const props = defineProps<{ api: MouseAPI; mode: string }>()
const emit = defineEmits<{ refresh: [value: boolean]; error: [message: string] }>()
const saved = ref<Preferences>({ startup: false, trayNumber: true, badge: true, threshold: 20, refresh: true, close: 'ask' })
const draft = ref({ ...saved.value })
const open = ref(false), confirm = ref(false), remember = ref(false), saving = ref(false)
const error = ref('')
const toggles = [
  ['startup', '登录 Windows 后启动', '静默启动到系统托盘'],
  ['refresh', '自动刷新', '每 30 秒读取一次，编辑设备参数时暂停'],
  ['trayNumber', '托盘显示电量数字', '关闭后显示应用图标，悬停可查看电量'],
  ['badge', '任务栏角标', '窗口在任务栏时显示电量数字'],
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
async function apply(choice?: 'tray' | 'exit') {
  if (saving.value) return
  saving.value = true
  error.value = ''
  try {
    if (choice) {
      if (remember.value) {
        await save({ ...saved.value, close: choice })
        draft.value.close = choice
      }
      await props.api.shell?.(choice === 'tray' ? 'hide' : 'exit')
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
  <NButton size="small" :disabled="mode === 'unavailable'" @click="draft = { ...saved }; error = ''; open = true">
    <template #icon><NIcon :component="Settings"/></template>设置
  </NButton>
  <NModal v-model:show="open" preset="card" title="应用设置" size="small" class="preferences" :bordered="false">
    <div class="preferences-list">
      <div v-for="[key, name, hint] in toggles" :key="key" class="preference">
        <div>{{ name }}<small>{{ hint }}</small></div>
        <NSwitch v-model:value="draft[key]" :aria-label="name"/>
      </div>
      <label class="preference">低电量提醒
        <select v-model.number="draft.threshold">
          <option :value="0">关闭</option>
          <option v-for="n in [10,20,30]" :key="n" :value="n">{{ n }}% 及以下</option>
        </select>
      </label>
      <label class="preference">点击关闭按钮时
        <select v-model="draft.close">
          <option value="ask">每次询问</option><option value="tray">最小化到托盘</option><option value="exit">退出程序</option>
        </select>
      </label>
    </div>
    <template #footer>
      <p v-if="error" role="alert">{{ error }}</p>
      <div class="dialog-buttons"><NButton size="small" @click="open = false">取消</NButton><NButton size="small" type="primary" :loading="saving" @click="apply()">保存设置</NButton></div>
    </template>
  </NModal>
  <NModal v-model:show="confirm" preset="card" title="关闭鼠标工具" class="preferences" :bordered="false">
    <p>最小化到托盘后，点击托盘图标可重新打开窗口。退出后将停止电量监测。</p>
    <NCheckbox v-model:checked="remember" style="margin-top:16px">记住选择，可在应用设置中更改</NCheckbox>
    <p v-if="error" role="alert">{{ error }}</p>
    <template #footer><div class="dialog-buttons">
      <NButton text @click="confirm = false">取消</NButton>
      <NButton :disabled="saving" @click="apply('exit')">退出程序</NButton>
      <NButton type="primary" :disabled="saving" @click="apply('tray')">最小化到托盘</NButton>
    </div></template>
  </NModal>
</template>

<style scoped>
:global(.n-card.preferences) { width: 434px; max-height: calc(100vh - 24px); overflow: auto; }
.preferences-list { display: grid; gap: 12px; }
.preference, .dialog-buttons { display:flex; align-items:center; justify-content:space-between; gap:12px; }
.dialog-buttons { justify-content:flex-end; }
small { display:block; color:#aabbd1; font-size:12px; }
select { color-scheme:dark; color:#e7efff; background:#101b30; border:1px solid #425373; padding:6px; border-radius:6px; width:145px; }
[role=alert] { color:#ffc68d; margin-bottom:8px; }
</style>
