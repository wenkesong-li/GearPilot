<script setup lang="ts">
import { computed } from 'vue'
import { NIcon } from 'naive-ui'
import { ChevronUp, Volume, Wifi } from '@vicons/tabler'
import type { MouseDevice, Preferences } from '../types'

const props = defineProps<{ prefs: Preferences; devices: MouseDevice[]; device?: MouseDevice; view: 'tray' | 'button' | 'strip' }>()
const titles = { tray: '系统托盘', button: '应用按钮', strip: '底部电量条' }
const devices = computed(() => props.devices.filter(d => d.status !== 'identified')
  .sort((a, b) => Number(b.id === props.device?.id) - Number(a.id === props.device?.id)))
const sample = [{ name: 'GPW2', level: 68, label: '', charging: false }, { name: 'F1 Pro', level: 16, label: '', charging: false }]
const rows = computed(() => devices.value.length ? devices.value.map(d => ({
  name: d.name.match(/\((GPW[^)]*)\)$/)?.[1] ?? d.name.split(' · ')[0]!.replace(/^(雷蛇|罗技|迈从|VGN|VXE|ATK|Razer|MCHOSE|Logitech|SteelSeries|CHERRY) (蜻蜓 )?/i, '').replace(/ (TKL )?Wireless$/, ''),
  level: d.status === 'online' ? d.battery.percent : null,
  label: d.status === 'online' ? d.battery.level.replace(/^电量/, '') : '',
  charging: d.battery.charging,
})) : sample)
const primary = computed(() => rows.value[0]!)
const stripRows = computed(() => props.prefs.stripAll ? rows.value.slice(0, 4) : [primary.value])
const trayRows = computed(() => props.prefs.trayEach ? rows.value.slice(0, 4) : [primary.value])
function tone(d: typeof primary.value) {
  if (d.level == null) return 'var(--mc-muted)'
  return d.charging || d.level > 20 ? 'var(--mc-success)' : d.level > 10 ? 'var(--mc-warning)' : 'var(--mc-error)'
}
</script>

<template>
  <div class="preview" :style="{ '--bar-color': tone(primary) }">
    <div class="caption"><span>{{ titles[view] }}预览</span>
      <small>{{ devices.length ? devices.length + ' 台设备' : '示例电量' }} · {{ view === 'strip' ? (prefs.strip === 'off' ? '已关闭' : '悬停查看详情') : (view === 'tray' ? '时钟旁' : '当前设备') }}</small>
    </div>
    <div class="strip" aria-hidden="true">
      <div class="task" :class="{ quiet: view !== 'button' }">
        <span v-if="prefs.taskbar" class="app">
          <img src="../assets/icon.png" width="24" height="24" alt="">
          <b v-if="prefs.badge && primary.level != null">{{ primary.level }}</b>
          <i v-if="prefs.progress && primary.level != null"><i :style="{ width: primary.level + '%' }" /></i>
        </span>
      </div>
      <div v-if="prefs.strip !== 'off'" class="meters" :class="{ left: prefs.strip === 'left', quiet: view !== 'strip', single: stripRows.length === 1 }">
        <div v-for="(d, i) in stripRows" :key="i" :style="{ '--meter': tone(d) }">
          <span v-if="i === 3 && rows.length > 4">另有 {{ rows.length - 3 }} 台</span>
          <template v-else><span>{{ d.name }}</span><b>{{ d.level == null ? d.label || '—' : d.level + '%' }}</b></template>
        </div>
      </div>
      <div class="tray" :class="{ quiet: view !== 'tray' }">
        <NIcon :component="ChevronUp"/>
        <template v-if="prefs.tray">
          <template v-for="(d, i) in trayRows" :key="i">
            <span v-if="prefs.trayNumber && d.level != null" class="number">{{ d.level }}<i :style="{ width: d.level + '%', background: tone(d) }" /></span>
            <img v-else src="../assets/icon.png" width="18" height="18" alt="">
          </template>
          <span v-if="prefs.trayEach && rows.length > 4">+{{ rows.length - 4 }}</span>
        </template>
        <NIcon :component="Wifi"/><NIcon :component="Volume"/><span>10:24</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.caption,.strip,.task,.tray { display:flex; align-items:center; }
.caption { justify-content:space-between; font-size:12px; color:var(--mc-muted); gap:14px; margin-bottom:6px; }
.caption small { font-size:12px; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.strip { gap:12px; background:var(--mc-rail); border:1px solid var(--mc-line); border-radius:var(--mc-radius); padding:4px 12px; height:56px; font-variant-numeric:tabular-nums; }
.task { flex:1 0 auto; justify-content:center; }
.meters { min-width:0; display:grid; grid-template-rows:repeat(2, 1fr); grid-auto-flow:column; grid-auto-columns:minmax(0,116px); column-gap:12px; }
.meters.single { grid-template-rows:auto; }
.meters.left { order:-1; }
.meters div { min-width:0; display:flex; align-items:center; gap:6px; font-size:12px; line-height:18px; }
.meters div::before { content:""; flex:none; width:3px; height:9px; background:var(--meter); border-radius:1px; }
.meters span { overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.meters b { flex:none; max-width:48px; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; margin-left:auto; color:var(--meter); font-weight:600; }
.tray { flex:none; gap:9px; font-size:16px; }
.tray span { font-size:13px; font-variant-numeric:tabular-nums; }
.quiet { opacity:.55; }
.app { position:relative; display:grid; place-items:center; width:48px; height:43px; border-radius:6px; background:var(--mc-panel); box-shadow:0 1px 2px #0001; }
.app b { position:absolute; font-size:10px; right:3px; bottom:6px; color:var(--mc-ink); background:var(--mc-panel); padding:0 2px; line-height:1.25; border-radius:3px; }
.app > i { position:absolute; bottom:1px; width:74%; height:3px; background:var(--mc-track); border-radius:3px; }
.app i i,.number i { display:block; height:3px; border-radius:3px; background:var(--bar-color); }
.number { font-weight:700; line-height:1.35; }
@media (max-height:530px) {
  .strip { height:45px; }
  .caption { margin-bottom:3px; }
  .app { height:38px; }
}
</style>
