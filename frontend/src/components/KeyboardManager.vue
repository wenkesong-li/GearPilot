<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NModal, NButton, NSwitch } from 'naive-ui'
import KeyboardLayout from './KeyboardLayout.vue'
import MacroEditor from './MacroEditor.vue'
import type { MouseAPI, MouseDevice } from '../types'
import {
  pages,
  keys,
  cap,
  mods,
  fnValue,
  fnSlot,
  fnCombos,
  effects,
  rates,
  bindingName,
  different,
  macroIssue,
  type KeyboardState,
  type KeyboardPage,
  type KeyboardChange,
  type Light,
  type MacroEvent,
} from '../keyboard'

const props = defineProps<{ api: MouseAPI; device: MouseDevice; power: number | null }>()
const visible = ref(false),
  busy = ref(false),
  recording = ref(false)
const error = ref(''),
  notice = ref(''),
  page = ref<KeyboardPage>('按键映射')
const state = ref<KeyboardState>(),
  light = ref<Light>(),
  rate = ref(0)
const slot = ref(3),
  target = ref(3),
  mask = ref(0),
  fnChoice = ref(18)
const steps = ref<MacroEvent[]>([])
const colors = ref<number[]>([])
const brush = ref('#23b8ff')
const custom = computed(() => light.value?.effect === 4)
const painted = computed(() =>
  custom.value ? keys.filter((k) => colors.value[k.slot] !== state.value?.colors[k.slot]).length : 0,
)
const prompt = ref<{ label: string; change: KeyboardChange }>()
const verify = ref(false)
const original = computed(() => cap(slot.value))
const value = computed(() => state.value?.keys[slot.value] ?? original.value.value)
const mapped = computed(() => bindingName(value.value))
const fnKeys = computed(() => keys.filter((k) => state.value?.keys[k.slot] === fnValue))
const changed = computed(() => (state.value ? different(state.value) : []))
const chosen = computed(() => cap(target.value).value | (mask.value << 8))
const active = computed(() => state.value?.profiles[state.value.active - 1])
const blocked = computed(() => props.power === null || busy.value || !!error.value)
const rgb = computed({
  get: () => (custom.value ? brush.value : '#' + light.value!.rgb.map((x) => x.toString(16).padStart(2, '0')).join('')),
  set: (v: string) => {
    if (custom.value) {
      brush.value = v
      return
    }
    light.value!.random = false
    light.value!.rgb = [1, 3, 5].map((i) => parseInt(v.slice(i, i + 2), 16))
  },
})
const fnSlots = keys.filter((k) => fnCombos[k.label]).map((k) => k.slot)
const macroKeys = computed(() => keys.filter((k) => state.value && state.value.keys[k.slot]! >> 16 === 0x70))
function select(i: number) {
  slot.value = i
  const v = value.value
  const dest = keys.find((k) => k.value === v)
  const plain = v >> 16 === 0x20 && !(v & 0xf000) ? keys.find((k) => k.code && k.code === (v & 255)) : undefined
  target.value = dest?.slot ?? plain?.slot ?? i
  mask.value = !dest && plain ? (v >> 8) & 15 : 0
  const macro = v >> 16 === 0x70 && state.value?.macros[(v >> 8) & 255]
  steps.value = macro ? macro.map((s) => ({ ...s })) : []
}
function tab(p: KeyboardPage) {
  page.value = p
  notice.value = ''
  verify.value = false
  if (p === '宏' && slot.value === fnSlot) select(3)
}
function open(p: KeyboardPage, i = 3) {
  visible.value = true
  state.value = undefined
  prompt.value = undefined
  slot.value = i
  fnChoice.value = 18
  tab(p)
  void request()
}
defineExpose({ open })
watch(
  [light, rate, slot, target, mask, steps, colors],
  () => {
    notice.value = ''
  },
  { deep: true, flush: 'sync' },
)
watch(visible, (v) => {
  if (!v) {
    state.value = undefined
    steps.value = []
    prompt.value = undefined
  }
})
watch(
  () => props.power,
  (p) => {
    if (p === null && visible.value) {
      prompt.value = undefined
      error.value = '键盘暂时离线，请唤醒后重新读取。'
    }
  },
)

