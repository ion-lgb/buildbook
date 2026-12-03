<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import {
  CheckCircle2,
  Cloud,
  CloudDownload,
  CloudUpload,
  Eye,
  EyeOff,
  RefreshCw,
  Save,
  ShieldAlert,
} from 'lucide-vue-next'
import { GetWebDAVRemoteStatus, TestWebDAVConnection } from '../../wailsjs/go/main/App'
import { model } from '../../wailsjs/go/models'
import { useToast } from '../composables/useToast'
import { useWebDAV } from '../composables/useWebDAV'

const toast = useToast()
const webdav = useWebDAV()

const form = reactive({
  enabled: false,
  endpoint: '',
  username: '',
  password: '',
  remoteDir: 'BuildBook',
  autoSync: false,
})

const showPassword = ref(false)
const saving = ref(false)
const testing = ref(false)
const checkingRemote = ref(false)
const remoteStatus = ref<model.WebDAVStatusDTO | null>(null)
const activePresetHint = ref('')

function hydrateForm(cfg: model.WebDAVConfigDTO) {
  form.enabled = Boolean(cfg.enabled)
  form.endpoint = cfg.endpoint || ''
  form.username = cfg.username || ''
  form.password = cfg.password || ''
  form.remoteDir = cfg.remoteDir || 'BuildBook'
  form.autoSync = Boolean(cfg.autoSync)
}

watch(
  () => webdav.state.config,
  (cfg) => {
    hydrateForm(cfg)
  },
  { immediate: true, deep: true }
)

function applyPreset(kind: 'jianguoyun' | 'nextcloud' | 'alist') {
  if (kind === 'jianguoyun') {
    form.endpoint = 'https://dav.jianguoyun.com/dav/'
    form.remoteDir = form.remoteDir || 'BuildBook'
    activePresetHint.value = '坚果云请在「安全选项 → 第三方应用管理」中生成专用应用密码，勿填登录密码。'
  } else if (kind === 'nextcloud') {
    form.endpoint = 'https://your-nextcloud-domain/remote.php/dav/files/用户名/'
    form.remoteDir = form.remoteDir || 'BuildBook'
    activePresetHint.value = 'Nextcloud / OwnCloud 请在 URL 末尾保留 /remote.php/dav/files/你的用户名/。'
  } else {
    form.endpoint = 'http://127.0.0.1:5244/dav/'
    form.remoteDir = form.remoteDir || 'BuildBook'
    activePresetHint.value = 'Alist / 群晖 NAS 请开启 WebDAV 服务并填写对应 /dav 地址与有写入权限的目录。'
  }
}

function buildConfigDTO(): model.WebDAVConfigDTO {
  return new model.WebDAVConfigDTO({
    enabled: form.enabled,
    endpoint: form.endpoint.trim(),
    username: form.username.trim(),
    password: form.password,
    remoteDir: form.remoteDir.trim() || 'BuildBook',
    autoSync: form.autoSync,
  })
}

async function handleSave(silent = false): Promise<boolean> {
  saving.value = true
  try {
    await webdav.saveConfig(buildConfigDTO())
    if (!silent) {
      toast.success('WebDAV 配置已保存（本地独立存储，拉取云端不会被覆盖）')
    }
    return true
  } catch (err: any) {
    toast.error(err?.message || String(err))
    return false
  } finally {
    saving.value = false
  }
}

async function handleTest() {
  testing.value = true
  try {
    const status = await TestWebDAVConnection(buildConfigDTO())
    remoteStatus.value = status
    toast.success(status.message || 'WebDAV 连接测试成功')
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    testing.value = false
  }
}

async function handleRefreshRemote() {
  checkingRemote.value = true
  try {
    remoteStatus.value = await GetWebDAVRemoteStatus()
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    checkingRemote.value = false
  }
}

async function handleUpload() {
  const ok = await handleSave(true)
  if (!ok) return
  const res = await webdav.uploadNow(false, false)
  if (res?.success && res.remoteMeta) {
    remoteStatus.value = new model.WebDAVStatusDTO({
      connected: true,
      message: res.message,
      remoteExists: true,
      remoteMeta: res.remoteMeta,
      localOrderCount: res.remoteMeta.orderCount,
      localArchiveCount: res.remoteMeta.archiveCount,
    })
  }
}

async function handlePull() {
  const ok = await handleSave(true)
  if (!ok) return
  webdav.requestDownload()
}

function formatBytes(bytes?: number): string {
  const n = Number(bytes || 0)
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  return `${(n / (1024 * 1024)).toFixed(2)} MB`
}

onMounted(async () => {
  await webdav.loadConfig()
  hydrateForm(webdav.state.config)
})
</script>

