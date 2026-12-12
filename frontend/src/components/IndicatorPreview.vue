<script setup lang="ts">
import { computed } from 'vue'
import { NIcon } from 'naive-ui'
import { ChevronUp, Volume, Wifi } from '@vicons/tabler'
import type { MouseDevice, Preferences } from '../types'

const props = defineProps<{ prefs: Preferences; device?: MouseDevice; trayPage: boolean }>()
const percent = computed(() => props.device?.status === 'online' ? props.device.battery.percent : null)
const level = computed(() => percent.value ?? 68)
const tone = computed(() => props.device?.battery.charging || level.value > 20 ? 'var(--mc-success)' : level.value > 10 ? 'var(--mc-warning)' : 'var(--mc-error)')
</script>

<template>
  <div class="preview" :style="{ '--bar-color': tone }">
    <div class="caption"><span>{{ trayPage ? '系统托盘' : '任务栏按钮' }}预览</span>
      <small>{{ percent == null ? '示例电量' : device?.name }} · {{ level }}%</small>
    </div>
    <div class="strip" aria-hidden="true">
      <div class="task" :class="{ quiet: trayPage }">
        <span v-if="prefs.taskbar" class="app">
          <img src="../assets/icon.png" width="24" height="24" alt="">
          <b v-if="prefs.badge">{{ level }}</b>
          <i v-if="prefs.progress"><i :style="{ width: level + '%' }" /></i>
        </span>
        <small v-else>任务栏已关闭</small>
      </div>
      <div class="tray" :class="{ quiet: !trayPage }">
        <NIcon :component="ChevronUp"/>
        <template v-if="prefs.tray">
          <span v-if="prefs.trayNumber" class="number">{{ level }}<i :style="{ width: level + '%' }" /></span>
          <img v-else src="../assets/icon.png" width="19" height="19" alt="">
        </template>
        <NIcon :component="Wifi"/><NIcon :component="Volume"/><span>10:24</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.caption,.strip,.task,.tray { display:flex; align-items:center; }
.caption,.strip { justify-content:space-between; }
.caption { font-size:12px; color:var(--mc-muted); gap:14px; margin-bottom:6px; }
.caption small { font-size:12px; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.strip { background:var(--mc-rail); border:1px solid var(--mc-line); border-radius:var(--mc-radius); padding:4px 16px; height:56px; }
.task { padding-left:22%; }
.tray { gap:12px; font-size:16px; }
.tray span { font-size:13px; font-variant-numeric:tabular-nums; }
.quiet { opacity:.53; }
.app { position:relative; display:grid; place-items:center; width:50px; height:43px; border-radius:6px; background:var(--mc-panel); box-shadow:0 1px 2px #0001; }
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
