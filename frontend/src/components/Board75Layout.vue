<script setup lang="ts">
import { computed } from 'vue'
import { keyName } from '../keyboard'
import { sourceKeys, type Board } from '../board75'

const props = defineProps<{
  model: Board
  selected?: number
  fn?: boolean
  disabled?: boolean
  glow?: string
}>()
const emit = defineEmits<{ pick: [number]; fn: [] }>()
const allowed = computed(() => new Set(sourceKeys(props.model, !!props.fn).map((k) => k.code)))
const rows = computed(() => [
  [41, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, props.model === 'ak820' ? 76 : -1, -2],
  [53, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 45, 46, 42, props.model === 'ak820' ? 74 : 76],
  [43, 20, 26, 8, 21, 23, 28, 24, 12, 18, 19, 47, 48, 49, 75],
  [57, 4, 22, 7, 9, 10, 11, 13, 14, 15, 51, 52, 40, 78],
  [225, 29, 27, 6, 25, 5, 17, 16, 54, 55, 56, 229, 82, props.model === 'ak820' ? -1 : 77],
  [224, 227, 226, 44, 230, 0, 228, 80, 81, 79],
])
const widths: Record<number, number> = {
  42: 2,
  43: 1.5,
  49: 1.5,
  57: 1.75,
  40: 2.25,
  225: 2.25,
  229: 1.75,
  44: 6.25,
  224: 1.25,
  227: 1.25,
  226: 1.25,
  230: 1.25,
  228: 1.25,
}
const legend: Record<number, string> = {
  0: 'Fn',
  42: 'Back',
  224: 'Ctrl',
  225: 'Shift',
  226: 'Alt',
  227: 'Win',
  228: 'Ctrl',
  229: 'Shift',
  230: 'Alt',
}
</script>
<template>
  <div class="board" role="group" aria-label="75% 键位示意图" :style="{ '--glow': glow }">
    <div v-for="(row, i) of rows" :key="i" class="key-row">
      <template v-for="code of row" :key="code">
        <span v-if="code < 0" :class="{ knob: code === -2 }" aria-hidden="true" />
        <button
          v-else
          type="button"
          :style="{ flexGrow: widths[code] ?? 1 }"
          :aria-pressed="code === 0 ? !!fn : code === selected"
          :disabled="disabled || (code !== 0 && !allowed.has(code))"
          :aria-label="code === 0 ? 'Fn 组合' : keyName(code)"
          @click="code === 0 ? emit('fn') : emit('pick', code)"
        >
          {{ legend[code] ?? keyName(code) }}
        </button>
      </template>
    </div>
  </div>
</template>
<style scoped>
.board {
  width: min(100%, 620px, 41vh * 2.52);
  display: grid;
  grid-template-rows: repeat(6, minmax(0, 1fr));
  aspect-ratio: 2.52;
  gap: 1.35%;
  padding: 2%;
  box-sizing: border-box;
  border-radius: 14px;
  background: #222a35;
  box-shadow:
    inset 0 1px #526072,
    inset 0 -3px #161b25,
    0 6px 12px #0002;
  container-type: inline-size;
}
.key-row {
  display: flex;
  gap: 0.55%;
  min-height: 0;
}
.key-row:first-child {
  margin-bottom: 1%;
}
.key-row:first-child button:is(:first-child, :nth-child(5), :nth-child(9)) {
  margin-right: 1.7%;
}
.key-row > * {
  flex: 1 1 0;
  min-width: 0;
}
.knob {
  max-width: 6%;
  border-radius: 40%;
  background: radial-gradient(circle, #607080, #374457 52%, #1a1e27 56%, transparent 60%);
}
.key-row button {
  margin: 0;
  padding: 0;
  border-radius: 0.8cqw;
  border: 1px solid #ffffff15;
  background: #3b4759;
  color: var(--glow, #eef4fa);
  font:
    600 clamp(7px, 1.92cqw, 12px) 'Mouse UI Sans',
    sans-serif;
  cursor: pointer;
  box-shadow:
    0 2px 0 #131d28,
    inset 0 -2px #19233155;
}
.key-row button:disabled {
  cursor: default;
}
.key-row button:not(:disabled):hover {
  background: #5e718c;
}
.key-row button[aria-pressed='true'] {
  background: var(--mc-accent);
  color: white;
  border-color: white;
}
.key-row button:focus-visible {
  outline: 2px solid white;
  outline-offset: 1px;
}
</style>
