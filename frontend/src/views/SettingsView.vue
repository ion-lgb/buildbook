<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  BookOpen,
  Check,
  Cloud,
  Database,
  Download,
  FolderOpen,
  History,
  Pencil,
  RotateCcw,
  Search,
  Trash2,
  Upload,
  X,
} from 'lucide-vue-next'
import {
  BackupDatabase,
  DeleteDictItem,
  GetDataDir,
  ListAutoBackups,
  ListDictItems,
  OpenBackupsDir,
  OpenDataDir,
  RestoreDatabase,
  RestoreFromBackupPath,
  UpdateDictItemWithSync,
} from '../../wailsjs/go/main/App'
import type { model } from '../../wailsjs/go/models'
import WebDAVSyncCard from '../components/WebDAVSyncCard.vue'
import { useDictStore } from '../composables/useDictStore'
import { useToast } from '../composables/useToast'
import { HARDWARE_CATEGORIES, hardwareDictType } from '../utils/format'

const emit = defineEmits<{
  restored: []
  dataChanged: []
}>()

type SettingsSubTab = 'dict' | 'webdav' | 'backup'
const subTab = ref<SettingsSubTab>('dict')

const dictStore = useDictStore()
const toast = useToast()

const dataDir = ref('')
const selectedDictType = ref('all')
const searchQuery = ref('')
const dictItems = ref<model.DictItemDTO[]>([])
const loadingDict = ref(false)

const editingId = ref<number | null>(null)
const editingValue = ref('')
const syncHistoricalOrders = ref(true)
const pendingDelete = ref<model.DictItemDTO | null>(null)

const backingUp = ref(false)
const restoring = ref(false)
const showRestoreConfirm = ref(false)

const autoBackups = ref<model.BackupFileDTO[]>([])
const pendingAutoRestore = ref<model.BackupFileDTO | null>(null)

function formatFileSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
}

async function loadAutoBackups() {
  try {
    autoBackups.value = (await ListAutoBackups()) || []
  } catch {
    autoBackups.value = []
  }
}

const dictTabs = computed(() => {
  const tabs: Array<{ key: string; label: string }> = [
    { key: 'all', label: '全部' },
    { key: 'salesperson', label: '业务' },
    { key: 'customer', label: '客户' },
  ]
  for (const cat of HARDWARE_CATEGORIES) {
    tabs.push({ key: hardwareDictType(cat), label: cat })
  }
  return tabs
})

const dictLabelMap = computed(() => {
  const map: Record<string, string> = {
    salesperson: '业务',
    customer: '客户',
  }
  for (const cat of HARDWARE_CATEGORIES) {
    map[hardwareDictType(cat)] = cat
  }
  return map
})

const filteredItems = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return dictItems.value
  return dictItems.value.filter(
    (item) =>
      item.value.toLowerCase().includes(q) ||
      (dictLabelMap.value[item.dictType] || item.dictType).toLowerCase().includes(q)
  )
})

async function loadDict() {
  loadingDict.value = true
  try {
    dictItems.value = (await ListDictItems(selectedDictType.value)) || []
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    loadingDict.value = false
  }
}

function selectTab(key: string) {
  selectedDictType.value = key
  editingId.value = null
  loadDict()
}

function startEdit(item: model.DictItemDTO) {
  editingId.value = item.id
  editingValue.value = item.value
}

async function saveEdit(item: model.DictItemDTO) {
  const nextVal = editingValue.value.trim()
  if (!nextVal) {
    toast.error('词条内容不能为空')
    return
  }
  const shouldSync = syncHistoricalOrders.value
  try {
    await UpdateDictItemWithSync(item.id, nextVal, shouldSync)
    editingId.value = null
    toast.success(
      shouldSync
        ? '词条已更新并同步修正历史装机单（如目标词条存在已自动合并）'
        : '词条已更新（如目标词条已存在则已自动合并频次）'
    )
    await Promise.all([loadDict(), dictStore.refreshDict()])
    if (shouldSync) {
      emit('restored')
    } else {
      emit('dataChanged')
    }
  } catch (err: any) {
    toast.error(err?.message || String(err))
  }
}

