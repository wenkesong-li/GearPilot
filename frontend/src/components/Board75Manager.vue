<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NButton, NModal } from 'naive-ui'
import { keyName, macroIssue, type MacroEvent } from '../keyboard'
import {
  boards,
  boardPages,
  colors,
  sourceKeys,
  swatches,
  targets,
  type Board,
  type BoardCommand,
  type BoardPage,
  type BoardReply,
} from '../board75'
import type { MouseAPI } from '../types'
import MacroEditor from './MacroEditor.vue'
import Board75Layout from './Board75Layout.vue'

const props = defineProps<{ api: MouseAPI; id: string; model: Board; stale: boolean }>()
const info = computed(() => boards[props.model])
const visible = ref(false)
const page = ref<BoardPage>('按键映射')
const source = ref(4)
const target = ref(5)
const steps = ref<MacroEvent[]>([])
const effect = ref(0)
const color = ref(6)
const brightness = ref(80)
const speed = ref(2)
const recording = ref(false)
const pending = ref(false)
const preview = ref<BoardReply>()
const outcome = ref('')
const error = ref('')
const acknowledged = ref(false)
const fn = computed(() => page.value === 'Fn 组合')
const isMacro = computed(() => page.value === '宏')
const isLight = computed(() => page.value === '灯光')
const options = computed(() => sourceKeys(props.model, fn.value))
const replace = computed(() => isMacro.value && props.model !== 'g75')
const label = computed(() => {
  if (isLight.value)
    return brightness.value
      ? info.value.effects[effect.value] + ' · ' + colors[color.value] + '色 · ' + brightness.value + '%'
      : '关闭背光'
  if (isMacro.value) return keyName(source.value) + ' · ' + steps.value.length + ' 步宏'
  return (fn.value ? 'Fn + ' : '') + keyName(source.value) + ' → ' + keyName(target.value)
})
const command = computed<BoardCommand>(() => {
  const model = props.model
  if (isLight.value)
    return {
      model,
      op: 'light',
      brightness: brightness.value,
      effect: effect.value,
      color: color.value,
      speed: speed.value,
    }
  if (isMacro.value)
    return { model, op: 'macro', key: source.value, steps: steps.value, replaceBank: replace.value }
  return { model, op: 'bind', key: source.value, target: target.value, fn: fn.value }
})
const blocked = computed(
  () => pending.value || props.stale || recording.value || (isMacro.value && !!macroIssue(steps.value)),
)
function invalidate() {
  preview.value = undefined
  acknowledged.value = false
  outcome.value = error.value = ''
}
watch([command, () => props.stale], invalidate, { deep: true, flush: 'sync' })
function open(next: BoardPage, key = source.value) {
  if (pending.value || recording.value) return
  invalidate()
  page.value = next
  source.value = options.value.some((k) => k.code === key) ? key : 4
  visible.value = true
}
defineExpose({ open })

