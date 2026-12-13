<script setup lang="ts">
import { computed, ref } from 'vue'
import { NButton, NIcon, NInput } from 'naive-ui'
import { X } from '@vicons/tabler'
import { defaultDPIValues, inDPIRanges } from '../model'
import type { MouseDevice } from '../types'

const props = defineProps<{ device?: MouseDevice }>()
const custom = defineModel<number[] | null>()
const values = computed(() => custom.value ?? defaultDPIValues)
const input = ref('')
const hint = computed(() => {
  const c = props.device?.capabilities
  if (props.device?.kind === 'keyboard') return '此列表用于鼠标。保存后，切换到鼠标即可查看支持的快捷档位。'
  if (c?.controlMode === 'onboard' && c.dpiReadOnly) return '当前鼠标使用板载模式。切换到主机模式后可用常用 DPI。'
  if (c?.dpiStages || c?.controlMode === 'onboard') return '当前鼠标使用设备自带档位，此列表仅用于其他支持自定义 DPI 的鼠标。'
  return '所有鼠标共用此列表。主页只显示当前设备支持的数值，不会更改鼠标 DPI。'
})
const issue = computed(() => {
  if (!input.value) return ''
  const n = Number(input.value)
  if (!/^\d+$/.test(input.value) || n < 1 || n > 65535) return '请输入 1–65535 的整数'
  if (values.value.includes(n)) return '此 DPI 已在列表中'
  if (values.value.length >= 2048) return '最多保存 2048 个数值'
  return ''
})
const unsupported = computed(() => {
  const c = props.device?.capabilities
  return input.value && props.device?.kind !== 'keyboard' && c && !c.dpiStages && c.controlMode !== 'onboard' && !inDPIRanges(Number(input.value), c.dpiRanges)
})
function add() {
  if (!input.value || issue.value) return
  custom.value = [...values.value, Number(input.value)].sort((a, b) => a - b)
  input.value = ''
}
</script>

<template>
  <section class="editor">
    <small>{{ hint }}</small>
    <form @submit.prevent="add">
      <NInput v-model:value="input" size="small" placeholder="输入 DPI" :input-props="{ inputmode: 'numeric', 'aria-label': '新增 DPI' }"/>
      <NButton size="small" attr-type="submit" :disabled="!input || !!issue" type="primary">加入</NButton>
      <NButton size="small" @click="custom = null; input = ''">恢复默认</NButton>
    </form>
    <small role="status">{{ issue || (unsupported ? '当前设备不支持此数值，保存后在其他支持的设备上可用。' : '共 ' + values.length + ' 项，点击数值可移除。') }}</small>
    <div class="shortcuts">
      <button v-for="dpi in values" :key="dpi" type="button" :aria-label="'移除 ' + dpi + ' DPI'"
        @click="custom = values.filter(v => v !== dpi)">{{ dpi }}<NIcon :size="13"><X/></NIcon></button>
    </div>
  </section>
</template>

<style scoped>
.editor { display:grid; gap:8px; }
small { color:var(--mc-muted); font-size:12px; }
form { display:flex; gap:8px; }
.shortcuts { display:grid; grid-template-columns:repeat(6,minmax(0,1fr)); grid-auto-rows:28px; gap:6px; max-height:164px; overflow-y:auto; scrollbar-width:thin; }
.shortcuts button { display:flex; align-items:center; justify-content:space-between; font:inherit; font-size:13px; font-variant-numeric:tabular-nums; padding:4px 9px; color:var(--mc-ink); border:1px solid var(--mc-border); background:var(--mc-rail); border-radius:var(--mc-radius); cursor:pointer; }
.shortcuts button:hover { background:var(--mc-tint); color:var(--mc-accent); border-color:currentColor; }
</style>
