<script setup lang="ts">
import { ref, useId } from 'vue'
import { keys, bindingName, type Cap, type Light } from '../keyboard'
const props = defineProps<{
  power: number | null
  interactive?: boolean
  selected?: number
  marked?: number[]
  bindings?: number[]
  light?: Light
  colors?: number[]
}>()
const emit = defineEmits<{ pick: [slot: number] }>()
const uid = useId()
const cursor = ref(props.selected ?? 0)
function title(k: Cap) {
  return props.bindings && props.bindings[k.slot] !== k.value
    ? k.name + ' · ' + bindingName(props.bindings[k.slot]!)
    : k.name
}
function tint(k: Cap) {
  const l = props.light
  if (!l) return
  if (!l.on) return { '--key': '#363944', '--edge': '#252832', '--legend': '#bfc2ca' }
  const rgb =
    l.effect === 4
      ? '#' + (props.colors?.[k.slot] ?? 0).toString(16).padStart(6, '0')
      : (l.random && l.effect !== 3) || [7, 9].includes(l.effect)
        ? 'hsl(' + Math.round(k.x / 2 + k.y / 5) + ' 90% 70%)'
        : 'rgb(' + l.rgb.join(',') + ')'
  return {
    '--edge': 'color-mix(in srgb, ' + rgb + ' ' + (25 + l.brightness * 18) + '%,#252832)',
    '--key': '#272b36',
    '--legend': 'color-mix(in srgb, ' + rgb + ' 45%,white)',
  }
}
function navigate(e: KeyboardEvent, k: Cap) {
  if (!props.interactive) return
  if (e.key === 'Enter' || e.key === ' ') {
    e.preventDefault()
    emit('pick', k.slot)
    return
  }
  if (!e.key.startsWith('Arrow')) return
  e.preventDefault()
  const dx = (key: Cap) => key.x + key.width / 2 - (k.x + k.width / 2)
  const dy = (key: Cap) => key.y - k.y
  const horizontal = ['ArrowLeft', 'ArrowRight'].includes(e.key)
  const sign = ['ArrowLeft', 'ArrowUp'].includes(e.key) ? -1 : 1
  const distance = (key: Cap) => Math.abs(dx(key)) + Math.abs(dy(key)) * 4
  const next = keys
    .filter((key) => (horizontal ? !dy(key) && dx(key) * sign > 0 : dy(key) * sign > 0))
    .sort((a, b) => distance(a) - distance(b))[0]
  if (next)
    (e.currentTarget as SVGGElement).ownerSVGElement
      ?.querySelector<SVGGElement>('[data-key="' + next.slot + '"]')
      ?.focus()
}
</script>

