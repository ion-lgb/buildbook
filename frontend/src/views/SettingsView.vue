<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  Check,
  Database,
  Download,
  FolderOpen,
  Pencil,
  Search,
  Trash2,
  Upload,
  X,
} from 'lucide-vue-next'
import {
  BackupDatabase,
  DeleteDictItem,
  GetDataDir,
  ListDictItems,
  OpenDataDir,
  RestoreDatabase,
  UpdateDictItem,
} from '../../wailsjs/go/main/App'
import type { model } from '../../wailsjs/go/models'
import { useDictStore } from '../composables/useDictStore'
import { useToast } from '../composables/useToast'
import { HARDWARE_CATEGORIES, hardwareDictType } from '../utils/format'

const emit = defineEmits<{
  restored: []
}>()

const dictStore = useDictStore()
const toast = useToast()

const dataDir = ref('')
const selectedDictType = ref('all')
const searchQuery = ref('')
const dictItems = ref<model.DictItemDTO[]>([])
const loadingDict = ref(false)

const editingId = ref<number | null>(null)
const editingValue = ref('')
const pendingDelete = ref<model.DictItemDTO | null>(null)

const backingUp = ref(false)
const restoring = ref(false)
const showRestoreConfirm = ref(false)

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
  try {
    await UpdateDictItem(item.id, nextVal)
    editingId.value = null
    toast.success('词条已更新（如目标词条已存在则已自动合并频次）')
    await Promise.all([loadDict(), dictStore.refreshDict()])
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
  await loadDict()
})

defineExpose({
  refresh: loadDict,
})
</script>

