<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { NButton } from 'naive-ui'

const props = defineProps<{ values: number[]; value: string; disabled: boolean }>()
const emit = defineEmits<{ choose: [value: number] }>()
const list = ref<HTMLDivElement>()

function scrollRows(event: WheelEvent) {
  const el = list.value
  if (!el || event.ctrlKey || !event.deltaY || el.scrollHeight <= el.clientHeight) return
  // Preserve fine-grained touchpad scrolling. Limit wheel notches to one row.
  const next = el.children[4] as HTMLElement | undefined
  if (!next || (event.deltaMode === WheelEvent.DOM_DELTA_PIXEL && Math.abs(event.deltaY) < next.offsetTop)) return
  event.preventDefault()
  el.scrollTop += Math.sign(event.deltaY) * next.offsetTop
}

function showCurrentRow() {
  const el = list.value
  if (!el) return
  const selected = el.querySelector<HTMLElement>('[aria-pressed="true"]')
  el.scrollTop = selected?.offsetTop ?? 0
}
onMounted(showCurrentRow)
// Keep the user's scroll position across scans that report the same presets.
watch(() => props.values.join(','), showCurrentRow, { flush: 'post' })
</script>

<template>
  <div v-if="values.length" ref="list" class="preset-list" role="group" aria-label="常用 DPI" @wheel="scrollRows">
    <NButton v-for="dpi in values" :key="dpi" size="small" :aria-pressed="value === String(dpi)"
      :type="value === String(dpi) ? 'primary' : 'default'" :secondary="value === String(dpi)"
      :disabled="disabled" @click="emit('choose', dpi)">{{ dpi }}</NButton>
  </div>
</template>

<style scoped>
.preset-list {
  --rows:2;
  position:relative;
  display:grid;
  grid-template-columns:repeat(4,minmax(0,1fr));
  grid-auto-rows:32px;
  gap:6px;
  max-height:calc(var(--rows) * 38px - 6px);
  overflow-y:auto;
  overscroll-behavior:contain;
  scroll-snap-type:y mandatory;
  scrollbar-width:thin;
}
.preset-list .n-button {
  min-width:0;
  padding-inline:2px;
  height:100%;
  font-size:14px;
  font-variant-numeric:tabular-nums;
  scroll-snap-align:start;
}
@media (min-height:478px) and (max-height:520px), (min-height:548px) {
  .preset-list { --rows:3; }
}
@media (min-height:622px) { .preset-list { --rows:4; } }
@media (min-height:660px) { .preset-list { --rows:5; } }
</style>