async function confirmDeleteDict() {
  if (!pendingDelete.value) return
  try {
    await DeleteDictItem(pendingDelete.value.id)
    toast.success(`已删除词条「${pendingDelete.value.value}」`)
    pendingDelete.value = null
    await Promise.all([loadDict(), dictStore.refreshDict()])
    emit('dataChanged')
  } catch (err: any) {
    toast.error(err?.message || String(err))
  }
}

async function handleOpenDataDir() {
  try {
    await OpenDataDir()
  } catch (err: any) {
    toast.error(err?.message || String(err))
  }
}

async function handleOpenBackupsDir() {
  try {
    await OpenBackupsDir()
  } catch (err: any) {
    toast.error(err?.message || String(err))
  }
}

async function confirmAutoRestore() {
  if (!pendingAutoRestore.value) return
  const target = pendingAutoRestore.value
  pendingAutoRestore.value = null
  restoring.value = true
  try {
    await RestoreFromBackupPath(target.path)
    toast.success(`已从快照「${target.name}」恢复数据库`)
    await Promise.all([loadDict(), loadAutoBackups(), dictStore.refreshDict()])
    emit('restored')
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    restoring.value = false
  }
}

async function handleBackup() {
  backingUp.value = true
  try {
    const path = await BackupDatabase()
    if (path) {
      toast.success(`数据库备份成功：${path}`)
    }
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    backingUp.value = false
  }
}

async function handleRestore() {
  showRestoreConfirm.value = false
  restoring.value = true
  try {
    const path = await RestoreDatabase()
    if (path) {
      toast.success('数据库恢复成功，已重新加载全部数据')
      await Promise.all([loadDict(), dictStore.refreshDict()])
      emit('restored')
    }
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    restoring.value = false
  }
}

onMounted(async () => {
  try {
    dataDir.value = await GetDataDir()
  } catch {
    dataDir.value = ''
  }
  await Promise.all([loadDict(), loadAutoBackups()])
})

defineExpose({
  refresh: async () => {
    await Promise.all([loadDict(), loadAutoBackups()])
  },
})
</script>