async function request(change?: KeyboardChange) {
  if (busy.value) return
  busy.value = true
  error.value = notice.value = ''
  const previous = state.value
  try {
    if (!props.api.keyboard) throw new Error('本机键盘服务不可用')
    const result = await props.api.keyboard(
      props.device.id,
      change && previous
        ? { ...change, revision: previous.revision, profile: change.op === 'switch' ? switchTo.value : previous.active }
        : { op: 'read' },
    )
    state.value = result
    const current = result.profiles[result.active - 1]!
    light.value = { ...current.light, rgb: [...current.light.rgb] }
    colors.value = [...result.colors]
    rate.value = current.rate
    select(slot.value)
    if (change) notice.value = '已读回确认 · 板载配置 ' + result.active
    else if (verify.value) {
      const match =
        result.active === 1 &&
        !different(result).length &&
        result.profiles.every((p, i) => p.light.effect === [5, 8, 3][i])
      notice.value = match ? '当前键位和三组灯效符合出厂值，其他项目未核对。' : '当前配置、键位或灯效与出厂值不同。'
    }
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  } finally {
    busy.value = false
    prompt.value = undefined
    verify.value = false
  }
}

const switchTo = ref(1)
function ask(change: KeyboardChange, label: string) {
  if (!blocked.value && !recording.value && state.value) {
    prompt.value = { change, label }
    notice.value = ''
  }
}
function switchProfile(i: number) {
  switchTo.value = i
  ask({ op: 'switch' }, '切换到配置 ' + i + '，同时启用该组按键、宏、灯光和回报率')
}
function bind(dest: number, mod = 0, events?: MacroEvent[]) {
  const desc = events
    ? '宏 · ' + events.length + ' 步'
    : dest < 0
      ? '原始键位'
      : bindingName(cap(dest).value | (mod << 8))
  ask(
    { op: 'bind', bind: { slot: slot.value, target: dest, mods: mod, steps: events } },
    original.value.name + ' → ' + desc,
  )
}
function openKey(i: number) {
  select(i)
  tab('按键映射')
}
function capsAsFn() {
  openKey(3)
  target.value = fnSlot
  mask.value = 0
}
function fnAction(i: number) {
  if (i === fnSlot) {
    openKey(i)
    return
  }
  if (fnSlots.includes(i)) fnChoice.value = i
}
function verifyReset() {
  verify.value = true
  void request()
}
function paint(i: number) {
  if (!custom.value || !state.value) return
  const value = parseInt(brush.value.slice(1), 16)
  colors.value[i] = colors.value[i] === value ? state.value.colors[i]! : value
}
function saveLight() {
  const l = light.value!
  const label = l.on ? '应用' + effects[l.effect] + '灯效 · 亮度 ' + l.brightness : '关闭背光'
  ask(
    { op: 'light', light: l, colors: custom.value ? colors.value : undefined },
    label + (painted.value ? ' · 修改 ' + painted.value + ' 个键的颜色' : ''),
  )
}
</script>

