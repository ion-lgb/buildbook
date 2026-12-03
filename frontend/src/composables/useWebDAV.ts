import { reactive } from 'vue'
import {
  GetWebDAVConfig,
  SaveWebDAVConfig,
  WebDAVDownload,
  WebDAVUpload,
} from '../../wailsjs/go/main/App'
import { model } from '../../wailsjs/go/models'
import { useToast } from './useToast'

const state = reactive<{
  config: model.WebDAVConfigDTO
  syncing: boolean
  loading: boolean
  conflictMeta: model.WebDAVRemoteMeta | null
  conflictMessage: string
  pullConfirmVisible: boolean
}>({
  config: new model.WebDAVConfigDTO({
    enabled: false,
    endpoint: '',
    username: '',
    password: '',
    remoteDir: 'BuildBook',
    autoSync: false,
    lastSyncAt: '',
    lastSyncAction: '',
    lastSyncMessage: '',
    lastRemoteHash: '',
  }),
  syncing: false,
  loading: false,
  conflictMeta: null,
  conflictMessage: '',
  pullConfirmVisible: false,
})

let autoTimer: number | undefined
let onPulledCallback: (() => Promise<void> | void) | null = null

export function useWebDAV() {
  const toast = useToast()

  function registerPullCallback(cb: () => Promise<void> | void) {
    onPulledCallback = cb
  }

  async function loadConfig() {
    state.loading = true
    try {
      state.config = await GetWebDAVConfig()
    } catch {
      // Ignore if backend not ready yet
    } finally {
      state.loading = false
    }
  }

  async function saveConfig(next: model.WebDAVConfigDTO): Promise<model.WebDAVConfigDTO> {
    const saved = await SaveWebDAVConfig(next)
    state.config = saved
    return saved
  }

  async function uploadNow(force = false, silent = false): Promise<model.WebDAVSyncResultDTO | null> {
    if (state.syncing) return null
    state.syncing = true
    try {
      const res = await WebDAVUpload(force)
      if (res.conflict) {
        state.conflictMeta = res.remoteMeta || null
        state.conflictMessage = res.message
        if (silent) {
          toast.info('WebDAV 自动同步检测到云端冲突，请在对话框中确认')
        }
        return res
      }
      state.conflictMeta = null
      state.conflictMessage = ''
      await loadConfig()
      if (!silent) {
        toast.success(res.message || '已上传到 WebDAV 云端')
      }
      return res
    } catch (err: any) {
      const msg = err?.message || String(err)
      toast.error(silent ? `WebDAV 自动同步失败：${msg}` : msg)
      return null
    } finally {
      state.syncing = false
    }
  }

  function requestDownload() {
    state.pullConfirmVisible = true
  }

  async function confirmDownload(): Promise<model.WebDAVSyncResultDTO | null> {
    if (state.syncing) return null
    state.pullConfirmVisible = false
    state.conflictMeta = null
    state.conflictMessage = ''
    state.syncing = true
    try {
      const res = await WebDAVDownload()
      await loadConfig()
      toast.success(res.message || '已从 WebDAV 云端拉取并恢复数据')
      if (onPulledCallback) {
        await onPulledCallback()
      }
      return res
    } catch (err: any) {
      toast.error(err?.message || String(err))
      return null
    } finally {
      state.syncing = false
    }
  }

  function dismissConflict() {
    state.conflictMeta = null
    state.conflictMessage = ''
  }

  function scheduleAutoUpload() {
    if (!state.config.enabled || !state.config.autoSync || !state.config.endpoint) {
      return
    }
    if (autoTimer) {
      window.clearTimeout(autoTimer)
    }
    autoTimer = window.setTimeout(() => {
      uploadNow(false, true)
    }, 1500)
  }

  return {
    state,
    registerPullCallback,
    loadConfig,
    saveConfig,
    uploadNow,
    requestDownload,
    confirmDownload,
    dismissConflict,
    scheduleAutoUpload,
  }
}
