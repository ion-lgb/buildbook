<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  AlertTriangle,
  Archive,
  BarChart3,
  ClipboardList,
  CloudDownload,
  CloudUpload,
  Layers,
  Monitor,
  Moon,
  Server,
  Settings,
  Sun,
  X,
} from 'lucide-vue-next'
import { ListTemplates } from '../wailsjs/go/main/App'
import type { model } from '../wailsjs/go/models'
import { useDictStore } from './composables/useDictStore'
import { useTheme } from './composables/useTheme'
import { useToast } from './composables/useToast'
import { useWebDAV } from './composables/useWebDAV'
import ArchivesView from './views/ArchivesView.vue'
import CurrentOrdersView from './views/CurrentOrdersView.vue'
import SettingsView from './views/SettingsView.vue'
import StatsView from './views/StatsView.vue'
import TemplatesView from './views/TemplatesView.vue'

type TabKey = 'current' | 'stats' | 'archives' | 'templates' | 'settings'

const activeTab = ref<TabKey>('current')
const activeOrderCount = ref(0)
const templates = ref<model.TemplateDTO[]>([])
const refreshSignal = ref(0)

const currentViewRef = ref<InstanceType<typeof CurrentOrdersView> | null>(null)
const statsViewRef = ref<InstanceType<typeof StatsView> | null>(null)
const archivesViewRef = ref<InstanceType<typeof ArchivesView> | null>(null)
const settingsViewRef = ref<InstanceType<typeof SettingsView> | null>(null)

const dictStore = useDictStore()
const toast = useToast()
const { themeMode, setTheme } = useTheme()
const webdav = useWebDAV()

const navItems: Array<{ key: TabKey; label: string; icon: any }> = [
  { key: 'current', label: '当前统计', icon: ClipboardList },
  { key: 'stats', label: '统计看板', icon: BarChart3 },
  { key: 'archives', label: '历史归档', icon: Archive },
  { key: 'templates', label: '配置模板', icon: Layers },
  { key: 'settings', label: '词库与备份', icon: Settings },
]

async function fetchTemplates() {
  try {
    templates.value = (await ListTemplates()) || []
  } catch (err: any) {
    toast.error(err?.message || String(err))
  }
}

function handleArchived() {
  archivesViewRef.value?.refresh()
  settingsViewRef.value?.refresh()
  statsViewRef.value?.refresh()
  webdav.scheduleAutoUpload()
}

function handleUnarchived() {
  currentViewRef.value?.refresh()
  statsViewRef.value?.refresh()
  activeTab.value = 'current'
  webdav.scheduleAutoUpload()
}

function handleDataMutated() {
  webdav.scheduleAutoUpload()
}

function handleTemplateChanged() {
  fetchTemplates()
  webdav.scheduleAutoUpload()
}

async function handleRestored() {
  await Promise.all([
    dictStore.refreshDict(),
    fetchTemplates(),
    currentViewRef.value?.refresh(),
    statsViewRef.value?.refresh(),
    archivesViewRef.value?.refresh(),
    settingsViewRef.value?.refresh(),
  ])
}

async function handleLocalRestore() {
  await handleRestored()
  webdav.scheduleAutoUpload()
}

async function handleImported() {
  await Promise.all([
    dictStore.refreshDict(),
    currentViewRef.value?.refresh(),
    statsViewRef.value?.refresh(),
    archivesViewRef.value?.refresh(),
    settingsViewRef.value?.refresh(),
  ])
  webdav.scheduleAutoUpload()
}

function handleReuseOrder(order: model.OrderDTO) {
  activeTab.value = 'current'
  nextTick(() => {
    currentViewRef.value?.openDuplicatePreset(order)
  })
}

watch(activeTab, (tab) => {
  if (tab === 'stats') {
    statsViewRef.value?.refresh()
  } else if (tab === 'settings') {
    settingsViewRef.value?.refresh()
  }
})

function handleGlobalKeydown(e: KeyboardEvent) {
  if ((e.metaKey || e.ctrlKey) && !e.shiftKey && !e.altKey && e.key.toLowerCase() === 'n') {
    e.preventDefault()
    activeTab.value = 'current'
    nextTick(() => {
      currentViewRef.value?.openCreate()
    })
  }
}

