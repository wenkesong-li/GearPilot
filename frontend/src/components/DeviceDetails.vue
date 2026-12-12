<script setup lang="ts">
import { computed } from 'vue'
import { NModal } from 'naive-ui'
import BrandIcon from './BrandIcon.vue'
import { deviceReport } from '../display'
import { statusLabel } from '../model'
import type { MouseDevice } from '../types'

const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ device: MouseDevice; updatedAt: string; stale: boolean }>()
const report = computed(() => deviceReport(props.device))
</script>

<template>
  <NModal v-model:show="open" preset="card" size="small" class="device-details" title="设备详情"
    :bordered="false" aria-label="设备详情" content-style="min-height:0; overflow:auto; overscroll-behavior:contain">
    <article tabindex="0" aria-label="设备信息" class="details-body">
      <header class="identity">
        <BrandIcon :vendor="device.vendor"/>
        <div><h2>{{ device.name }}</h2>
          <p>{{ report.vendor }} · {{ device.connection }} · {{ stale ? '上次读数' : statusLabel(device) }}</p>
        </div>
        <small>最后读取<br>{{ updatedAt }}</small>
      </header>
      <dl class="readings"><div v-for="r in report.readings" :key="r.title">
        <dt>{{ r.title }}</dt><dd>{{ r.value }}</dd><small>{{ r.detail }}</small>
      </div></dl>
      <dl class="fields"><div v-for="f in report.fields" :key="f.label">
        <dt>{{ f.label }}</dt><dd>{{ f.value }}</dd>
      </div></dl>
      <ul v-if="report.issues.length" class="messages issues" aria-label="读取提示">
        <li v-for="message in report.issues" :key="message">{{ message }}</li>
      </ul>
      <ul v-if="report.notes.length" class="messages" aria-label="设备说明">
        <li v-for="(note, i) in report.notes" :key="i">{{ note }}</li>
      </ul>
    </article>
  </NModal>
</template>

<style scoped>
:global(.n-card.device-details) { width:min(640px,calc(100vw - 24px)); max-height:calc(100vh - 24px); }
.details-body { color:var(--mc-text); overflow-wrap:anywhere; user-select:text; }
.identity { display:flex; align-items:center; gap:12px; }
.identity .brand-mark { flex:none; font-size:32px; }
.identity h2 { font-size:18px; line-height:1.3; }
.identity p, small, dt { color:var(--mc-muted); font-size:12px; }
.identity small { margin-left:auto; flex:none; text-align:right; }
.readings { display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); margin:14px 0 8px; padding:10px 0; background:var(--mc-rail); border-radius:var(--mc-radius); }
.readings > div { padding:0 12px; }
.readings > div + div { border-left:1px solid var(--mc-border); }
dd { margin:0; }
.readings dd { font-size:20px; font-weight:600; color:var(--mc-ink); font-variant-numeric:tabular-nums; }
.fields { margin:0; }
.fields > div { display:grid; grid-template-columns:90px minmax(0,1fr); gap:8px; padding:5px 0; align-items:baseline; }
.fields > div + div { border-top:1px solid var(--mc-line); }
.fields dd, .messages { font-size:13px; }
.messages { margin:8px 0 0; padding-left:17px; color:var(--mc-muted); white-space:pre-wrap; }
.issues { color:var(--mc-warning); }
</style>