<template>
  <NModal
    v-model:show="visible"
    preset="card"
    size="small"
    class="keyboard-manager"
    title="MX 8.3 TKL · 键盘管理"
    :closable="!busy"
    :close-on-esc="!busy && !recording && !prompt"
    :mask-closable="false"
    :bordered="false"
  >
    <div class="manager">
      <nav class="tabs" aria-label="管理功能">
        <button
          v-for="p in pages"
          :key="p"
          :disabled="busy || recording || !!prompt"
          :aria-pressed="page === p"
          @click="tab(p)"
        >
          {{ p }}
        </button>
      </nav>
      <div v-if="prompt && state" class="confirm" role="alert">
        <strong>{{ prompt.label }}</strong>
        <p v-if="prompt.change.op !== 'switch'">将写入配置 {{ state.active }}，关闭软件后仍会保留。</p>
        <p>试用功能仅通过模拟写入测试。请先备份重要配置，写入期间不要切换设备或配置。</p>
        <div class="row end">
          <NButton size="small" :disabled="busy" @click="prompt = undefined">返回编辑</NButton>
          <NButton size="small" type="primary" :loading="busy" :disabled="blocked" @click="request(prompt.change)">
            确认写入
          </NButton>
        </div>
      </div>
      <div v-else-if="busy" class="loading" role="status">正在读取三组板载配置…</div>
      <template v-else-if="state && active && light && !error">
        <template v-if="page === '按键映射'">
          <div class="board">
            <KeyboardLayout :power="power" :selected="slot" :bindings="state.keys" interactive @pick="select" />
          </div>
          <div class="row">
            <strong>{{ original.name }}</strong>
            <span class="muted">当前为 {{ mapped }}</span>
            <span class="push muted">
              {{ changed.length ? '橙点标记已改键位 · ' + changed.length + ' 个' : '点击键帽选择要修改的键' }}
            </span>
          </div>
          <div class="row key-edit">
            <label>
              改为
              <select aria-label="目标按键" v-model.number="target" @change="mask = 0">
                <option v-for="k in keys" :key="k.slot" :value="k.slot">{{ k.name }}</option>
              </select>
            </label>
            <button
              v-for="(m, i) in mods"
              :key="m"
              class="option"
              :aria-pressed="!!(mask & (1 << i))"
              :disabled="!cap(target).code || cap(target).code >= 224"
              @click="mask ^= 1 << i"
            >
              {{ m }}
            </button>
            <NButton class="push" size="small" :disabled="blocked || value === original.value" @click="bind(-1)">
              还原此键
            </NButton>
            <NButton
              size="small"
              type="primary"
              :disabled="blocked || value === chosen || (value === fnValue && fnKeys.length < 2)"
              @click="bind(target, mask)"
            >
              应用映射
            </NButton>
          </div>
          <div class="row">
            <span v-if="value === fnValue && fnKeys.length < 2" class="warn">
              先把另一个键设为 Fn，才能更改最后一个 Fn。
            </span>
            <span v-else class="muted">组合键预览　{{ bindingName(chosen) }}</span>
            <NButton v-if="slot !== fnSlot" text type="primary" class="push" @click="tab('宏')">为此键设置宏</NButton>
          </div>
        </template>
        <template v-else-if="page === 'Fn 功能'">
          <div class="board">
            <KeyboardLayout
              :power="power"
              :selected="fnChoice"
              :marked="[...fnSlots, fnSlot]"
              interactive
              @pick="fnAction"
            />
          </div>
          <div class="row">
            <kbd>Fn</kbd>
            +
            <kbd>{{ cap(fnChoice).name }}</kbd>
            <strong>{{ fnCombos[cap(fnChoice).label] }}</strong>
            <span class="muted push">点选蓝框键查看原厂快捷功能</span>
          </div>
          <p>按住 Ctrl 再按 Fn 可锁定或解锁功能行，锁定时 Fn 亮红灯。此型号的官方配置未提供独立的 Fn 层编辑。</p>
          <div class="row wrap">
            <span class="muted">当前 Fn 位置</span>
            <NButton v-for="k in fnKeys" size="small" :key="k.slot" @click="openKey(k.slot)">{{ k.name }}</NButton>
            <NButton size="small" class="push" @click="openKey(fnSlot)">修改物理 Fn 键</NButton>
            <NButton size="small" type="primary" secondary @click="capsAsFn">
              将 Caps 设为 Fn
            </NButton>
          </div>
        </template>
        <template v-else-if="page === '灯光'">
          <div class="board">
            <KeyboardLayout
              :power="power"
              :light="light"
              :colors="colors"
              :interactive="custom && light.on"
              @pick="paint"
            />
          </div>
          <div class="row">
            <NSwitch aria-label="背光" v-model:value="light.on" />
            背光
            <select aria-label="灯效" v-model.number="light.effect" :disabled="!light.on">
              <option v-for="(name, i) in effects" :key="i" :value="i">{{ name }}</option>
            </select>
            <label v-if="light.effect === 6">
              <select aria-label="方向" v-model.number="light.direction">
                <option :value="0">向右</option>
                <option :value="1">向左</option>
              </select>
            </label>
            <label v-if="![3, 4, 7, 9].includes(light.effect)">
              <input type="checkbox" v-model="light.random" />
              多色
            </label>
            <template v-if="custom || (![7, 9].includes(light.effect) && (!light.random || light.effect === 3))">
              <input type="color" aria-label="灯光颜色" v-model="rgb" />
              <button
                v-for="c in ['#23b8ff', '#8752ed', '#f53462', '#ffaf38', '#15cc88']"
                :key="c"
                :aria-label="'选择颜色 ' + c"
                class="swatch"
                :style="{ background: c }"
                @click="rgb = c"
              />
            </template>
            <NButton
              class="push"
              size="small"
              type="primary"
              :disabled="blocked || (!painted && JSON.stringify(active.light) === JSON.stringify(light))"
              @click="saveLight"
            >
              应用灯光
            </NButton>
          </div>
          <div class="row">
            <label>
              亮度
              <input type="range" min="0" max="4" v-model.number="light.brightness" :disabled="!light.on" />
              {{ light.brightness }}
            </label>
            <label v-if="![3, 4, 11].includes(light.effect)">
              速度
              <input type="range" min="0" max="4" v-model.number="light.speed" :disabled="!light.on" />
              {{ light.speed }}
            </label>
            <span class="muted push">
              {{ custom ? '选颜色后点键帽，再点还原 · 已改 ' + painted + ' 键' : '静态预览' }}
            </span>
          </div>
        </template>
        <template v-else-if="page === '宏'">
          <div class="row">
            <label>
              触发键
              <select
                aria-label="宏触发键"
                :value="slot"
                :disabled="recording"
                @change="select(Number(($event.target as HTMLSelectElement).value))"
              >
                <option v-for="k in keys.filter((k) => k.slot !== fnSlot)" :key="k.slot" :value="k.slot">
                  {{ k.name }}{{ macroKeys.includes(k) ? ' · 已绑定' : '' }}
                </option>
              </select>
            </label>
            <span class="muted">当前为 {{ mapped }}</span>
            <NButton size="small" class="push" :disabled="blocked || recording || value >> 16 !== 0x70" @click="bind(-1)">
              解除绑定
            </NButton>
            <NButton
              size="small"
              type="primary"
              :disabled="
                blocked ||
                recording ||
                !!macroIssue(steps) ||
                state.macroLocked ||
                (value === fnValue && fnKeys.length < 2)
              "
              @click="bind(-1, 0, steps)"
            >
              保存并绑定
            </NButton>
          </div>
          <p v-if="state.macroLocked" class="warn">此配置包含无法识别的宏，已保护原数据。请使用 CHERRY Utility 管理。</p>
          <MacroEditor v-else v-model="steps" @recording="recording = $event" />
        </template>
        <template v-else-if="page === '板载配置'">
          <div class="slots">
            <div v-for="(p, i) in state.profiles" :key="i" class="profile" :class="{ current: i + 1 === state.active }">
              <i :style="{ background: ['#3895fc', '#21b87d', '#ffb42d'][i] }" />
              <strong>配置 {{ i + 1 }}</strong>
              <span>{{ p.light.on ? effects[p.light.effect] + ' · 亮度 ' + p.light.brightness : '背光关闭' }}</span>
              <span>{{ p.rate }} Hz</span>
              <span v-if="i + 1 === state.active" class="accent">正在使用</span>
              <NButton v-else size="small" :disabled="blocked" @click="switchProfile(i + 1)">
                切换到配置 {{ i + 1 }}
              </NButton>
            </div>
          </div>
          <div class="row">
            <strong>无线回报率</strong>
            <select v-model.number="rate" aria-label="无线回报率">
              <option v-for="hz in rates" :key="hz" :value="hz">{{ hz }} Hz</option>
            </select>
            <NButton
              type="primary"
              size="small"
              class="push"
              :disabled="blocked || active.rate === rate"
              @click="ask({ op: 'rate', rate }, '无线回报率调整为 ' + rate + ' Hz')"
            >
              应用回报率
            </NButton>
          </div>
          <p>每组配置独立保存按键、宏、灯光和回报率。按 Fn + Esc 切换后，请重新读取。</p>
        </template>
        <template v-else>
          <div class="row">
            <strong>还原当前配置的按键</strong>
            <span class="muted">{{ changed.length }} 个键位已更改</span>
            <NButton
              size="small"
              class="push"
              :disabled="blocked || !changed.length"
              @click="ask({ op: 'restoreKeys' }, '还原当前配置的 ' + changed.length + ' 个键位并解除宏绑定')"
            >
              还原全部键位
            </NButton>
          </div>
          <p>保留灯光、回报率、宏内容和另外两组板载配置。</p>
          <div class="factory">
            <strong>恢复出厂设置</strong>
            <p class="warn">此操作会重置键盘，可能清除三组自定义配置。请先用 CHERRY Utility 备份。</p>
            <div class="row">
              <kbd>Fn</kbd>
              +
              <kbd>Backspace</kbd>
              <span>在键盘上长按 5 秒，所有按键闪烁后松开。</span>
            </div>
            <div class="row">
              <p>软件仅核对重置后的读数。</p>
              <NButton class="push" size="small" :disabled="blocked" @click="verifyReset">已操作，核对读数</NButton>
            </div>
          </div>
        </template>
      </template>
      <div v-if="error" class="warn" role="alert">{{ error }}</div>
      <div v-if="notice" role="status" class="success">{{ notice }}</div>
      <div v-if="!prompt" class="row foot">
        <span>{{ state ? '板载配置 ' + state.active + ' · ' : '' }}2.4 GHz · 试用版</span>
        <NButton class="push" size="tiny" text :disabled="busy || recording" @click="request()">重新读取</NButton>
        <NButton size="small" :disabled="busy || recording" @click="visible = false">完成</NButton>
      </div>
    </div>
  </NModal>
