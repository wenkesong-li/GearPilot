<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watchEffect } from 'vue'
import { NButton, NIcon, NModal, NSwitch, NCheckbox } from 'naive-ui'
import { Palette, Settings } from '@vicons/tabler'
import { version } from '../../package.json'
import BrandIcon from './BrandIcon.vue'
import { vendorNames } from '../types'
import { defaults, accents } from '../theme'
import { Sun, Moon, DeviceDesktop } from '@vicons/tabler'
import type { MouseAPI, Preferences, MouseDevice, Appearance } from '../types'

const props = defineProps<{ api: MouseAPI; mode: string; devices: MouseDevice[] }>()
const emit = defineEmits<{ appearance: [value: Appearance]; refresh: [value: boolean]; error: [message: string] }>()
const saved = ref<Preferences>({ ...defaults, startup: false, trayNumber: true, badge: true, progress: true, threshold: 20, refresh: true, close: 'ask' })
const draft = ref({ ...saved.value })
const open = ref(false), confirm = ref(false), remember = ref(false), saving = ref(false)
const error = ref('')
const modes = [
  { key: 'system', icon: DeviceDesktop, name: '跟随系统' },
  { key: 'light', icon: Sun, name: '浅色' },
  { key: 'dark', icon: Moon, name: '深色' },
] as const
const layouts = { minimal: '简洁分栏', soft: '圆角面板' } as const
watchEffect(() => {
  const { theme, style, accent } = open.value ? draft.value : saved.value
  emit('appearance', { theme, style, accent })
})
const authorURL = 'https://github.com/wenkesong-li'
async function visitAuthor(event: MouseEvent) {
  if (!props.api.shell) return
  event.preventDefault()
  error.value = ''
  try { await props.api.shell('openAuthor') }
  catch (e) { error.value = String(e) }
}
const pages = ['常规', '外观', '电量显示', '支持的品牌', '关于我们'] as const
const page = ref<typeof pages[number]>('常规')
const brands = [
  { vendor: 'razer', title: 'Razer', note: '毒蝰、炼狱蝰蛇、巴塞利斯蛇等。电量、DPI 和回报率因型号而异。' },
  { vendor: 'logitech', title: 'Logitech', note: 'GPW 至 GPW5（PRO X2 SUPERSTRIKE）、G502、G703 等。可调参数取决于 HID++ 接口和板载模式。' },
  { vendor: 'mchose', title: 'MCHOSE', note: 'A7 Pro、A7 V2 / V3、L7、K7 等部分型号可读电量、DPI 和回报率。部分 A5、G3 仅可读电量。' },
  { vendor: 'vgn', title: 'VGN', note: '蜻蜓 F1、F2、3、King 等部分型号可读电量。F2 Master+ 还可读 DPI 和回报率。' },
  { vendor: 'vxe', title: 'VXE', note: 'R1、R1 Pro / Pro Max、MAD R 等部分型号可读电量。' },
  { vendor: 'atk', title: 'ATK', note: 'F1、X1、A9 和部分 NANO 接收器可读电量。' },
  { vendor: 'steelseries', title: 'SteelSeries', note: 'Aerox、Prime 和 Rival 部分型号可读电量和充电状态。' },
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
  <NButton text :disabled="mode === 'unavailable'" @click="page = '外观'; draft = { ...saved }; error = ''; open = true">
    <template #icon><NIcon :component="Palette"/></template>主题与样式
  </NButton>
  <NButton text :disabled="mode === 'unavailable'" @click="page = '常规'; draft = { ...saved }; error = ''; open = true">
    <template #icon><NIcon :component="Settings"/></template>应用设置
  </NButton>
  <NModal v-model:show="open" preset="card" title="应用设置" size="small" class="preferences" :bordered="false">
    <div class="sections">
      <button v-for="item in pages" :key="item" :aria-pressed="item === page" @click="page = item">{{ item }}</button>
    </div>
    <section v-if="page === '关于我们'" class="about">
      <div class="about-title"><img src="../assets/icon.png" alt="" width="40" height="40">
        <div><h2>Mouse Control</h2><small>Windows 桌面版 · v{{ version }}</small></div>
      </div>
      <dl>
        <dt>本版作者</dt><dd>文可颂</dd>
        <dt>GitHub 主页</dt><dd><a :href="authorURL" target="_blank" rel="noopener noreferrer" @click="visitAuthor">{{ authorURL }}</a></dd>
      </dl>
    </section>
    <div v-else-if="page === '支持的品牌'" class="brand-list" tabindex="0" role="list" aria-label="各品牌支持的型号与功能">
      <div v-for="b in brands" :key="b.vendor" class="brand-info" role="listitem">
        <BrandIcon :vendor="b.vendor"/>
        <div><strong>{{ b.title }}<template v-if="b.title !== vendorNames[b.vendor]"> · {{ vendorNames[b.vendor] }}</template></strong>
          <span v-if="devices.some(d => d.vendor === b.vendor && d.status === 'online')">已连接</span>
          <small>{{ b.note }}</small>
        </div>
      </div>
    </div>
    <div v-else-if="page === '外观'" class="appearance">
      <div class="choices" role="group" aria-label="主题">
        <button v-for="m in modes" :key="m.key" :aria-pressed="m.key === draft.theme" @click="draft.theme = m.key">
          <NIcon :component="m.icon" :size="18"/>{{ m.name }}
        </button>
      </div>
      <div>
        <p>强调色</p>
        <div class="choices" role="group" aria-label="强调色">
          <button v-for="(a, key) in accents" :key="key" :aria-pressed="draft.accent === key" @click="draft.accent = key">
            <i :style="{ background: a.dark }"/>{{ a.name }}
          </button>
        </div>
      </div>
      <div>
        <p>界面样式</p>
        <div class="choices" role="group" aria-label="界面样式">
          <button v-for="(label, key) in layouts" :key="key" :aria-pressed="draft.style === key" @click="draft.style = key">
            <span class="sample" :class="key"><i/><i/><i/></span>{{ label }}
          </button>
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
small { display:block; color:var(--mc-muted); font-size:12px; }
select { color:var(--mc-ink); background:var(--mc-rail); border:1px solid var(--mc-border); padding:6px; border-radius:var(--mc-radius); width:145px; }
[role=alert] { color:var(--mc-warning); margin-bottom:8px; }

.about { padding:8px 0; }
.about-title { display:flex; align-items:center; gap:12px; }
.about-title h2 { font-size:18px; }
.about dl { display:grid; grid-template-columns:88px 1fr; gap:10px; margin:16px 0 0; border-top:1px solid var(--mc-line); padding-top:14px; }
.about dt { color:var(--mc-muted); }
.about dd { margin:0; user-select:text; }
.about a { color:var(--mc-accent); text-underline-offset:3px; }
.sections { display:flex; gap:18px; border-bottom:1px solid var(--mc-line); margin-bottom:12px; }
.sections button { background:none; color:var(--mc-muted); border:0; padding:4px 2px 10px; font:inherit; cursor:pointer; }
.sections button[aria-pressed=true] { color:var(--mc-ink); box-shadow:inset 0 -2px var(--mc-accent); }
.brand-list { max-height:clamp(180px, 100vh - 205px, 540px); overflow-y:auto; scrollbar-gutter:stable; }
.brand-list:focus-visible { outline:2px solid var(--mc-accent); outline-offset:2px; }
.brand-info { display:flex; align-items:center; gap:16px; padding:10px 6px; }
.brand-info + .brand-info { border-top:1px solid var(--mc-line); }
.brand-info .brand-mark { font-size:34px; }
.brand-info span:not(.brand-mark) { margin-left:12px; color:var(--mc-success); font-size:12px; }
.preference small,.brand-info small { margin-top:4px; }
.preferences-list { min-height:222px; align-content:space-evenly; }
.dialog-buttons { gap:9px; }
.appearance { display:grid; gap:16px; padding:6px 0; }
.appearance p { font-size:13px; margin-bottom:7px; }
.choices { display:flex; gap:9px; }
.choices button { flex:1; display:flex; align-items:center; justify-content:center; gap:9px; padding:9px 0; color:var(--mc-text); background:var(--mc-bg); font:inherit; border:1px solid var(--mc-border); border-radius:var(--mc-radius); cursor:pointer; }
.choices button:hover { border-color:var(--mc-accent); }
.choices button[aria-pressed=true] { border-color:var(--mc-accent); color:var(--mc-accent); background:var(--mc-tint); }
.choices button > i:not(.n-icon) { width:14px; height:14px; border-radius:50%; box-shadow:inset 0 0 0 1px #0002; }
.sample { width:48px; height:28px; display:grid; grid-template-columns:1fr 2fr 2fr; border:1px solid var(--mc-border); border-radius:3px; background:var(--mc-panel); }
.sample i:first-child { background:var(--mc-tint); }
.sample i + i { border-left:1px solid var(--mc-border); }
.sample.soft { gap:2px; padding:2px; border-radius:6px; }
.sample.soft i { border:1px solid var(--mc-border); border-radius:4px; }
</style>