<template>
  <svg viewBox="0 0 704 264" :aria-hidden="!interactive" :role="interactive ? 'group' : undefined" aria-label="键盘布局">
    <defs>
      <linearGradient :id="uid + 'aluminium'" x2="0.85" y2="1">
        <stop stop-color="#e4e5e8" />
        <stop offset=".55" stop-color="#bcbfc6" />
        <stop offset="1" stop-color="#d3d4d8" />
      </linearGradient>
      <linearGradient :id="uid + 'cap'" x2="0" y2="1">
        <stop stop-color="white" stop-opacity=".23" />
        <stop offset=".85" stop-color="white" stop-opacity="0" />
        <stop offset="1" stop-color="#111420" stop-opacity=".08" />
      </linearGradient>
      <radialGradient :id="uid + 'dial'" cx=".3" cy=".2" r=".85">
        <stop stop-color="#666a71" />
        <stop offset=".8" stop-color="#292a30" />
        <stop offset="1" stop-color="#16161a" />
      </radialGradient>
    </defs>
    <rect x="8" y="11" width="688" height="251" rx="15" fill="#777b83" />
    <rect x="8" y="5" width="688" height="251" rx="15" :fill="'url(#' + uid + 'aluminium)'" stroke="#a6a8ae" />
    <rect x="18" y="15" width="668" height="231" rx="7" fill="#5a5d65" />
    <g transform="translate(24 19)">
      <g
        v-for="key in keys"
        :key="key.x + '-' + key.y"
        :transform="'translate(' + key.x + ' ' + key.y + ')'"
        :class="[key.tone, { pick: interactive, selected: selected === key.slot, marked: marked?.includes(key.slot) }]"
        :style="tint(key)"
        :role="interactive ? 'button' : undefined"
        :aria-label="title(key)"
        :tabindex="interactive ? (cursor === key.slot ? 0 : -1) : undefined"
        :data-key="key.slot"
        @focus="cursor = key.slot"
        @keydown="navigate($event, key)"
        @click="interactive && emit('pick', key.slot)"
      >
        <title v-if="interactive">{{ title(key) }}</title>
        <rect y="1" :width="key.width" height="33.5" rx="5" fill="var(--edge)" />
        <rect x="1" :width="key.width - 2" height="30.5" rx="4" fill="var(--key)" />
        <rect x="1" :width="key.width - 2" height="30.5" rx="4" :fill="'url(#' + uid + 'cap)'" />
        <text
          :x="key.width / 2"
          y="19"
          text-anchor="middle"
          :font-size="key.label.length > 1 ? 9.5 : 12"
          fill="var(--legend)"
        >
          {{ key.label === 'Space' ? '' : key.label }}
        </text>
        <circle
          v-if="bindings && bindings[key.slot] !== key.value"
          :cx="key.width - 6"
          cy="6"
          r="2.4"
          fill="#f59c24"
          stroke="#523311"
          stroke-width=".45"
        />
      </g>
      <rect x="550" width="66" height="35" rx="5" fill="#15171b" />
      <text x="583" y="19" font-size="15" text-anchor="middle" fill="#fff">{{ power == null ? '—' : power + '%' }}</text>
      <rect x="562" y="24" width="42" height="3" rx="1.5" fill="#42444d" />
      <rect
        v-if="power != null"
        x="562"
        y="24"
        :width="0.42 * power"
        height="3"
        rx="1.5"
        :fill="power <= 20 ? '#ffae76' : '#68dcb6'"
      />
      <circle cx="640" cy="18" r="17" :fill="'url(#' + uid + 'dial)'" stroke="#a8abb2" stroke-width="1.6" />
      <path d="M640 5v6" stroke="#f8f9fa" stroke-width="2" stroke-linecap="round" />
      <path d="M586 137h35" stroke="#44464e" stroke-width="6" stroke-linecap="round" />
      <circle cx="590" cy="137" r="2" :fill="power == null ? '#97989b' : '#78edbe'" />
    </g>
  </svg>
</template>

<style scoped>
svg {
  width: 100%;
  height: 100%;
  max-width: 755px;
  filter: drop-shadow(0 7px 6px #0d132222);
  font-family: 'Segoe UI', 'Microsoft YaHei UI', sans-serif;
  font-weight: 600;
}
.plain {
  --key: #edeef1;
  --edge: #acb0b6;
  --legend: #363943;
}
.slate {
  --key: #525660;
  --edge: #30323b;
  --legend: #fafafa;
}
.red {
  --key: #b92a45;
  --edge: #831b32;
  --legend: white;
}

.pick {
  cursor: pointer;
  outline: none;
}
.pick:hover rect:nth-of-type(2),
.marked rect:nth-of-type(2) {
  stroke: #53c5f8;
  stroke-width: 2.4;
}
.selected rect:nth-of-type(2),
.pick:focus-visible rect:nth-of-type(2) {
  stroke: #ffb32e;
  stroke-width: 3;
}
.pick:focus-visible {
  filter: drop-shadow(0 0 3px black);
}
.selected {
  --key: #15354f;
  --edge: #142839;
  --legend: white;
}
</style>