</template>
<style scoped>
:global(.n-card.keyboard-manager) {
  width: min(750px, calc(100vw - 32px));
  max-height: calc(100vh - 24px);
  overflow-y: auto;
  scrollbar-width: thin;
}
.manager {
  display: grid;
  gap: 14px;
  font-size: 13px;
  color: var(--mc-ink);
  min-width: 0;
}
.tabs,
.row,
label {
  display: flex;
  align-items: center;
  gap: 10px;
}
.tabs {
  gap: 20px;
  border-bottom: 1px solid var(--mc-line);
}
.tabs button,
.option,
.swatch {
  cursor: pointer;
  background: transparent;
  color: var(--mc-muted);
  font: inherit;
  border: none;
}
.tabs button {
  padding: 0 0 8px;
  border-bottom: 2px solid transparent;
}
.tabs button:hover,
.tabs button[aria-pressed='true'],
.accent {
  color: var(--mc-accent);
  border-color: var(--mc-accent);
}
button:disabled {
  opacity: 0.55;
  cursor: default;
}
.board {
  display: flex;
  justify-content: center;
  height: clamp(142px, 36vh, 246px);
  margin: 0 0 4px;
}
.board svg {
  max-width: 100%;
}
.push {
  margin-left: auto;
}
.wrap {
  flex-wrap: wrap;
}
.end {
  justify-content: flex-end;
}
.muted,
p,
.foot {
  color: var(--mc-muted);
  font-size: 12px;
}
.warn {
  color: var(--mc-warning);
}
.success {
  color: var(--mc-success);
}
.foot {
  padding-top: 10px;
  border-top: 1px solid var(--mc-line);
}
.manager :deep(select),
.manager :deep(input[type='number']),
.option,
kbd {
  background: var(--mc-panel);
  border: 1px solid var(--mc-border);
  padding: 5px 8px;
  border-radius: var(--mc-radius);
  color: var(--mc-ink);
  font: inherit;
  min-width: 0;
}
kbd {
  padding: 3px 8px;
  border-bottom-width: 3px;
  font-weight: 600;
}
.option[aria-pressed='true'] {
  color: var(--mc-accent);
  border-color: currentColor;
  background: var(--mc-tint);
}
input {
  accent-color: var(--mc-accent);
}
input[type='color'] {
  width: 32px;
  height: 26px;
  cursor: pointer;
  padding: 0;
  background: none;
  border: 0;
}
.swatch {
  height: 17px;
  width: 17px;
  border-radius: 50%;
  padding: 0;
}
.manager :deep(:focus-visible) {
  outline: 2px solid var(--mc-accent);
  outline-offset: 2px;
}
.profile {
  display: grid;
  grid-template-columns: 12px 1fr 1.5fr 1fr 116px;
  align-items: center;
  gap: 14px;
  padding: 14px 12px;
  border-bottom: 1px solid var(--mc-line);
}
.profile i {
  width: 9px;
  height: 9px;
  border-radius: 50%;
}
.current {
  background: var(--mc-tint);
}
.factory,
.confirm {
  display: grid;
  gap: 16px;
  padding: 16px;
  background: var(--mc-rail);
  border-radius: var(--mc-radius);
}
.factory strong,
.confirm strong {
  font-size: 16px;
}
.loading {
  padding: 34px 0;
  text-align: center;
  color: var(--mc-muted);
}
@media (max-height: 535px) {
  .manager {
    gap: 8px;
  }
  .board {
    height: clamp(115px, 30vh, 160px);
  }
  .foot {
    padding-top: 6px;
  }
}
</style>