<template>
  <div class="flex h-full flex-col gap-4 overflow-hidden p-4">
    <!-- Database Backup & Restore Card -->
    <div class="rounded-xl border border-slate-200 bg-white p-4 shadow-sm">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-start gap-3">
          <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-slate-100 text-slate-700">
            <Database class="h-5 w-5" />
          </div>
          <div>
            <h2 class="text-sm font-semibold text-slate-900">本地数据库与备份恢复（SQLite 单文件）</h2>
            <p class="mt-0.5 break-all text-xs text-slate-500">
              数据目录：<span class="font-mono text-slate-700">{{ dataDir || '加载中...' }}</span>
            </p>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <button
            type="button"
            class="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
            @click="handleOpenDataDir"
          >
            <FolderOpen class="h-3.5 w-3.5" />
            打开数据目录
          </button>
          <button
            type="button"
            :disabled="backingUp"
            class="inline-flex items-center gap-1.5 rounded-lg border border-blue-200 bg-blue-50 px-3 py-1.5 text-xs font-medium text-blue-700 hover:bg-blue-100 disabled:opacity-50"
            @click="handleBackup"
          >
            <Download class="h-3.5 w-3.5" />
            {{ backingUp ? '备份中...' : '备份数据库 (.db)' }}
          </button>
          <button
            type="button"
            :disabled="restoring"
            class="inline-flex items-center gap-1.5 rounded-lg border border-amber-300 bg-amber-50 px-3 py-1.5 text-xs font-medium text-amber-800 hover:bg-amber-100 disabled:opacity-50"
            @click="showRestoreConfirm = true"
          >
            <Upload class="h-3.5 w-3.5" />
            {{ restoring ? '恢复中...' : '从备份恢复' }}
          </button>
        </div>
      </div>
    </div>

    <!-- Dictionary Management Card -->
    <div class="flex flex-1 flex-col overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">
      <div class="border-b border-slate-200 px-4 py-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 class="text-sm font-semibold text-slate-900">联想词库纠错与管理</h2>
            <p class="mt-0.5 text-xs text-slate-500">
              修改错别字词条时，若目标正确词条已存在，系统会自动合并两者的使用频次
            </p>
          </div>
          <div class="relative w-64">
            <Search class="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
            <input
              v-model="searchQuery"
              type="text"
              placeholder="筛选词条关键词..."
              class="w-full rounded-md border border-slate-300 py-1.5 pl-8 pr-2.5 text-xs focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20"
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
                : 'bg-slate-100 text-slate-600 hover:bg-slate-200'
            "
            @click="selectTab(tab.key)"
          >
            {{ tab.label }}
          </button>
        </div>
      </div>

      <div class="flex-1 overflow-auto">
        <table class="w-full border-collapse text-left text-xs">
          <thead class="sticky top-0 bg-slate-100 text-slate-700 shadow-[inset_0_-1px_0_0_rgb(226,232,240)]">
            <tr>
              <th class="px-4 py-2.5 font-semibold w-[96px]">分类</th>
              <th class="px-4 py-2.5 font-semibold">词条内容</th>
              <th class="px-4 py-2.5 text-right font-semibold w-[90px]">使用次数</th>
              <th class="px-4 py-2.5 font-semibold w-[150px]">最近使用</th>
              <th class="px-4 py-2.5 text-center font-semibold w-[130px]">操作</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-200">
            <tr v-if="!loadingDict && filteredItems.length === 0">
              <td colspan="5" class="px-4 py-12 text-center text-sm text-slate-400">
                暂无匹配的词库词条
              </td>
            </tr>
            <tr v-for="item in filteredItems" :key="item.id" class="hover:bg-slate-50">
              <td class="whitespace-nowrap px-4 py-2.5">
                <span class="rounded bg-slate-100 px-2 py-0.5 text-[11px] font-medium text-slate-600">
                  {{ dictLabelMap[item.dictType] || item.dictType }}
                </span>
              </td>
              <td class="px-4 py-2">
                <div v-if="editingId === item.id" class="flex items-center gap-1.5">
                  <input
                    v-model="editingValue"
                    type="text"
                    class="w-full max-w-md rounded border border-blue-400 px-2 py-1 text-xs focus:outline-none focus:ring-2 focus:ring-blue-500/20"
                    @keydown.enter.prevent="saveEdit(item)"
                    @keydown.escape.prevent="editingId = null"
                  />
                  <button
                    type="button"
                    class="rounded bg-blue-600 p-1 text-white hover:bg-blue-700"
                    @click="saveEdit(item)"
                  >
                    <Check class="h-3.5 w-3.5" />
                  </button>
                  <button
                    type="button"
                    class="rounded border border-slate-300 p-1 text-slate-500 hover:bg-slate-100"
                    @click="editingId = null"
                  >
                    <X class="h-3.5 w-3.5" />
                  </button>
                </div>
                <span v-else class="font-medium text-slate-900">{{ item.value }}</span>
              </td>
              <td class="whitespace-nowrap px-4 py-2.5 text-right font-semibold text-slate-700 tabular-nums">
                {{ item.useCount }}
              </td>
              <td class="whitespace-nowrap px-4 py-2.5 text-slate-500 tabular-nums">
                {{ item.lastUsedAt }}
              </td>
              <td class="whitespace-nowrap px-4 py-2 text-center">
                <div class="inline-flex items-center gap-1">
                  <button
                    type="button"
                    class="inline-flex items-center gap-1 rounded px-2 py-1 text-slate-600 hover:bg-slate-100"
                    @click="startEdit(item)"
                  >
                    <Pencil class="h-3.5 w-3.5" />
                    纠错
                  </button>
                  <button
                    type="button"
                    class="inline-flex items-center gap-1 rounded px-2 py-1 text-rose-600 hover:bg-rose-50"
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
        <div class="w-full max-w-sm rounded-xl bg-white p-5 shadow-xl">
          <h3 class="text-base font-semibold text-slate-900">确认删除词条？</h3>
          <p class="mt-2 text-sm text-slate-600">
            将从联想词库中移除「{{ pendingDelete.value }}」，后续录入时不会再联想此词条（不影响已保存的装机单）。
          </p>
          <div class="mt-4 flex justify-end gap-2">
            <button
              type="button"
              class="rounded-md border border-slate-300 px-3.5 py-1.5 text-sm text-slate-700 hover:bg-slate-50"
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

    <!-- Restore Confirmation -->
    <Teleport to="body">
      <div
        v-if="showRestoreConfirm"
        class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4"
      >
        <div class="w-full max-w-md rounded-xl bg-white p-5 shadow-xl">
          <h3 class="text-base font-semibold text-slate-900">确认从备份恢复数据库？</h3>
          <p class="mt-2 text-sm leading-relaxed text-slate-600">
            恢复操作将用选定的备份文件覆盖当前所有装机记录、历史归档、模板和词库。建议在恢复前先点击「备份数据库」留存当前数据。
          </p>
          <div class="mt-4 flex justify-end gap-2">
            <button
              type="button"
              class="rounded-md border border-slate-300 px-3.5 py-1.5 text-sm text-slate-700 hover:bg-slate-50"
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