<template>
  <div class="flex flex-col gap-4 overflow-y-auto">
    <!-- Connection Config Card -->
    <div class="rounded-xl border border-slate-200 bg-white p-5 shadow-sm dark:border-slate-800 dark:bg-slate-900">
      <div class="flex flex-wrap items-start justify-between gap-3 border-b border-slate-100 pb-4 dark:border-slate-800">
        <div class="flex items-start gap-3">
          <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-blue-50 text-blue-600 dark:bg-blue-950/60 dark:text-blue-400">
            <Cloud class="h-5 w-5" />
          </div>
          <div>
            <h2 class="text-sm font-semibold text-slate-900 dark:text-slate-100">
              WebDAV 多设备云同步
            </h2>
            <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
              支持坚果云、Nextcloud、Alist、群晖 NAS 等标准 WebDAV 网盘。拉取前自动本地备份，上传前校验哈希防止覆盖其他设备新数据。
            </p>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-1.5">
          <span class="text-[11px] text-slate-400 dark:text-slate-500">快捷模板：</span>
          <button
            type="button"
            class="rounded-md border border-slate-200 bg-slate-50 px-2.5 py-1 text-xs font-medium text-slate-700 hover:border-blue-300 hover:bg-blue-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:border-blue-600"
            @click="applyPreset('jianguoyun')"
          >
            坚果云
          </button>
          <button
            type="button"
            class="rounded-md border border-slate-200 bg-slate-50 px-2.5 py-1 text-xs font-medium text-slate-700 hover:border-blue-300 hover:bg-blue-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:border-blue-600"
            @click="applyPreset('nextcloud')"
          >
            Nextcloud
          </button>
          <button
            type="button"
            class="rounded-md border border-slate-200 bg-slate-50 px-2.5 py-1 text-xs font-medium text-slate-700 hover:border-blue-300 hover:bg-blue-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:border-blue-600"
            @click="applyPreset('alist')"
          >
            Alist / NAS
          </button>
        </div>
      </div>

      <div
        v-if="activePresetHint"
        class="mt-3 rounded-lg border border-blue-100 bg-blue-50/70 px-3 py-2 text-xs text-blue-800 dark:border-blue-900/60 dark:bg-blue-950/40 dark:text-blue-300"
      >
        {{ activePresetHint }}
      </div>

      <div class="mt-4 grid grid-cols-1 gap-3 md:grid-cols-2">
        <div class="md:col-span-2">
          <div class="grid grid-cols-1 gap-3 md:grid-cols-[1fr_200px]">
            <div>
              <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">
                WebDAV 服务器地址 (Endpoint)
              </label>
              <input
                v-model="form.endpoint"
                type="url"
                placeholder="https://dav.jianguoyun.com/dav/"
                class="w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm text-slate-900 focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100"
              />
            </div>
            <div>
              <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">
                远程目录名
              </label>
              <input
                v-model="form.remoteDir"
                type="text"
                placeholder="BuildBook"
                class="w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm text-slate-900 focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100"
              />
            </div>
          </div>
        </div>

        <div>
          <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">
            用户名 / 邮箱
          </label>
          <input
            v-model="form.username"
            type="text"
            autocomplete="off"
            placeholder="WebDAV 账号"
            class="w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm text-slate-900 focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100"
          />
        </div>

        <div>
          <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">
            密码 / 应用专用密码
          </label>
          <div class="relative">
            <input
              v-model="form.password"
              :type="showPassword ? 'text' : 'password'"
              autocomplete="off"
              placeholder="推荐使用网盘应用密码"
              class="w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 pr-9 text-sm text-slate-900 focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100"
            />
            <button
              type="button"
              class="absolute inset-y-0 right-0 flex items-center px-2.5 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200"
              @click="showPassword = !showPassword"
            >
              <EyeOff v-if="showPassword" class="h-4 w-4" />
              <Eye v-else class="h-4 w-4" />
            </button>
          </div>
        </div>
      </div>

      <!-- Options & Actions -->
      <div class="mt-4 flex flex-wrap items-center justify-between gap-3 border-t border-slate-100 pt-4 dark:border-slate-800">
        <div class="flex flex-wrap items-center gap-4 text-xs text-slate-700 dark:text-slate-300">
          <label class="inline-flex cursor-pointer items-center gap-2">
            <input
              v-model="form.enabled"
              type="checkbox"
              class="h-4 w-4 rounded border-slate-300 text-blue-600 focus:ring-blue-500 dark:border-slate-600 dark:bg-slate-800"
            />
            <span class="font-medium">启用 WebDAV 云同步（侧边栏显示快捷按钮）</span>
          </label>
          <label class="inline-flex cursor-pointer items-center gap-2">
            <input
              v-model="form.autoSync"
              type="checkbox"
              :disabled="!form.enabled"
              class="h-4 w-4 rounded border-slate-300 text-blue-600 focus:ring-blue-500 disabled:opacity-50 dark:border-slate-600 dark:bg-slate-800"
            />
            <span>增删改 / 归档后自动静默上传</span>
          </label>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <button
            type="button"
            :disabled="testing"
            class="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
            @click="handleTest"
          >
            <CheckCircle2 class="h-3.5 w-3.5" />
            {{ testing ? '测试中...' : '测试连接' }}
          </button>
          <button
            type="button"
            :disabled="saving"
            class="inline-flex items-center gap-1.5 rounded-lg border border-blue-200 bg-blue-50 px-3 py-1.5 text-xs font-medium text-blue-700 hover:bg-blue-100 disabled:opacity-50 dark:border-blue-900/60 dark:bg-blue-950/50 dark:text-blue-300"
            @click="handleSave(false)"
          >
            <Save class="h-3.5 w-3.5" />
            {{ saving ? '保存中...' : '保存配置' }}
          </button>
          <button
            type="button"
            :disabled="webdav.state.syncing"
            class="inline-flex items-center gap-1.5 rounded-lg bg-blue-600 px-3.5 py-1.5 text-xs font-medium text-white shadow-sm hover:bg-blue-700 disabled:opacity-50"
            @click="handleUpload"
          >
            <CloudUpload class="h-3.5 w-3.5" />
            {{ webdav.state.syncing ? '同步中...' : '上传到云端' }}
          </button>
          <button
            type="button"
            :disabled="webdav.state.syncing"
            class="inline-flex items-center gap-1.5 rounded-lg border border-emerald-300 bg-emerald-50 px-3.5 py-1.5 text-xs font-medium text-emerald-800 hover:bg-emerald-100 disabled:opacity-50 dark:border-emerald-900/60 dark:bg-emerald-950/50 dark:text-emerald-300"
            @click="handlePull"
          >
            <CloudDownload class="h-3.5 w-3.5" />
            从云端拉取
          </button>
        </div>
      </div>
    </div>

    <!-- Sync Status & Remote Snapshot Card -->
    <div class="rounded-xl border border-slate-200 bg-white p-4 shadow-sm dark:border-slate-800 dark:bg-slate-900">
      <div class="flex items-center justify-between">
        <h3 class="text-sm font-semibold text-slate-900 dark:text-slate-100">云端快照与最近同步状态</h3>
        <button
          type="button"
          :disabled="checkingRemote || !form.endpoint.trim()"
          class="inline-flex items-center gap-1 rounded-md border border-slate-200 px-2.5 py-1 text-xs text-slate-600 hover:bg-slate-50 disabled:opacity-50 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
          @click="handleRefreshRemote"
        >
          <RefreshCw class="h-3 w-3" :class="checkingRemote ? 'animate-spin' : ''" />
          检查云端快照
        </button>
      </div>

      <div class="mt-3 grid grid-cols-1 gap-3 md:grid-cols-2">
        <div class="rounded-lg border border-slate-200 bg-slate-50/70 p-3 text-xs dark:border-slate-800 dark:bg-slate-800/50">
          <div class="font-semibold text-slate-700 dark:text-slate-200">本机同步记录</div>
          <div v-if="webdav.state.config.lastSyncAt" class="mt-1.5 space-y-1 text-slate-600 dark:text-slate-300">
            <div>时间：<span class="tabular-nums font-medium">{{ webdav.state.config.lastSyncAt }}</span></div>
            <div>方式：{{ webdav.state.config.lastSyncAction === 'upload' ? '上传至云端' : '从云端拉取' }}</div>
            <div>结果：{{ webdav.state.config.lastSyncMessage }}</div>
          </div>
          <div v-else class="mt-1.5 text-slate-400 dark:text-slate-500">
            尚未执行过云端同步
          </div>
        </div>

        <div class="rounded-lg border border-slate-200 bg-slate-50/70 p-3 text-xs dark:border-slate-800 dark:bg-slate-800/50">
          <div class="font-semibold text-slate-700 dark:text-slate-200">云端快照信息</div>
          <div v-if="remoteStatus?.remoteMeta" class="mt-1.5 space-y-1 text-slate-600 dark:text-slate-300">
            <div>来源设备：<span class="font-medium">{{ remoteStatus.remoteMeta.hostname || '未知' }}</span> ({{ remoteStatus.remoteMeta.os }})</div>
            <div>更新时间：<span class="tabular-nums">{{ remoteStatus.remoteMeta.updatedAt }}</span></div>
            <div>
              内容统计：<span class="font-semibold text-blue-600 dark:text-blue-400">{{ remoteStatus.remoteMeta.orderCount }} 单</span> /
              {{ remoteStatus.remoteMeta.archiveCount }} 归档（{{ formatBytes(remoteStatus.remoteMeta.sizeBytes) }}）
            </div>
          </div>
          <div v-else-if="remoteStatus" class="mt-1.5 text-slate-500 dark:text-slate-400">
            {{ remoteStatus.message }}
          </div>
          <div v-else class="mt-1.5 text-slate-400 dark:text-slate-500">
            点击右上角「检查云端快照」或「测试连接」可查看云端设备来源与数据量
          </div>
        </div>
      </div>

      <div class="mt-3 flex items-center gap-2 text-[11px] text-slate-500 dark:text-slate-400">
        <ShieldAlert class="h-3.5 w-3.5 shrink-0 text-amber-500" />
        <span>
          安全提示：WebDAV 账号密码仅保存在本机 <code class="font-mono">webdav.json</code> 中，不会上传云端也不会被下拉数据覆盖。
        </span>
      </div>
    </div>
  </div>
</template>
