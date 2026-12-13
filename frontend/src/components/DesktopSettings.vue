<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watchEffect } from 'vue'
import { NButton, NIcon, NInput, NModal, NSwitch, NCheckbox } from 'naive-ui'
import { Palette, Settings } from '@vicons/tabler'
import { version } from '../../package.json'
import { readableNotes, useSoftwareUpdate } from '../softwareUpdate'
import IndicatorPreview from './IndicatorPreview.vue'
import DPIPresetSettings from './DPIPresetSettings.vue'
import BrandIcon from './BrandIcon.vue'
import { vendorNames } from '../types'
import { findBrands, type Filter } from '../brandCatalog'
import { defaults, accents } from '../theme'
import { Sun, Moon, DeviceDesktop } from '@vicons/tabler'
import type { MouseAPI, Preferences, MouseDevice, Appearance } from '../types'

const props = defineProps<{ api: MouseAPI; mode: string; devices: MouseDevice[]; device?: MouseDevice; pending: boolean }>()
const emit = defineEmits<{ appearance: [value: Appearance]; presets: [value: number[] | null]; refresh: [value: boolean]; error: [message: string] }>()
const saved = ref<Preferences>({ ...defaults, startup: false, tray: true, taskbar: true, keepTaskbar: false, strip: 'auto', stripAll: true, trayEach: false, autoUpdate: false, trayNumber: true, badge: true, progress: true, threshold: 20, refresh: true, close: 'ask' })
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
const repositoryURL = authorURL + '/GearPilot'
async function visitGitHub(event: MouseEvent, action: 'openAuthor' | 'openRepository') {
  if (!props.api.shell) return
  event.preventDefault()
  error.value = ''
  try { await props.api.shell(action) }
  catch (e) { error.value = String(e) }
}
const pages = ['常规', '常用 DPI', '外观', '系统托盘', '任务栏', '软件更新', '支持的品牌', '关于我们'] as const
const page = ref<typeof pages[number]>('常规')
const brandFilter = ref<Filter>('all')
const brandQuery = ref('')
const brandFilters = { all: '全部', keyboard: '键盘', mouse: '鼠标' }
const matches = computed(() => findBrands(brandFilter.value, brandQuery.value))
const { state: update, hasUpdate, progress, requesting, message, run } = useSoftwareUpdate(props.api)
const taskView = ref<'strip' | 'button'>('strip')
const positions = { auto: '自动', left: '靠左', right: '靠右', off: '关闭' } as const
const toggles = {
  常规: [
    ['startup', '登录 Windows 后启动', '按托盘和任务栏设置在后台启动'],
    ['refresh', '自动刷新', '每 30 秒读取，设备休眠或离线时每 5 秒重试，保留未提交的输入'],
  ],
  系统托盘: [
    ['tray', '显示托盘图标', '位于系统时钟旁，单击打开窗口，右击可退出'],
    ['trayNumber', '用电量数字替代图标', '悬停可查看多台设备的名称、电量和充电状态'],
    ['trayEach', '每台设备一个图标', '关闭时共用一个图标，显示当前选中设备的电量'],
  ],
  任务栏: [
    ['taskbar', '显示任务栏按钮', '单击按钮可恢复窗口，关闭后从系统托盘打开'],
    ['keepTaskbar', '收起后保留任务栏按钮', '最小化到托盘或登录启动时，任务栏仍保留应用按钮'],
    ['badge', '数字角标', '在应用图标右下角显示电量百分比'],
    ['progress', '按钮底部进度条', '未充电时，电量降至 20% 变黄、10% 变红，样式由 Windows 决定'],
  ],
} as const
function toggle(key: typeof toggles[keyof typeof toggles][number][0], value: boolean) {
  draft.value[key] = value
  if (key === 'tray' && !value) {
    draft.value.taskbar = true
    if (draft.value.close === 'tray') draft.value.close = 'minimize'
  }
  if (key === 'taskbar' && !value) {
    draft.value.tray = true
    if (draft.value.close === 'minimize') draft.value.close = 'tray'
  }
}
function askInstall() {
  if (props.pending || saving.value) return
  if (JSON.stringify(draft.value) !== JSON.stringify(saved.value)) {
    error.value = '请先保存设置或取消未保存的更改，再安装更新。'
    return
  }
  error.value = ''
  void run('installUpdate')
}
function showPage(target: typeof page.value) {
  page.value = target
  if (target === '任务栏') taskView.value = 'strip'
  draft.value = { ...saved.value }
  error.value = ''
  open.value = true
}
defineExpose({ showPage, saved })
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
    emit('presets', saved.value.dpiPresets ?? null)
    emit('refresh', saved.value.refresh)
    await run(saved.value.autoUpdate ? 'checkUpdate' : 'updateStatus')
  } catch (e) { emit('error', String(e)) }
})
onBeforeUnmount(() => window.removeEventListener('mouse:close', ask))
async function save(next: Preferences) {
  if (props.api.shell) await props.api.shell('savePreferences', next)
  saved.value = { ...next }
  emit('presets', next.dpiPresets ?? null)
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
  <NButton text :disabled="mode === 'unavailable'" @click="showPage('外观')">
    <template #icon><NIcon :component="Palette"/></template>主题与样式
  </NButton>
  <NButton text :disabled="mode === 'unavailable'" @click="showPage(hasUpdate ? '软件更新' : '常规')">
    <template #icon><NIcon :component="Settings"/></template>应用设置<span v-if="hasUpdate" class="update-dot">新版</span>
  </NButton>
  <NModal v-model:show="open" preset="card" title="应用设置" size="small" class="preferences" :bordered="false">
    <div class="sections">
      <button v-for="item in pages" :key="item" :aria-pressed="item === page" @click="page = item; error = ''">{{ item }}</button>
    </div>
    <section v-if="page === '关于我们'" class="about">
      <div class="about-title"><img src="../assets/icon.png" alt="" width="40" height="40">
        <div><h2>GearPilot · 外设管理</h2><small>Windows 桌面版 · v{{ version }}</small></div>
      </div>
      <dl>
        <dt>功能</dt><dd>查看键鼠电量，管理鼠标参数、键盘映射、灯光和宏。</dd>
        <dt>本版作者</dt><dd>文可颂</dd>
        <dt>作者主页</dt><dd><a :href="authorURL" target="_blank" rel="noopener noreferrer" @click="visitGitHub($event, 'openAuthor')">{{ authorURL }}</a></dd>
        <dt>软件仓库</dt><dd><a :href="repositoryURL" target="_blank" rel="noopener noreferrer" @click="visitGitHub($event, 'openRepository')">{{ repositoryURL }}</a></dd>
      </dl>
    </section>
    <DPIPresetSettings v-else-if="page === '常用 DPI'" v-model="draft.dpiPresets" :device="device"/>
    <section v-else-if="page === '支持的品牌'" class="catalog">
      <div class="catalog-tools">
        <div class="modes" role="group" aria-label="按设备类型筛选品牌">
          <button v-for="(label, key) in brandFilters" :key="key" :aria-pressed="brandFilter === key" @click="brandFilter = key">{{ label }}</button>
        </div>
        <NInput v-model:value="brandQuery" size="small" clearable placeholder="搜索品牌或型号" :input-props="{ 'aria-label': '搜索品牌或型号' }"/>
      </div>
      <small>MX 8.3、F75、AK820 Pro 和 G75 V2 可试用板载管理。所需连接方式见各品牌说明。</small>
      <div :key="brandFilter + brandQuery" class="brand-list" tabindex="0" role="list" aria-label="各品牌支持的型号与功能">
        <div v-for="b in matches" :key="b.vendor" class="brand-info" role="listitem">
          <BrandIcon :vendor="b.vendor"/>
          <div><strong>{{ b.title }}<template v-if="b.title !== vendorNames[b.vendor] && b.vendor !== 'generic'"> · {{ vendorNames[b.vendor] }}</template></strong>
            <span v-if="devices.some(d => d.vendor === b.vendor && d.status === 'online' && (brandFilter === 'all' || (d.kind ?? 'mouse') === brandFilter) && (b.vendor !== 'generic' || d.connection === '蓝牙'))">已连接</span>
            <small v-if="brandFilter !== 'mouse' && b.keyboard"><b>键盘</b>{{ b.keyboard }}</small>
            <small v-if="brandFilter !== 'keyboard' && b.mouse"><b>鼠标</b>{{ b.mouse }}</small>
          </div>
        </div>
        <p v-if="!matches.length" role="status">没有匹配的品牌或型号，请试试其他关键词。</p>
      </div>
    </section>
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
    <section v-else-if="page === '软件更新'" class="updates">
      <div class="preference">
        <div class="about-title"><img src="../assets/icon.png" alt="" width="40" height="40">
          <div><strong>GearPilot {{ version }}</strong>
            <small>{{ update.format === 'msi' ? 'MSI 安装版' : '免安装版' }} · Windows x64</small>
          </div>
        </div>
        <NButton v-if="update.stage === 'checking' || update.stage === 'downloading'" :disabled="requesting" @click="run('cancelUpdate')">取消{{ update.stage === 'checking' ? '检查' : '下载' }}</NButton>
        <NButton v-else-if="update.stage === 'available'" type="primary" :disabled="requesting" @click="run('downloadUpdate')">下载更新</NButton>
        <NButton v-else-if="update.stage === 'ready' || update.stage === 'installing'" type="primary" :loading="update.stage === 'installing'" :disabled="pending || requesting" @click="askInstall">安装并重启应用</NButton>
        <NButton v-else :disabled="!api.shell || requesting" type="primary" @click="run('checkUpdate')">检查更新</NButton>
      </div>
      <div role="status" class="update-status">
        <span v-if="!api.shell">请在 Windows 桌面版中检查更新。</span>
        <span v-else-if="update.stage === 'idle'">从 GitHub Releases 获取最新正式版。</span>
        <span v-else-if="update.stage === 'checking'">正在检查 GitHub 正式版…</span>
        <span v-else-if="update.stage === 'current'">当前已是最新版本。</span>
        <span v-else-if="update.stage === 'available'">发现新版本 {{ update.latest }} · {{ (update.total / 1048576).toFixed(1) }} MB</span>
        <template v-else-if="update.stage === 'downloading'">
          <span>正在下载 {{ update.latest }} · {{ progress }}%</span>
          <progress :value="progress" max="100" aria-label="更新下载进度"/>
        </template>
        <span v-else-if="update.stage === 'ready'">{{ update.latest }} 已通过 SHA-256 校验。{{ pending ? '请先完成设备操作或清除未提交的参数。' : '安装时将关闭并重新打开应用。' }}</span>
        <span v-else-if="update.stage === 'installing'">正在准备更新，请稍候…</span>
        <p v-if="message || update.error" role="alert">{{ message || update.error }}</p>
      </div>
      <div v-if="hasUpdate && update.notes" class="release-notes" tabindex="0" aria-label="更新说明">{{ readableNotes(update.notes) }}</div>
      <div class="preference">
        <div>启动时自动检查更新<small>仅检查版本，下载和安装前会等待确认</small></div>
        <NSwitch v-model:value="draft.autoUpdate" aria-label="启动时自动检查更新"/>
      </div>
      <div class="update-links">
        <NButton text type="primary" :disabled="!api.shell || requesting" @click="run('openReleases')">查看 GitHub 发布页 ↗</NButton>
        <NButton v-if="update.stage === 'available' || update.stage === 'ready'" text :disabled="requesting" @click="run('checkUpdate')">重新检查</NButton>
      </div>
    </section>
    <div v-else class="preferences-list">
      <div v-if="page === '任务栏'" class="modes" role="group" aria-label="任务栏显示方式">
        <button :aria-pressed="taskView === 'strip'" @click="taskView = 'strip'">底部电量条</button>
        <button :aria-pressed="taskView === 'button'" @click="taskView = 'button'">应用按钮</button>
      </div>
      <IndicatorPreview v-if="page !== '常规'" :prefs="draft" :device="device" :devices="devices"
        :view="page === '系统托盘' ? 'tray' : taskView"/>
      <template v-if="page === '任务栏' && taskView === 'strip'">
        <div class="position">
          <div>显示位置</div>
          <div class="choices" role="group" aria-label="显示位置">
            <button v-for="(name, key) in positions" :key="key" :aria-pressed="draft.strip === key" @click="draft.strip = key">{{ name }}</button>
          </div>
          <small>使用主屏底部任务栏的空位。全屏或空间不足时自动隐藏。</small>
        </div>
        <div class="preference">
          <div>显示全部设备<small>并排显示多台设备，悬停查看详情。关闭后只显示选中的设备。</small></div>
          <NSwitch v-model:value="draft.stripAll" :disabled="draft.strip === 'off'" aria-label="显示全部设备"/>
        </div>
        <small class="strip-guide">电量条独立于应用按钮和托盘图标。单击打开窗口，右击可退出。</small>
      </template>
      <template v-else>
      <div v-for="[key, name, hint] in toggles[page]" :key="key" class="preference">
        <div>{{ name }}<small>{{ hint }}</small></div>
        <NSwitch :value="key === 'keepTaskbar' && !draft.tray ? true : draft[key]" :aria-label="name"
          :disabled="(['trayNumber', 'trayEach'].includes(key) && !draft.tray) || (key === 'keepTaskbar' && !draft.tray) || (['keepTaskbar', 'badge', 'progress'].includes(key) && !draft.taskbar)"
          @update:value="toggle(key, $event)"/>
      </div>
      <label v-if="page === '系统托盘'" class="preference">低电量提醒
        <select v-model.number="draft.threshold" :disabled="!draft.tray">
          <option :value="0">关闭</option>
          <option v-for="n in [10,20,30]" :key="n" :value="n">{{ n }}% 及以下</option>
        </select>
      </label>
      <label v-else-if="page === '常规'" class="preference">点击关闭按钮时
        <select v-model="draft.close">
          <option value="ask">每次询问</option><option v-if="draft.taskbar" value="minimize">最小化到任务栏</option><option v-if="draft.tray" value="tray">最小化到托盘</option><option value="exit">退出程序</option>
        </select>
      </label>
      </template>
      <small v-if="page !== '常规' && (!draft.tray || !draft.taskbar)">已保留{{ draft.tray ? '系统托盘' : '任务栏' }}入口，确保可以重新打开窗口。</small>
    </div>
    <template #footer>
      <p v-if="error" role="alert">{{ error }}</p>
      <div class="dialog-buttons"><NButton size="small" @click="open = false">取消</NButton><NButton size="small" type="primary" :loading="saving" @click="apply()">保存设置</NButton></div>
    </template>
  </NModal>
  <NModal v-model:show="confirm" preset="card" title="关闭 GearPilot" class="preferences" :bordered="false">
    <p>{{ !saved.tray ? '窗口将收起到任务栏。' : !saved.taskbar ? '窗口将收起到系统托盘。' : saved.keepTaskbar ? '收起到托盘后仍保留任务栏按钮。' : '最小化到托盘会隐藏应用按钮，底部电量条仍按设置显示。' }}退出将停止监测。</p>
    <NCheckbox v-model:checked="remember" style="margin-top:16px">记住选择，可在应用设置中更改</NCheckbox>
    <p v-if="error" role="alert">{{ error }}</p>
    <template #footer><div class="dialog-buttons">
      <NButton text @click="confirm = false">取消</NButton>
      <NButton :disabled="saving" @click="apply('exit')">退出程序</NButton>
      <NButton v-if="saved.taskbar && (!saved.tray || !saved.keepTaskbar)" :disabled="saving" @click="apply('minimize')">最小化到任务栏</NButton>
      <NButton v-if="saved.tray" type="primary" :disabled="saving" @click="apply('tray')">最小化到托盘</NButton>
    </div></template>
  </NModal>
</template>

<style scoped>
:global(.n-card.preferences) { width: min(610px, calc(100vw - 28px)); max-height: calc(100vh - 24px); overflow: auto; }
.modes { display:flex; gap:3px; background:var(--mc-rail); padding:3px; border-radius:var(--mc-radius); }
.modes button { flex:1; padding:5px; border:0; border-radius:calc(var(--mc-radius) - 2px); font:inherit; color:var(--mc-muted); background:transparent; cursor:pointer; }
.modes [aria-pressed=true] { color:var(--mc-ink); font-weight:600; background:var(--mc-panel); box-shadow:0 1px 4px #0002; }
.position { display:grid; gap:5px 12px; grid-template-columns:1fr 60%; align-items:center; }
.position .choices button { padding:5px 0; }
.position small { grid-column:1 / -1; }
.strip-guide { border-top:1px solid var(--mc-line); padding-top:10px; }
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
.sections { display:flex; justify-content:space-between; gap:8px; flex-wrap:wrap; border-bottom:1px solid var(--mc-line); margin-bottom:12px; }
.sections button { background:none; color:var(--mc-muted); border:0; padding:4px 2px 10px; font:inherit; cursor:pointer; }
.sections button[aria-pressed=true] { color:var(--mc-ink); box-shadow:inset 0 -2px var(--mc-accent); }
.catalog { display:grid; gap:9px; }
.catalog-tools { display:grid; grid-template-columns:190px 1fr; gap:14px; align-items:center; }
.brand-info b { color:var(--mc-accent); margin-right:8px; font-weight:500; }
.brand-list p { color:var(--mc-muted); padding:32px 0; text-align:center; }
.brand-list { height:clamp(126px, 100vh - 298px, 400px); overflow-y:auto; scrollbar-gutter:stable; }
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
.updates { display:grid; gap:16px; padding-top:6px; }
.update-status { font-size:13px; background:var(--mc-rail); padding:10px 12px; border-radius:var(--mc-radius); }
.update-status p { margin:0; }
.update-status progress { display:block; height:8px; width:100%; margin-top:6px; accent-color:var(--mc-accent); }
.update-links { display:flex; justify-content:space-between; padding-top:12px; border-top:1px solid var(--mc-line); }
.update-dot { background:var(--mc-tint); color:var(--mc-accent); margin-left:7px; padding:3px 5px; font-size:12px; border-radius:5px; }
.release-notes { white-space:pre-wrap; overflow-wrap:anywhere; max-height:clamp(110px, 100vh - 435px, 210px); overflow:auto; line-height:1.7; font-size:13px; user-select:text; }
.sections button:focus-visible, .release-notes:focus-visible { outline:2px solid var(--mc-accent); }
@media (max-height:530px) {
  .preferences-list { gap:4px; line-height:1.35; }
  .preferences-list > small:not(.strip-guide) { display:none; }
  .preferences-list .preference { min-height:31px; }
  .modes button,.position .choices button { padding-block:2px; }
  .strip-guide { padding-top:4px; }
  .preference small { margin-top:0; line-height:1.3; }
  .sections { margin-bottom:6px; }
  .sections button { padding:0 1px 6px; font-size:13px; }
  .updates { gap:10px; }
  :global(.n-card.preferences .n-card-header) { padding-block:9px; }
  :global(.n-card.preferences .n-card__footer) { padding-block:4px 10px; }
}
</style>