async function submit() {
  if (blocked.value || !props.api.onboard) return
  const revision = preview.value?.revision
  if (revision && !acknowledged.value) return
  const id = props.id
  const request = JSON.stringify(command.value)
  pending.value = true
  error.value = outcome.value = ''
  try {
    const reply = await props.api.onboard(id, { ...command.value, revision })
    if (id !== props.id || request !== JSON.stringify(command.value) || props.stale) {
      invalidate()
      error.value = '设备或编辑内容有变化，请重新核对。'
    } else if (revision) {
      invalidate()
      outcome.value = reply.message
    } else {
      preview.value = reply
    }
  } catch (e) {
    invalidate()
    error.value = e instanceof Error ? e.message : String(e)
  } finally {
    pending.value = false
  }
}
</script>
<template>
  <NModal
    v-model:show="visible"
    preset="card"
    class="board-editor"
    :bordered="false"
    size="small"
    :title="info.name + ' · 板载管理'"
    :mask-closable="false"
    :closable="!pending"
    :close-on-esc="!pending && !recording"
  >
    <div class="workspace75">
      <nav aria-label="板载功能">
        <button
          v-for="item in boardPages"
          :key="item"
          :aria-pressed="page === item"
          :disabled="pending || recording"
          @click="open(item)"
        >
          {{ item }}
        </button>
        <small>{{ info.link }} · 试用</small>
      </nav>
      <fieldset :disabled="pending || !!preview">
        <Board75Layout
          v-if="!isMacro"
          :model="model"
          :fn="fn"
          :selected="isLight ? undefined : source"
          :disabled="isLight || pending || !!preview"
          :glow="isLight ? (brightness ? swatches[color] : '#717986') : undefined"
          @pick="source = $event"
          @fn="open('Fn 组合')"
        />
        <template v-if="isLight">
          <div class="light-row">
            <label
              >灯效<select v-model.number="effect">
                <option v-for="(name, i) in info.effects" :key="name" :value="i">{{ name }}</option>
              </select></label
            >
            <div class="swatches" role="group" aria-label="背光颜色">
              <button
                v-for="(c, i) in swatches"
                :key="c"
                :style="{ backgroundColor: c }"
                :aria-pressed="i === color"
                :aria-label="colors[i] + '色'"
                @click="color = i"
              />
            </div>
            <label
              >亮度<input v-model.number="brightness" type="range" min="0" max="100" step="5" />{{
                brightness
              }}%</label
            >
            <label v-if="effect || model === 'g75'"
              >速度<input v-model.number="speed" type="range" min="0" max="4" />{{ speed + 1 }}</label
            >
          </div>
        </template>
        <template v-else>
          <div class="fields">
            <label
              >{{ isMacro ? '触发键' : fn ? 'Fn +' : '原键' }}
              <select v-model.number="source" :disabled="recording">
                <option v-for="k in options" :key="k.code" :value="k.code">{{ k.name }}</option>
              </select>
            </label>
            <label v-if="!isMacro"
              >输出
              <select v-model.number="target">
                <option v-for="k in targets" :key="k.code" :value="k.code">{{ k.name }}</option>
              </select>
            </label>
            <small>{{ label }}</small>
          </div>
          <MacroEditor v-if="isMacro" v-model="steps" delay-after @recording="recording = $event" />
          <small v-if="isMacro && model !== 'f75'"
            >最短延时为 {{ model === 'g75' ? 4 : 10 }} 毫秒，低于此值会自动补足。</small
          >
          <small v-if="fn">按住物理 Fn 键时生效。固件保留的组合可能优先执行。</small>
          <small v-if="replace" class="warn">此型号会用当前宏替换整个板载宏库。请先备份旧宏。</small>
        </template>
      </fieldset>
      <div v-if="preview" class="review">
        <strong>{{ label }}</strong>
        <span>{{ preview.message }}</span>
        <label
          ><input type="checkbox" v-model="acknowledged" :disabled="pending" />已核对
          {{ info.name }} 和连接方式{{ replace ? '，同意覆盖整个宏库' : '' }}</label
        >
      </div>
      <p v-if="error || stale" role="alert" class="warn">{{ error || '读数已过期，请刷新设备。' }}</p>
      <p v-else-if="outcome" role="status">{{ outcome }}</p>
      <footer>
        <small v-if="!preview">设置将保存在键盘上。预览时会重新核对接口。</small>
        <NButton v-else size="small" :disabled="pending" @click="invalidate">返回编辑</NButton>
        <NButton
          type="primary"
          size="small"
          :loading="pending"
          :disabled="blocked || (!!preview && !acknowledged)"
          @click="submit"
        >
          {{ preview ? '确认写入' : '预览更改' }}
        </NButton>
      </footer>
    </div>
  </NModal>
</template>
<style scoped>
:global(.n-card.board-editor) {
  width: min(730px, calc(100vw - 32px));
  max-height: calc(100vh - 24px);
  overflow: auto;
  scrollbar-width: thin;
}
.workspace75 {
  display: grid;
  gap: 13px;
  color: var(--mc-ink);
  font-size: 13px;
}
nav,
.fields,
footer,
.light-row,
label,
.swatches {
  display: flex;
  align-items: center;
  gap: 9px;
  flex-wrap: wrap;
}
nav {
  gap: 18px;
  border-bottom: 1px solid var(--mc-line);
}
nav button {
  padding: 2px 2px 8px;
  font: inherit;
  color: var(--mc-muted);
  border: 0;
  border-bottom: 2px solid transparent;
  background: none;
  cursor: pointer;
}
nav button[aria-pressed='true'] {
  color: var(--mc-accent);
  border-color: currentColor;
  font-weight: 600;
}
nav small {
  margin-left: auto;
}
small {
  font-size: 12px;
  color: var(--mc-muted);
}
fieldset {
  display: grid;
  min-width: 0;
  border: 0;
  gap: 12px;
  padding: 0;
  margin: 0;
}
fieldset :deep(.board) {
  justify-self: center;
  width: min(98%, 600px, 86vh);
}
label {
  gap: 6px;
}
select {
  background: var(--mc-panel);
  color: var(--mc-ink);
  border: 1px solid var(--mc-border);
  border-radius: var(--mc-radius);
  padding: 6px;
  min-width: 95px;
}
.fields {
  gap: 18px;
}
.fields small {
  color: var(--mc-accent);
  font-weight: 600;
}
input {
  accent-color: var(--mc-accent);
}
input[type='range'] {
  width: 90px;
}
.light-row {
  gap: 15px;
  justify-content: center;
}
.swatches button {
  width: 18px;
  height: 18px;
  border: 1px solid #77859970;
  border-radius: 50%;
  cursor: pointer;
}
.swatches button[aria-pressed='true'] {
  outline: 2px solid var(--mc-accent);
  outline-offset: 2px;
}
.review {
  display: grid;
  gap: 7px;
  padding: 12px;
  background: var(--mc-rail);
  border-radius: var(--mc-radius);
}
footer {
  justify-content: space-between;
  padding-top: 12px;
  border-top: 1px solid var(--mc-line);
}
p {
  margin: 0;
  color: var(--mc-accent);
}
.warn {
  color: var(--mc-warning);
}
</style>
