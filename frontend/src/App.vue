<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  Archive,
  BarChart3,
  ClipboardList,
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
}

function handleUnarchived() {
  currentViewRef.value?.refresh()
  statsViewRef.value?.refresh()
  activeTab.value = 'current'
}

async function handleRestored() {
  await Promise.all([
    fetchTemplates(),
    currentViewRef.value?.refresh(),
    statsViewRef.value?.refresh(),
    archivesViewRef.value?.refresh(),
    settingsViewRef.value?.refresh(),
  ])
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
  await Promise.all([dictStore.refreshDict(), fetchTemplates()])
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
        @template-saved="fetchTemplates"
      />
      <StatsView
        v-show="activeTab === 'stats'"
        ref="statsViewRef"
      />
      <ArchivesView
        v-show="activeTab === 'archives'"
        ref="archivesViewRef"
        @unarchived="handleUnarchived"
      />
      <TemplatesView
        v-show="activeTab === 'templates'"
        :templates="templates"
        @changed="fetchTemplates"
      />
      <SettingsView
        v-show="activeTab === 'settings'"
        ref="settingsViewRef"
        @restored="handleRestored"
      />
    </main>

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
