<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NButton, NIcon, NInput, NModal } from 'naive-ui'
import { History, Pencil, Trash, RotateClockwise } from '@vicons/tabler'
import { currentValues, describe, restoreStatus, valuesKey } from '../profiles'
import { shortName } from '../model'
import type { MouseAPI, MouseDevice, MouseProfile, ProfileValues } from '../types'

const props = defineProps<{
  api: MouseAPI
  device: MouseDevice
  busy: boolean
  stale: boolean
  dirty: boolean
  restore: (deviceId: string, values: ProfileValues) => Promise<boolean>
}>()
const open = defineModel<boolean>('open', { required: true })
const rows = ref<MouseProfile[]>([])
const loading = ref(false), error = ref(''), notice = ref('')
const editing = ref<{ kind: 'saveProfile' | 'editProfile' | 'deleteProfile'; values: ProfileValues }>()
const note = ref('')
const current = computed(() => currentValues(props.device))
const existing = computed(() => rows.value.find(p => valuesKey(p) === valuesKey(current.value)))
const blocked = computed(() => loading.value || props.busy)
const canSave = computed(() => !props.stale && props.device.status === 'online' && !!(current.value.x || current.value.rate))
const date = new Intl.DateTimeFormat('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false })

function edit(kind: 'saveProfile' | 'editProfile' | 'deleteProfile', values: ProfileValues, text = '') {
  error.value = notice.value = ''
  note.value = text
  editing.value = { kind, values }
}
async function run(action: () => Promise<void>) {
  if (blocked.value) return
  error.value = notice.value = ''
  loading.value = true
  try { await action() }
  catch (e) { error.value = e instanceof Error ? e.message : String(e) }
  finally { loading.value = false }
}
function show() {
  rows.value = []
  editing.value = undefined
  open.value = true
  void run(async () => {
    rows.value = await props.api.history!(props.device.id, 'profiles')
  })
}
function commit() {
  const target = editing.value
  if (!target) return
  void run(async () => {
    const { kind, values } = target
    rows.value = await props.api.history!(props.device.id, kind, values, kind === 'deleteProfile' ? undefined : note.value.trim())
    editing.value = undefined
    notice.value = kind === 'deleteProfile' ? '已删除记录' : kind === 'editProfile' ? '备注已更新' : '当前配置已保存'
  })
}
function apply(p: MouseProfile) {
  if (props.stale || restoreStatus(props.device, p)) return
  void run(async () => {
    await props.restore(props.device.id, p)
    open.value = false
  })
}
watch(() => props.device.id, () => { open.value = false })
</script>

<template>
  <NButton text :disabled="busy || !api.history" @click="show">
    <template #icon><NIcon :component="History" :size="16"/></template>配置历史
  </NButton>
  <NModal v-model:show="open" preset="card" size="small" class="profile-modal" title="配置历史"
    :bordered="false" :closable="!loading" :close-on-esc="!loading" :mask-closable="!loading">
    <div class="current">
      <div class="summary"><strong class="ellipsis" :title="device.name">{{ shortName(device) }}</strong>
        <div class="numbers">{{ stale ? '请刷新设备' : describe(current) }}</div>
      </div>
      <NButton size="small" type="primary" :disabled="!canSave || blocked || !!editing"
        @click="edit(existing ? 'editProfile' : 'saveProfile', current, existing?.note)">
        {{ existing ? '备注当前配置' : '保存当前配置' }}
      </NButton>
    </div>
    <p v-if="dirty" class="warning">仅保存已生效的参数。恢复将替换尚未应用的输入。</p>
    <p v-if="stale" class="warning">读数已过期，关闭后刷新设备再恢复。</p>
    <p v-if="error" role="alert" class="warning">{{ error }}</p>
    <p v-if="notice" role="status" class="notice">{{ notice }}</p>
    <form v-if="editing" @submit.prevent="commit">
      <strong>{{ editing.kind === 'deleteProfile' ? '删除这条记录和备注？' : '配置备注' }}</strong>
      <p class="numbers">{{ describe(editing.values) }}</p>
      <NInput v-if="editing.kind !== 'deleteProfile'" v-model:value="note" :maxlength="80" show-count clearable
        :disabled="loading" :input-props="{ 'aria-label': '配置备注' }" placeholder="例如：日常办公、游戏、精细绘图"/>
      <p v-else>只删除本地记录，鼠标参数保持不变。</p>
      <div class="actions">
        <NButton size="small" :disabled="loading" @click="editing = undefined; error = ''">取消</NButton>
        <NButton size="small" attr-type="submit" :type="editing.kind === 'deleteProfile' ? 'error' : 'primary'" :loading="loading">
          {{ editing.kind === 'deleteProfile' ? '确认删除' : '保存' }}
        </NButton>
      </div>
    </form>
    <div v-else class="records">
      <div v-if="!rows.length && !error" class="empty">{{ loading ? '读取中…' : '暂无历史。保存当前配置，或调整 DPI、回报率后自动记录。' }}</div>
      <div v-for="p in rows" :key="valuesKey(p)" class="record">
        <div class="summary">
          <strong v-if="p.note" class="ellipsis" :title="p.note">{{ p.note }}</strong>
          <span class="numbers">{{ describe(p) }}</span>
          <small>{{ date.format(new Date(p.savedAt)) }}</small>
        </div>
        <NButton text title="编辑备注" :aria-label="'编辑备注 ' + describe(p)" :disabled="blocked" @click="edit('editProfile', p, p.note)"><NIcon :component="Pencil" :size="16"/></NButton>
        <NButton text title="删除记录" :aria-label="'删除记录 ' + describe(p)" :disabled="blocked" @click="edit('deleteProfile', p)"><NIcon :component="Trash" :size="16"/></NButton>
        <NButton class="restore" size="small" :disabled="blocked || stale || !!restoreStatus(device,p)" @click="apply(p)">
          <template v-if="!restoreStatus(device,p)" #icon><NIcon :component="RotateClockwise"/></template>
          {{ restoreStatus(device,p) || '恢复' }}
        </NButton>
      </div>
    </div>
    <template #footer><small>仅保存在本机 · 相同参数合并 · 保留所有带备注的配置及最近 30 条无备注记录</small></template>
  </NModal>
</template>

<style scoped>
:global(.n-card.profile-modal) { width: 580px; max-height: calc(100vh - 28px); overflow: auto; }
.current, .record, .actions { display: flex; align-items: center; gap: 16px; }
.current { background:var(--mc-hover); padding:12px 14px; border-radius:8px; }
.current .numbers { color:var(--mc-accent); }
.summary { flex:1; min-width:0; display:grid; gap:2px; }
.numbers { font-variant-numeric:tabular-nums; font-size:14px; }
small,.empty { color:var(--mc-muted); font-size:12px; }
.records { max-height:clamp(140px, calc(100vh - 250px), 360px); overflow-y:auto; scrollbar-width:thin; }
.record { padding:12px 4px; border-bottom:1px solid var(--mc-line); }
.record:last-child { border:0; }
.restore { min-width:106px; }
.empty { padding:30px 0; text-align:center; }
.warning,.notice { margin:10px 0 0; font-size:13px; color:var(--mc-warning); }
.notice { color:var(--mc-success); }
form { display:grid; gap:9px; padding:16px 0 0; }
.actions { justify-content:flex-end; gap:8px; }
</style>
