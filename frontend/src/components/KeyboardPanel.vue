<script setup lang="ts">
import KeyboardLayout from './KeyboardLayout.vue'
import KeyboardManager from './KeyboardManager.vue'
import Board75Layout from './Board75Layout.vue'
import Board75Manager from './Board75Manager.vue'
import { boardHint, boardPages, isBoardDevice } from '../board75'
import { pages } from '../keyboard'
import { computed, ref } from 'vue'
import { NIcon } from 'naive-ui'
import { Bell, ChevronRight, DeviceDesktop } from '@vicons/tabler'
import type { MouseDevice, Preferences, MouseAPI } from '../types'

const props = defineProps<{ api: MouseAPI; device: MouseDevice; stale: boolean; prefs?: Preferences }>()
defineEmits<{ open: [page: '系统托盘' | '任务栏'] }>()
const power = computed(() => (props.stale || props.device.status !== 'online' ? null : props.device.battery.percent))
const placement = { auto: '自动', left: '靠左', right: '靠右', off: '已关闭' }
const alert = computed(() => (props.prefs?.tray && props.prefs.threshold ? props.prefs.threshold + '% 及以下' : '已关闭'))

const manage = computed(() => props.device.vendor === 'cherry' && props.device.vid === 0x046a && props.device.pid === 0x01db && !!props.api.keyboard)
const panel = ref<InstanceType<typeof KeyboardManager>>()
const board = computed(() => isBoardDevice(props.device) && props.api.onboard ? props.device.board : undefined)
const editor = ref<InstanceType<typeof Board75Manager>>()
</script>

<template>
  <section class="keyboard-panel" aria-label="键盘管理">
    <nav v-if="manage" class="controls" aria-label="键盘设置">
      <button v-for="page in pages" :key="page" @click="panel?.open(page)">{{ page }}</button>
    </nav>
    <nav v-else-if="board" class="controls" aria-label="键盘设置">
      <button v-for="page in boardPages" :key="page" @click="editor?.open(page)">{{ page }}</button>
    </nav>
    <div v-if="board" class="illustration compact-layout">
      <Board75Layout :model="board" @pick="editor?.open('按键映射',$event)" @fn="editor?.open('Fn 组合')" />
      <Board75Manager ref="editor" :key="device.id + board" :api="api" :model="board" :id="device.id" :stale="stale" />
    </div>
    <div v-else class="illustration">
      <span v-if="!manage" class="monitor-note">键盘示意图 · {{ boardHint(device) }}</span>
      <KeyboardLayout
        :power="power"
        :interactive="manage"
        @pick="panel?.open($event === 104 ? 'Fn 功能' : '按键映射', $event)"
      />
    </div>
    <KeyboardManager v-if="manage" ref="panel" :api="api" :device="device" :power="power" />
    <div class="shortcuts">
      <button @click="$emit('open', '系统托盘')">
        <NIcon :component="Bell" />
        低电量提醒
        <span>{{ alert }}</span>
        <NIcon :component="ChevronRight" />
      </button>
      <button @click="$emit('open', '任务栏')">
        <NIcon :component="DeviceDesktop" />
        底部电量条
        <span>{{ placement[prefs?.strip ?? 'auto'] }}</span>
        <NIcon :component="ChevronRight" />
      </button>
    </div>
  </section>
</template>

<style scoped>
.keyboard-panel {
  display: grid;
  grid-template-rows: minmax(0, 1fr) auto;
  min-height: 0;
  border-top: 1px solid var(--mc-line);
}
.illustration {
  display: grid;
  place-items: center;
  min-height: 0;
  padding: clamp(4px, 1.5vh, 24px) 5%;
  grid-template-rows: minmax(0, 1fr);
}
.illustration:has(.monitor-note) { grid-template-rows: auto minmax(0, 1fr); gap: 6px; }
.compact-layout { container-type: size; }
.compact-layout :deep(.board) { width: min(100cqw, 250cqh, 620px); }
.monitor-note { color: var(--mc-muted); font-size: 12px; }
.keyboard-panel:has(.controls) {
  grid-template-rows: auto minmax(0, 1fr) auto;
}
.controls {
  display: flex;
  justify-content: center;
  align-items: center;
  padding: 8px 6px 0;
  gap: 3px;
}
.controls button {
  padding: 6px clamp(7px, 1.2vw, 16px);
  border: 0;
  border-radius: var(--mc-radius);
}
.controls button:first-child {
  color: var(--mc-accent);
  background: var(--mc-tint);
}
.controls button:hover {
  color: var(--mc-accent);
  background: var(--mc-hover);
}
.shortcuts {
  display: grid;
  grid-template-columns: 1fr 1fr;
  border-top: 1px solid var(--mc-line);
}
button {
  display: flex;
  align-items: center;
  gap: 8px;
  border: none;
  background: none;
  padding: clamp(12px, 3vh, 24px) 20px;
  font: inherit;
  font-size: 13px;
  color: var(--mc-ink);
  cursor: pointer;
}
.shortcuts button + button {
  border-left: 1px solid var(--mc-line);
}
button span {
  margin-left: auto;
  font-size: 12px;
  color: var(--mc-muted);
}
button:hover {
  background: var(--mc-hover);
}
button:focus-visible {
  outline: 2px solid var(--mc-accent);
  outline-offset: -2px;
}
button .n-icon {
  color: var(--mc-muted);
  font-size: 17px;
}
:global(html[data-style='soft'] .keyboard-panel) {
  margin: 0 12px;
  background: var(--mc-panel);
  border: 1px solid var(--mc-line);
  border-radius: 16px;
  overflow: hidden;
}
@media (max-width: 880px) {
  button {
    padding-inline: 13px;
    gap: 6px;
  }
}
</style>
