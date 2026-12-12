import { computed, onBeforeUnmount, ref } from 'vue'
import type { MouseAPI, UpdateAction } from './types'

interface UpdateStatus {
  stage: 'idle' | 'checking' | 'current' | 'available' | 'downloading' | 'ready' | 'installing' | 'error'
  format: 'msi' | 'zip'
  latest: string
  notes: string
  error: string
  total: number
  received: number
}

// 只展示纯文本。发布说明中的链接、HTML 和图片没有执行或联网能力。
export function readableNotes(body: string) {
  return body.replace(/\[([^\]\n]+)\]\([^\n)]*\)/g, '$1').replace(/^#{1,6}\s+/gm, '')
    .replace(/\*\*|\x60/g, '').trim()
}

export function useSoftwareUpdate(api: MouseAPI) {
  const state = ref<UpdateStatus>({ stage: 'idle', format: 'zip', latest: '', notes: '', error: '', total: 0, received: 0 })
  const requesting = ref(false)
  const message = ref('')
  const hasUpdate = computed(() => ['available', 'downloading', 'ready'].includes(state.value.stage))
  const progress = computed(() => state.value.total > 0 ? Math.min(100, Math.floor(100 * state.value.received / state.value.total)) : 0)
  let timer: ReturnType<typeof setTimeout> | undefined
  let closed = false
  async function run(action: UpdateAction) {
    if (closed || requesting.value || !api.shell) return
    requesting.value = true
    clearTimeout(timer)
    message.value = ''
    try {
      const result = await api.shell(action)
      if (action !== 'openReleases') state.value = result as UpdateStatus
    } catch (e) {
      message.value = e instanceof Error ? e.message : String(e)
    } finally {
      requesting.value = false
      if (!closed && ['checking', 'downloading', 'installing'].includes(state.value.stage)) {
        timer = setTimeout(() => void run('updateStatus'), 350)
      }
    }
  }
  onBeforeUnmount(() => { closed = true; clearTimeout(timer) })
  return { state, hasUpdate, progress, requesting, message, run }
}
