<script setup lang="ts">
import { computed, ref, nextTick, onBeforeUnmount } from 'vue'
import { NButton } from 'naive-ui'
import { fromCode, keys, macroIssue, type MacroEvent } from '../keyboard'

const steps = defineModel<MacroEvent[]>({ required: true })
const props = defineProps<{ delayAfter?: boolean }>()
const emit = defineEmits<{ recording: [value: boolean] }>()
const active = ref(false),
  capture = ref<HTMLDivElement>()
const manual = ref(4)
const warning = ref('')
const issue = computed(() => macroIssue(steps.value))
const held = new Set<number>()
const options = keys.filter((k) => k.code)
let last = 0
function clearSteps() {
  steps.value = []
  warning.value = ''
}
function record() {
  if (active.value || steps.value.length >= 96) return
  warning.value = ''
  active.value = true
  emit('recording', true)
  last = 0
  void nextTick(() => capture.value?.focus())
}
function stop() {
  if (!active.value) return
  for (const key of held) steps.value.push({ key, down: false, delay: 1 })
  held.clear()
  active.value = false
  emit('recording', false)
}
onBeforeUnmount(stop)
function event(e: KeyboardEvent) {
  if (!active.value) return
  e.stopPropagation()
  e.preventDefault()
  if (e.key === 'Escape') {
    stop()
    return
  }
  if (e.repeat || e.isComposing) return
  const key = fromCode(e.code),
    down = e.type === 'keydown'
  if (!key || !options.some((k) => k.code === key)) {
    warning.value = '已跳过无法识别的键'
    return
  }
  if (held.has(key) === down) return
  if (down && (steps.value.length + held.size + 2 > 96 || held.size >= 6)) {
    stop()
    return
  }
  if (down) held.add(key)
  else held.delete(key)
  const now = performance.now()
  const elapsed = last ? Math.max(1, Math.min(5000, Math.round(now - last))) : 1
  const previous = steps.value.at(-1)
  if (props.delayAfter && previous && last) previous.delay = elapsed
  steps.value.push({ key, down, delay: props.delayAfter ? 10 : elapsed })
  last = now
  if (steps.value.length === 96) stop()
}
function add() {
  steps.value.push({ key: manual.value, down: true, delay: 50 }, { key: manual.value, down: false, delay: 50 })
}
</script>
<template>
  <div class="editor">
    <div class="row">
      <NButton size="small" type="primary" secondary :disabled="active || steps.length >= 96" @click="record">
        开始录制
      </NButton>
      <select aria-label="手动添加的按键" v-model.number="manual" :disabled="active">
        <option v-for="k in options" :key="k.slot" :value="k.code">{{ k.name }}</option>
      </select>
      <NButton size="small" :disabled="active || steps.length > 94" @click="add">添加按键</NButton>
      <span class="stats">{{ steps.length }} / 96 步</span>
      <NButton
        text
        :disabled="active || !steps.length"
        @click="clearSteps"
      >
        清空
      </NButton>
    </div>
    <div
      v-if="active"
      class="capture"
      tabindex="0"
      ref="capture"
      @keydown="event"
      @keyup="event"
      @blur="stop"
      @click="stop"
    >
      正在录制 · 按 Esc 或点击此处停止
    </div>
    <p v-else>仅在录制框内捕获按键，失焦即停止。请勿录入密码。{{ delayAfter ? '延时为每步执行后等待的毫秒数。' : '每步延时单位为毫秒。' }}</p>
    <div v-if="steps.length" class="steps">
      <div v-for="(s, i) in steps" :key="i" class="step">
        <span>{{ i + 1 }}</span>
        <input
          type="number"
          :aria-label="'第 ' + (i + 1) + ' 步延时'"
          min="1"
          max="5000"
          v-model.number="s.delay"
          :disabled="active"
        />
        <select :aria-label="'第 ' + (i + 1) + ' 步动作'" v-model="s.down" :disabled="active">
          <option :value="true">按下</option>
          <option :value="false">抬起</option>
        </select>
        <select :aria-label="'第 ' + (i + 1) + ' 步按键'" v-model.number="s.key" :disabled="active">
          <option v-for="k in options" :key="k.slot" :value="k.code">{{ k.name }}</option>
        </select>
        <NButton text :disabled="active" :aria-label="'删除第 ' + (i + 1) + ' 步'" @click="steps.splice(i, 1)">
          删除
        </NButton>
      </div>
    </div>
    <p v-if="!active && (warning || (issue && steps.length))" class="issue" role="status">{{ warning || issue }}</p>
  </div>
</template>
<style scoped>
.editor {
  display: grid;
  gap: 10px;
}
.row,
.step {
  display: flex;
  align-items: center;
  gap: 10px;
}
.stats {
  margin-left: auto;
  font-variant-numeric: tabular-nums;
}
.capture {
  color: var(--mc-error);
  padding: 10px;
  text-align: center;
  background: var(--mc-hover);
  cursor: pointer;
  outline: 2px solid currentColor;
  border-radius: 5px;
}
p,
.stats {
  font-size: 12px;
  color: var(--mc-muted);
}
.issue {
  color: var(--mc-warning);
}
.steps {
  max-height: clamp(90px, 27vh, 220px);
  overflow: auto;
  scrollbar-width: thin;
}
.step {
  display: grid;
  grid-template-columns: 32px 90px 1fr 1fr 60px;
  padding: 4px 6px;
  border-top: 1px solid var(--mc-line);
}
.step span {
  text-align: center;
  color: var(--mc-muted);
}
</style>