<template>
  <div class="flex h-full flex-col gap-4 overflow-hidden p-4">
    <!-- Settings Sub-Tabs -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="inline-flex rounded-xl border border-slate-200 bg-white p-1 shadow-sm dark:border-slate-800 dark:bg-slate-900">
        <button
          type="button"
          class="inline-flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 text-xs font-semibold transition"
          :class="
            subTab === 'dict'
              ? 'bg-blue-600 text-white shadow-sm'
              : 'text-slate-600 hover:text-slate-900 dark:text-slate-300 dark:hover:text-slate-100'
          "
          @click="subTab = 'dict'"
        >
          <BookOpen class="h-3.5 w-3.5" />
          词库纠错
        </button>
        <button
          type="button"
          class="inline-flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 text-xs font-semibold transition"
          :class="
            subTab === 'webdav'
              ? 'bg-blue-600 text-white shadow-sm'
              : 'text-slate-600 hover:text-slate-900 dark:text-slate-300 dark:hover:text-slate-100'
          "
          @click="subTab = 'webdav'"
        >
          <Cloud class="h-3.5 w-3.5" />
          WebDAV 云同步
        </button>
        <button
          type="button"
          class="inline-flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 text-xs font-semibold transition"
          :class="
            subTab === 'backup'
              ? 'bg-blue-600 text-white shadow-sm'
              : 'text-slate-600 hover:text-slate-900 dark:text-slate-300 dark:hover:text-slate-100'
          "
          @click="subTab = 'backup'"
        >
          <Database class="h-3.5 w-3.5" />
          本地备份与恢复
        </button>
      </div>
    </div>

    <!-- WebDAV Cloud Sync Panel -->
    <WebDAVSyncCard v-show="subTab === 'webdav'" class="flex-1" />

    <!-- Database Backup & Restore Card -->
    <div
      v-show="subTab === 'backup'"
      class="flex-1 overflow-y-auto rounded-xl border border-slate-200 bg-white p-4 shadow-sm dark:border-slate-800 dark:bg-slate-900"
    >
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-start gap-3">
          <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300">
            <Database class="h-5 w-5" />
          </div>
          <div>
            <h2 class="text-sm font-semibold text-slate-900 dark:text-slate-100">本地数据库与备份恢复（SQLite 单文件）</h2>
            <p class="mt-0.5 break-all text-xs text-slate-500 dark:text-slate-400">
              数据目录：<span class="font-mono text-slate-700 dark:text-slate-300">{{ dataDir || '加载中...' }}</span>
            </p>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <button
            type="button"
            class="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
            @click="handleOpenDataDir"
          >
            <FolderOpen class="h-3.5 w-3.5" />
            打开数据目录
          </button>
          <button
            type="button"
            :disabled="backingUp"
            class="inline-flex items-center gap-1.5 rounded-lg border border-blue-200 bg-blue-50 px-3 py-1.5 text-xs font-medium text-blue-700 hover:bg-blue-100 disabled:opacity-50 dark:border-blue-900/60 dark:bg-blue-950/50 dark:text-blue-300 dark:hover:bg-blue-900/50"
            @click="handleBackup"
          >
            <Download class="h-3.5 w-3.5" />
            {{ backingUp ? '备份中...' : '备份数据库 (.db)' }}
          </button>
          <button
            type="button"
            :disabled="restoring"
            class="inline-flex items-center gap-1.5 rounded-lg border border-amber-300 bg-amber-50 px-3 py-1.5 text-xs font-medium text-amber-800 hover:bg-amber-100 disabled:opacity-50 dark:border-amber-900/60 dark:bg-amber-950/50 dark:text-amber-300 dark:hover:bg-amber-900/50"
            @click="showRestoreConfirm = true"
          >
            <Upload class="h-3.5 w-3.5" />
            {{ restoring ? '恢复中...' : '从备份恢复' }}
          </button>
        </div>
      </div>

      <!-- Recent Automatic Snapshots -->
      <div class="mt-3 border-t border-slate-100 pt-3 dark:border-slate-800">
        <div class="mb-2 flex items-center justify-between">
          <div class="flex items-center gap-1.5 text-xs font-medium text-slate-600 dark:text-slate-300">
            <History class="h-3.5 w-3.5 text-slate-400" />
            <span>归档前自动快照（默认保留最近 15 份）</span>
          </div>
          <button
            type="button"
            class="text-xs font-medium text-blue-600 hover:underline dark:text-blue-400"
            @click="handleOpenBackupsDir"
          >
            打开备份目录
          </button>
        </div>

        <div v-if="autoBackups.length === 0" class="rounded-lg bg-slate-50 px-3 py-2 text-xs text-slate-400 dark:bg-slate-800/60 dark:text-slate-500">
          暂无自动备份快照（每次执行「归档」前会自动生成一份一致性数据库备份）
        </div>

        <div v-else class="max-h-36 divide-y divide-slate-100 overflow-y-auto rounded-lg border border-slate-200 bg-slate-50/50 dark:divide-slate-800 dark:border-slate-800 dark:bg-slate-800/40">
          <div
            v-for="bk in autoBackups"
            :key="bk.path"
            class="flex items-center justify-between gap-3 px-3 py-1.5 text-xs"
          >
            <div class="min-w-0 flex-1 truncate font-mono text-slate-700 dark:text-slate-200">{{ bk.name }}</div>
            <div class="shrink-0 text-slate-400 tabular-nums">{{ formatFileSize(bk.sizeBytes) }}</div>
            <div class="shrink-0 text-slate-400 tabular-nums">{{ bk.modTime }}</div>
            <button
              type="button"
              :disabled="restoring"
              class="inline-flex shrink-0 items-center gap-1 rounded border border-amber-200 bg-white px-2 py-0.5 text-[11px] font-medium text-amber-700 hover:bg-amber-50 disabled:opacity-50 dark:border-amber-900/60 dark:bg-slate-800 dark:text-amber-300 dark:hover:bg-amber-950/60"
              @click="pendingAutoRestore = bk"
            >
              <RotateCcw class="h-3 w-3" />
              恢复此快照
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Dictionary Management Card -->
    <div
      v-show="subTab === 'dict'"
      class="flex flex-1 flex-col overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm dark:border-slate-800 dark:bg-slate-900"
    >
      <div class="border-b border-slate-200 px-4 py-3 dark:border-slate-800">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 class="text-sm font-semibold text-slate-900 dark:text-slate-100">联想词库纠错与管理</h2>
            <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
              修改错别字词条时，若目标正确词条已存在，系统会自动合并两者的使用频次
            </p>
          </div>
          <div class="relative w-64">
            <Search class="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
            <input
              v-model="searchQuery"
              type="text"
              placeholder="筛选词条关键词..."
              class="w-full rounded-md border border-slate-300 bg-white py-1.5 pl-8 pr-2.5 text-xs text-slate-900 focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100 dark:placeholder-slate-500"
            />
          </div>
        </div>

        <div class="mt-3 flex flex-wrap gap-1.5">
          <button
            v-for="tab in dictTabs"
            :key="tab.key"
            type="button"
            class="rounded-md px-2.5 py-1 text-xs font-medium transition"
            :class="
              selectedDictType === tab.key
                ? 'bg-blue-600 text-white shadow-sm'
                : 'bg-slate-100 text-slate-600 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-slate-700'
            "
            @click="selectTab(tab.key)"
          >
            {{ tab.label }}
          </button>
        </div>
      </div>

      <div class="flex-1 overflow-auto">
        <table class="w-full border-collapse text-left text-xs">
          <thead class="sticky top-0 bg-slate-100 text-slate-700 shadow-[inset_0_-1px_0_0_rgb(226,232,240)] dark:bg-slate-800 dark:text-slate-200 dark:shadow-[inset_0_-1px_0_0_rgb(51,65,85)]">
            <tr>
              <th class="px-4 py-2.5 font-semibold w-[96px]">分类</th>
              <th class="px-4 py-2.5 font-semibold">词条内容</th>
              <th class="px-4 py-2.5 text-right font-semibold w-[90px]">使用次数</th>
              <th class="px-4 py-2.5 font-semibold w-[150px]">最近使用</th>
              <th class="px-4 py-2.5 text-center font-semibold w-[130px]">操作</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-200 dark:divide-slate-800">
            <tr v-if="!loadingDict && filteredItems.length === 0">
              <td colspan="5" class="px-4 py-12 text-center text-sm text-slate-400">
                暂无匹配的词库词条
              </td>
            </tr>
            <tr v-for="item in filteredItems" :key="item.id" class="hover:bg-slate-50 dark:hover:bg-slate-800/60">
              <td class="whitespace-nowrap px-4 py-2.5">
                <span class="rounded bg-slate-100 px-2 py-0.5 text-[11px] font-medium text-slate-600 dark:bg-slate-800 dark:text-slate-300">
                  {{ dictLabelMap[item.dictType] || item.dictType }}
                </span>
              </td>
              <td class="px-4 py-2">
                <div v-if="editingId === item.id" class="flex flex-wrap items-center gap-2">
                  <input
                    v-model="editingValue"
                    type="text"
                    class="w-full max-w-sm rounded border border-blue-400 bg-white px-2 py-1 text-xs focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-blue-600 dark:bg-slate-800 dark:text-slate-100"
                    @keydown.enter.prevent="saveEdit(item)"
                    @keydown.escape.prevent="editingId = null"
                  />
                  <label class="inline-flex cursor-pointer items-center gap-1 text-[11px] text-slate-600 dark:text-slate-300">
                    <input
                      v-model="syncHistoricalOrders"
                      type="checkbox"
                      class="h-3.5 w-3.5 rounded border-slate-300 text-blue-600 focus:ring-blue-500 dark:border-slate-600 dark:bg-slate-800"
                    />
                    <span>同步历史单</span>
                  </label>
                  <button
                    type="button"
                    class="rounded bg-blue-600 p-1 text-white hover:bg-blue-700"
                    @click="saveEdit(item)"
                  >
                    <Check class="h-3.5 w-3.5" />
                  </button>
                  <button
                    type="button"
                    class="rounded border border-slate-300 p-1 text-slate-500 hover:bg-slate-100 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
                    @click="editingId = null"
                  >
                    <X class="h-3.5 w-3.5" />
                  </button>
                </div>
                <span v-else class="font-medium text-slate-900 dark:text-slate-100">{{ item.value }}</span>
              </td>
              <td class="whitespace-nowrap px-4 py-2.5 text-right font-semibold text-slate-700 tabular-nums dark:text-slate-300">
                {{ item.useCount }}
              </td>
              <td class="whitespace-nowrap px-4 py-2.5 text-slate-500 tabular-nums dark:text-slate-400">
                {{ item.lastUsedAt }}
              </td>
              <td class="whitespace-nowrap px-4 py-2 text-center">
                <div class="inline-flex items-center gap-1">
                  <button
                    type="button"
                    class="inline-flex items-center gap-1 rounded px-2 py-1 text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800"
                    @click="startEdit(item)"
                  >
                    <Pencil class="h-3.5 w-3.5" />
                    纠错
                  </button>
                  <button
                    type="button"
                    class="inline-flex items-center gap-1 rounded px-2 py-1 text-rose-600 hover:bg-rose-50 dark:text-rose-400 dark:hover:bg-rose-950/50"
                    @click="pendingDelete = item"
                  >
                    <Trash2 class="h-3.5 w-3.5" />
                    删除
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Delete Dict Item Confirmation -->
    <Teleport to="body">
      <div
        v-if="pendingDelete"
        class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4"
      >
        <div class="w-full max-w-sm rounded-xl bg-white p-5 shadow-xl ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-800">
          <h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">确认删除词条？</h3>
          <p class="mt-2 text-sm text-slate-600 dark:text-slate-300">
            将从联想词库中移除「{{ pendingDelete.value }}」，后续录入时不会再联想此词条（不影响已保存的装机单）。
          </p>
          <div class="mt-4 flex justify-end gap-2">
            <button
              type="button"
              class="rounded-md border border-slate-300 px-3.5 py-1.5 text-sm text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800"
              @click="pendingDelete = null"
            >
              取消
            </button>
            <button
              type="button"
              class="rounded-md bg-rose-600 px-3.5 py-1.5 text-sm font-medium text-white hover:bg-rose-700"
              @click="confirmDeleteDict"
            >
              确认删除
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Auto Snapshot Restore Confirmation -->
    <Teleport to="body">
      <div
        v-if="pendingAutoRestore"
        class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4"
      >
        <div class="w-full max-w-md rounded-xl bg-white p-5 shadow-xl ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-800">
          <h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">确认恢复自动备份快照？</h3>
          <p class="mt-2 text-sm leading-relaxed text-slate-600 dark:text-slate-300">
            将使用快照 <span class="font-mono font-medium">{{ pendingAutoRestore.name }}</span>（{{ pendingAutoRestore.modTime }}）覆盖当前数据库，当前所有装机单、历史归档和词库将回到该快照时刻。
          </p>
          <div class="mt-4 flex justify-end gap-2">
            <button
              type="button"
              class="rounded-md border border-slate-300 px-3.5 py-1.5 text-sm text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800"
              @click="pendingAutoRestore = null"
            >
              取消
            </button>
            <button
              type="button"
              class="rounded-md bg-amber-600 px-3.5 py-1.5 text-sm font-medium text-white hover:bg-amber-700"
              @click="confirmAutoRestore"
            >
              确认恢复此快照
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Restore Confirmation -->
    <Teleport to="body">
      <div
        v-if="showRestoreConfirm"
        class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4"
      >
        <div class="w-full max-w-md rounded-xl bg-white p-5 shadow-xl ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-800">
          <h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">确认从备份恢复数据库？</h3>
          <p class="mt-2 text-sm leading-relaxed text-slate-600 dark:text-slate-300">
            恢复操作将用选定的备份文件覆盖当前所有装机记录、历史归档、模板和词库。建议在恢复前先点击「备份数据库」留存当前数据。
          </p>
          <div class="mt-4 flex justify-end gap-2">
            <button
              type="button"
              class="rounded-md border border-slate-300 px-3.5 py-1.5 text-sm text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800"
              @click="showRestoreConfirm = false"
            >
              取消
            </button>
            <button
              type="button"
              class="rounded-md bg-amber-600 px-3.5 py-1.5 text-sm font-medium text-white hover:bg-amber-700"
              @click="handleRestore"
            >
              选择备份文件并恢复
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