onMounted(async () => {
  window.addEventListener('keydown', handleGlobalKeydown)
  webdav.registerPullCallback(handleRestored)
  await Promise.all([dictStore.refreshDict(), fetchTemplates(), webdav.loadConfig()])
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleGlobalKeydown)
})
</script>

<template>
  <div class="flex h-screen w-screen overflow-hidden bg-slate-100 text-slate-900 dark:bg-slate-950 dark:text-slate-100">
    <!-- Left Sidebar -->
    <aside class="flex w-52 shrink-0 flex-col border-r border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-900">
      <div class="flex items-center gap-2.5 border-b border-slate-200 px-4 py-4 dark:border-slate-800">
        <div class="flex h-9 w-9 items-center justify-center rounded-lg bg-blue-600 text-white shadow-sm">
          <Server class="h-5 w-5" />
        </div>
        <div>
          <div class="text-sm font-bold tracking-tight text-slate-900 dark:text-slate-100">BuildBook</div>
          <div class="text-[11px] text-slate-500 dark:text-slate-400">服务器装机簿</div>
        </div>
      </div>

      <nav class="flex-1 space-y-1 p-2.5">
        <button
          v-for="item in navItems"
          :key="item.key"
          type="button"
          class="flex w-full items-center justify-between rounded-lg px-3 py-2.5 text-sm font-medium transition"
          :class="
            activeTab === item.key
              ? 'bg-blue-50 text-blue-700 dark:bg-blue-950/70 dark:text-blue-300'
              : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800 dark:hover:text-slate-100'
          "
          @click="activeTab = item.key"
        >
          <span class="flex items-center gap-2.5">
            <component
              :is="item.icon"
              class="h-4 w-4"
              :class="activeTab === item.key ? 'text-blue-600 dark:text-blue-400' : 'text-slate-400 dark:text-slate-500'"
            />
            {{ item.label }}
          </span>
          <span
            v-if="item.key === 'current' && activeOrderCount > 0"
            class="rounded-full px-2 py-0.5 text-[11px] font-semibold tabular-nums"
            :class="
              activeTab === 'current'
                ? 'bg-blue-600 text-white'
                : 'bg-slate-200 text-slate-700 dark:bg-slate-800 dark:text-slate-300'
            "
          >
            {{ activeOrderCount }}
          </span>
        </button>
      </nav>

      <div class="space-y-2.5 border-t border-slate-200 px-3 py-3 dark:border-slate-800">
        <!-- Quick WebDAV Sync Bar when enabled -->
        <div
          v-if="webdav.state.config.enabled"
          class="rounded-lg border border-blue-100 bg-blue-50/70 p-2 dark:border-blue-900/60 dark:bg-blue-950/40"
        >
          <div class="mb-1.5 flex items-center justify-between text-[11px] font-medium text-blue-800 dark:text-blue-300">
            <span>WebDAV 云同步</span>
            <span v-if="webdav.state.config.autoSync" class="rounded bg-blue-100 px-1 py-0.5 text-[10px] dark:bg-blue-900/70">
              自动
            </span>
          </div>
          <div class="grid grid-cols-2 gap-1">
            <button
              type="button"
              :disabled="webdav.state.syncing"
              class="inline-flex items-center justify-center gap-1 rounded bg-blue-600 py-1 text-[11px] font-medium text-white hover:bg-blue-700 disabled:opacity-50"
              @click="webdav.uploadNow(false, false)"
            >
              <CloudUpload class="h-3 w-3" />
              上传
            </button>
            <button
              type="button"
              :disabled="webdav.state.syncing"
              class="inline-flex items-center justify-center gap-1 rounded border border-emerald-300 bg-white py-1 text-[11px] font-medium text-emerald-700 hover:bg-emerald-50 disabled:opacity-50 dark:border-emerald-800 dark:bg-slate-800 dark:text-emerald-300 dark:hover:bg-emerald-950/60"
              @click="webdav.requestDownload()"
            >
              <CloudDownload class="h-3 w-3" />
              拉取
            </button>
          </div>
          <div
            v-if="webdav.state.config.lastSyncAt"
            class="mt-1 truncate text-[10px] text-slate-500 dark:text-slate-400"
            :title="webdav.state.config.lastSyncMessage"
          >
            {{ webdav.state.config.lastSyncAt.slice(5, 16) }} · {{ webdav.state.config.lastSyncAction === 'upload' ? '已上传' : '已拉取' }}
          </div>
        </div>

        <div class="grid grid-cols-3 gap-1 rounded-lg bg-slate-100 p-1 dark:bg-slate-800">
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1 rounded-md py-1 text-[11px] font-medium transition"
            :class="
              themeMode === 'light'
                ? 'bg-white text-slate-900 shadow-sm dark:bg-slate-700 dark:text-slate-100'
                : 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'
            "
            @click="setTheme('light')"
          >
            <Sun class="h-3 w-3" />
            浅色
          </button>
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1 rounded-md py-1 text-[11px] font-medium transition"
            :class="
              themeMode === 'dark'
                ? 'bg-white text-slate-900 shadow-sm dark:bg-slate-700 dark:text-slate-100'
                : 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'
            "
            @click="setTheme('dark')"
          >
            <Moon class="h-3 w-3" />
            深色
          </button>
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1 rounded-md py-1 text-[11px] font-medium transition"
            :class="
              themeMode === 'system'
                ? 'bg-white text-slate-900 shadow-sm dark:bg-slate-700 dark:text-slate-100'
                : 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'
            "
            @click="setTheme('system')"
          >
            <Monitor class="h-3 w-3" />
            自动
          </button>
        </div>

        <div class="px-1 text-[11px] text-slate-400 dark:text-slate-500">
          <div>⌘/Ctrl + N 快速新建单据</div>
          <div class="mt-0.5">⌘/Ctrl + Enter 保存表单</div>
        </div>
      </div>
    </aside>

    <!-- Main Content Viewport -->
    <main class="min-w-0 flex-1 overflow-hidden">
      <CurrentOrdersView
        v-show="activeTab === 'current'"
        ref="currentViewRef"
        :templates="templates"
        :refresh-signal="refreshSignal"
        @active-count-change="activeOrderCount = $event"
        @archived="handleArchived"
        @template-saved="handleTemplateChanged"
        @data-changed="handleDataMutated"
        @imported="handleImported"
      />
      <StatsView
        v-show="activeTab === 'stats'"
        ref="statsViewRef"
      />
      <ArchivesView
        v-show="activeTab === 'archives'"
        ref="archivesViewRef"
        @unarchived="handleUnarchived"
        @data-changed="handleDataMutated"
        @reuse-order="handleReuseOrder"
        @imported="handleImported"
      />
      <TemplatesView
        v-show="activeTab === 'templates'"
        :templates="templates"
        @changed="handleTemplateChanged"
      />
      <SettingsView
        v-show="activeTab === 'settings'"
        ref="settingsViewRef"
        @restored="handleLocalRestore"
        @data-changed="handleDataMutated"
      />
    </main>

    <!-- WebDAV Conflict Modal -->
    <Teleport to="body">
      <div
        v-if="webdav.state.conflictMessage"
        class="fixed inset-0 z-[80] flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-[1px]"
      >
        <div class="w-full max-w-md rounded-xl bg-white p-5 shadow-2xl ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-800">
          <div class="flex items-start gap-3">
            <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-amber-50 text-amber-600 dark:bg-amber-950/60 dark:text-amber-400">
              <AlertTriangle class="h-5 w-5" />
            </div>
            <div>
              <h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">检测到云端数据版本冲突</h3>
              <p class="mt-1.5 text-xs leading-relaxed text-slate-600 dark:text-slate-300">
                {{ webdav.state.conflictMessage }}
              </p>
            </div>
          </div>

          <div
            v-if="webdav.state.conflictMeta"
            class="mt-3 rounded-lg border border-slate-200 bg-slate-50 p-3 text-xs text-slate-600 dark:border-slate-800 dark:bg-slate-800/60 dark:text-slate-300"
          >
            <div>云端来源：<span class="font-semibold">{{ webdav.state.conflictMeta.hostname || '其他设备' }}</span> ({{ webdav.state.conflictMeta.os }})</div>
            <div>云端时间：{{ webdav.state.conflictMeta.updatedAt }}</div>
            <div>云端内容：{{ webdav.state.conflictMeta.orderCount }} 单 / {{ webdav.state.conflictMeta.archiveCount }} 归档</div>
          </div>

          <div class="mt-4 flex flex-wrap justify-end gap-2">
            <button
              type="button"
              class="rounded-md border border-slate-300 px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800"
              @click="webdav.dismissConflict()"
            >
              取消
            </button>
            <button
              type="button"
              :disabled="webdav.state.syncing"
              class="rounded-md border border-emerald-300 bg-emerald-50 px-3 py-1.5 text-xs font-medium text-emerald-800 hover:bg-emerald-100 disabled:opacity-50 dark:border-emerald-800 dark:bg-emerald-950/60 dark:text-emerald-300"
              @click="webdav.confirmDownload()"
            >
              改用从云端拉取
            </button>
            <button
              type="button"
              :disabled="webdav.state.syncing"
              class="rounded-md bg-amber-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-amber-700 disabled:opacity-50"
              @click="webdav.uploadNow(true, false)"
            >
              强制覆盖云端
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- WebDAV Pull Confirmation Modal -->
    <Teleport to="body">
      <div
        v-if="webdav.state.pullConfirmVisible"
        class="fixed inset-0 z-[80] flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-[1px]"
      >
        <div class="w-full max-w-md rounded-xl bg-white p-5 shadow-2xl ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-800">
          <h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">确认从 WebDAV 云端拉取数据？</h3>
          <p class="mt-2 text-sm leading-relaxed text-slate-600 dark:text-slate-300">
            拉取将用云端最新的 <code class="font-mono">buildbook.db</code> 替换本机数据。系统会在替换前自动为当前本机数据创建一份快照保存在 <code class="font-mono">backups/</code> 目录，您的 WebDAV 账号配置不会被覆盖。
          </p>
          <div class="mt-4 flex justify-end gap-2">
            <button
              type="button"
              class="rounded-md border border-slate-300 px-3.5 py-1.5 text-sm text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800"
              @click="webdav.state.pullConfirmVisible = false"
            >
              取消
            </button>
            <button
              type="button"
              :disabled="webdav.state.syncing"
              class="rounded-md bg-emerald-600 px-3.5 py-1.5 text-sm font-medium text-white hover:bg-emerald-700 disabled:opacity-50"
              @click="webdav.confirmDownload()"
            >
              {{ webdav.state.syncing ? '拉取中...' : '确认拉取并恢复' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Global Toast Stack -->
    <div class="pointer-events-none fixed right-4 top-4 z-[100] flex w-80 flex-col gap-2">
      <div
        v-for="t in toast.toasts"
        :key="t.id"
        class="pointer-events-auto flex items-start justify-between gap-2 rounded-lg border px-3.5 py-2.5 text-xs font-medium shadow-lg"
        :class="{
          'border-emerald-200 bg-emerald-50 text-emerald-900 dark:border-emerald-800 dark:bg-emerald-950/90 dark:text-emerald-100': t.type === 'success',
          'border-rose-200 bg-rose-50 text-rose-900 dark:border-rose-800 dark:bg-rose-950/90 dark:text-rose-100': t.type === 'error',
          'border-blue-200 bg-blue-50 text-blue-900 dark:border-blue-800 dark:bg-blue-950/90 dark:text-blue-100': t.type === 'info',
        }"
      >
        <span class="leading-relaxed break-all">{{ t.message }}</span>
        <button
          type="button"
          class="shrink-0 rounded p-0.5 opacity-60 hover:opacity-100"
          @click="toast.remove(t.id)"
        >
          <X class="h-3.5 w-3.5" />
        </button>
      </div>
    </div>
  </div>
</template>
