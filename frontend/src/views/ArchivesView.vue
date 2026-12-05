<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import {
  Check,
  ClipboardCopy,
  Copy,
  Download,
  Eye,
  FileText,
  Pencil,
  RotateCcw,
  Search,
  Upload,
  X,
} from 'lucide-vue-next'
import {
  DuplicateOrder,
  ExportArchiveToExcel,
  ExportMultipleArchivesToExcel,
  GetArchiveOrders,
  GetMultiArchiveOrders,
  ListArchives,
  PickAndPreviewExcelImport,
  RenameArchive,
  SearchArchivedOrders,
  UnarchiveBatch,
} from '../../wailsjs/go/main/App'
import { model } from '../../wailsjs/go/models'
import ExcelImportModal from '../components/ExcelImportModal.vue'
import FinanceReportModal from '../components/FinanceReportModal.vue'
import { useToast } from '../composables/useToast'
import { HARDWARE_CATEGORIES, formatMoney } from '../utils/format'
import {
  aggregateFinanceSummary,
  copyTextToClipboard,
  formatFinanceReport,
  formatSingleOrderText,
  type ReportOrderLike,
} from '../utils/report'

const emit = defineEmits<{
  unarchived: []
  dataChanged: []
  reuseOrder: [order: model.OrderDTO]
  imported: []
}>()

const toast = useToast()

const loading = ref(false)
const archives = ref<model.ArchiveDTO[]>([])
const summary = ref<model.SummaryDTO>(
  new model.SummaryDTO({ orderCount: 0, totalMachines: 0, totalAmount: 0 })
)

// Multi-batch selection
const selectedIds = ref<number[]>([])
const mergingExport = ref(false)

const allSelected = computed(
  () => archives.value.length > 0 && selectedIds.value.length === archives.value.length
)

function toggleSelectAll() {
  if (allSelected.value) {
    selectedIds.value = []
  } else {
    selectedIds.value = archives.value.map((a) => a.id)
  }
}

function toggleSelect(id: number) {
  const idx = selectedIds.value.indexOf(id)
  if (idx === -1) {
    selectedIds.value.push(id)
  } else {
    selectedIds.value.splice(idx, 1)
  }
}

// Inline rename
const renamingId = ref<number | null>(null)
const renamingName = ref('')

function startRename(archive: model.ArchiveDTO) {
  renamingId.value = archive.id
  renamingName.value = archive.name
}

async function saveRename(archive: model.ArchiveDTO) {
  const next = renamingName.value.trim()
  if (!next) {
    toast.error('归档名称不能为空')
    return
  }
  try {
    const updated = await RenameArchive(archive.id, next)
    renamingId.value = null
    if (detailArchive.value?.id === archive.id) {
      detailArchive.value = updated
    }
    toast.success('归档名称已更新')
    await fetchArchives()
    emit('dataChanged')
  } catch (err: any) {
    toast.error(err?.message || String(err))
  }
}

// Global cross-archive search
const searchFilter = reactive({
  keyword: '',
  startDate: '',
  endDate: '',
})
const searchActive = ref(false)
const searching = ref(false)
const searchOrders = ref<model.ArchivedOrderDTO[]>([])
const searchSummary = ref<model.SummaryDTO>(
  new model.SummaryDTO({ orderCount: 0, totalMachines: 0, totalAmount: 0 })
)

const hasSearchCriteria = computed(() =>
  Boolean(searchFilter.keyword.trim() || searchFilter.startDate || searchFilter.endDate)
)

async function runGlobalSearch() {
  if (!hasSearchCriteria.value) {
    searchActive.value = false
    searchOrders.value = []
    return
  }
  searching.value = true
  searchActive.value = true
  try {
    const res = await SearchArchivedOrders(
      new model.OrderFilter({
        keyword: searchFilter.keyword.trim(),
        salesperson: '',
        customer: '',
        startDate: searchFilter.startDate,
        endDate: searchFilter.endDate,
      })
    )
    searchOrders.value = res.orders || []
    searchSummary.value =
      res.summary || new model.SummaryDTO({ orderCount: 0, totalMachines: 0, totalAmount: 0 })
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    searching.value = false
  }
}

function clearGlobalSearch() {
  searchFilter.keyword = ''
  searchFilter.startDate = ''
  searchFilter.endDate = ''
  searchActive.value = false
  searchOrders.value = []
}

// Detail modal
const detailVisible = ref(false)
const detailArchive = ref<model.ArchiveDTO | null>(null)
const detailOrders = ref<model.OrderDTO[]>([])
const detailLoading = ref(false)

// Unarchive confirmation
const pendingUnarchive = ref<model.ArchiveDTO | null>(null)
const unarchiving = ref(false)

// Finance report modal
const reportModalVisible = ref(false)
const reportTitle = ref('财务结算汇报文本')
const reportText = ref('')
const reportTotals = reactive({
  totalMachines: 0,
  gpuMachines: 0,
  totalAmount: 0,
})

function showReportForOrders(title: string, list: ReportOrderLike[]) {
  if (list.length === 0) {
    toast.info('没有可汇总的装机记录')
    return
  }
  const agg = aggregateFinanceSummary(list)
  reportTitle.value = title
  reportText.value = formatFinanceReport(list)
  reportTotals.totalMachines = agg.totalMachines
  reportTotals.gpuMachines = agg.gpuMachines
  reportTotals.totalAmount = agg.totalAmount
  reportModalVisible.value = true
}

async function fetchArchives() {
  loading.value = true
  try {
    const res = await ListArchives()
    archives.value = res.archives || []
    summary.value =
      res.summary || new model.SummaryDTO({ orderCount: 0, totalMachines: 0, totalAmount: 0 })
    const validIds = new Set(archives.value.map((a) => a.id))
    selectedIds.value = selectedIds.value.filter((id) => validIds.has(id))
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    loading.value = false
  }
}

async function openDetail(archive: model.ArchiveDTO) {
  detailVisible.value = true
  detailLoading.value = true
  detailArchive.value = archive
  detailOrders.value = []
  try {
    const res = await GetArchiveOrders(archive.id)
    detailArchive.value = res.archive
    detailOrders.value = res.orders || []
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    detailLoading.value = false
  }
}

async function handleExportArchive(archive: model.ArchiveDTO) {
  try {
    const filePath = await ExportArchiveToExcel(archive.id)
    if (filePath) {
      toast.success(`已导出 Excel：${filePath}`)
    }
  } catch (err: any) {
    toast.error(err?.message || String(err))
  }
}

async function handleReportArchive(archive: model.ArchiveDTO) {
  try {
    const res = await GetArchiveOrders(archive.id)
    showReportForOrders(`财务汇报 · ${res.archive.name}`, res.orders || [])
  } catch (err: any) {
    toast.error(err?.message || String(err))
  }
}

async function handleMultiExport() {
  if (selectedIds.value.length === 0) return
  mergingExport.value = true
  try {
    const filePath = await ExportMultipleArchivesToExcel(selectedIds.value)
    if (filePath) {
      toast.success(`已合并导出 ${selectedIds.value.length} 个批次：${filePath}`)
    }
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    mergingExport.value = false
  }
}

async function handleMultiReport() {
  if (selectedIds.value.length === 0) return
  try {
    const orders = await GetMultiArchiveOrders(selectedIds.value)
    showReportForOrders(`合并财务汇报（${selectedIds.value.length} 个批次）`, orders || [])
  } catch (err: any) {
    toast.error(err?.message || String(err))
  }
}

const importModalVisible = ref(false)
const importPreview = ref<model.ExcelImportPreviewDTO | null>(null)
const pickingImport = ref(false)

async function openImportPicker() {
  pickingImport.value = true
  try {
    const prev = await PickAndPreviewExcelImport()
    if (prev.cancelled) {
      return
    }
    importPreview.value = prev
    importModalVisible.value = true
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    pickingImport.value = false
  }
}

async function handleImported() {
  importModalVisible.value = false
  importPreview.value = null
  await fetchArchives()
  emit('imported')
}

async function reuseHistoricalOrder(orderId: number) {
  try {
    const copy = await DuplicateOrder(orderId)
    detailVisible.value = false
    emit('reuseOrder', copy)
  } catch (err: any) {
    toast.error(err?.message || String(err))
  }
}

async function copyOrderText(order: model.OrderDTO | model.ArchivedOrderDTO) {
  try {
    await copyTextToClipboard(formatSingleOrderText(order))
    toast.success('已复制单行配置文本到剪贴板')
  } catch (err: any) {
    toast.error(err?.message || String(err))
  }
}

async function confirmUnarchive() {
  if (!pendingUnarchive.value) return
  unarchiving.value = true
  try {
    await UnarchiveBatch(pendingUnarchive.value.id)
    toast.success(`已撤销归档「${pendingUnarchive.value.name}」，记录已退回当前统计`)
    if (detailArchive.value?.id === pendingUnarchive.value.id) {
      detailVisible.value = false
    }
    pendingUnarchive.value = null
    await fetchArchives()
    if (searchActive.value) {
      await runGlobalSearch()
    }
    emit('unarchived')
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    unarchiving.value = false
  }
}

onMounted(() => {
  fetchArchives()
})

defineExpose({
  refresh: async () => {
    await fetchArchives()
    if (searchActive.value) {
      await runGlobalSearch()
    }
  },
})
</script>

<template>
  <div class="flex h-full flex-col gap-3 overflow-hidden p-4">
    <!-- Cumulative Historical Summary -->
    <div class="grid grid-cols-4 gap-3">
      <div class="rounded-xl border border-slate-200 bg-white px-4 py-2.5 shadow-sm dark:border-slate-800 dark:bg-slate-900">
        <div class="text-xs font-medium text-slate-500 dark:text-slate-400">历史归档批次数</div>
        <div class="mt-0.5 text-xl font-bold text-slate-900 tabular-nums dark:text-slate-100">
          {{ archives.length }} <span class="text-xs font-normal text-slate-400 dark:text-slate-500">批</span>
        </div>
      </div>
      <div class="rounded-xl border border-slate-200 bg-white px-4 py-2.5 shadow-sm dark:border-slate-800 dark:bg-slate-900">
        <div class="text-xs font-medium text-slate-500 dark:text-slate-400">历史累计总单数</div>
        <div class="mt-0.5 text-xl font-bold text-slate-900 tabular-nums dark:text-slate-100">
          {{ summary.orderCount }} <span class="text-xs font-normal text-slate-400 dark:text-slate-500">单</span>
        </div>
      </div>
      <div class="rounded-xl border border-slate-200 bg-white px-4 py-2.5 shadow-sm dark:border-slate-800 dark:bg-slate-900">
        <div class="text-xs font-medium text-slate-500 dark:text-slate-400">历史累计总台数</div>
        <div class="mt-0.5 text-xl font-bold text-slate-900 tabular-nums dark:text-slate-100">
          {{ summary.totalMachines }} <span class="text-xs font-normal text-slate-400 dark:text-slate-500">台</span>
        </div>
      </div>
      <div class="rounded-xl border border-emerald-100 bg-emerald-50/70 px-4 py-2.5 shadow-sm dark:border-emerald-900/60 dark:bg-emerald-950/40">
        <div class="text-xs font-medium text-emerald-700 dark:text-emerald-300">历史累计总金额</div>
        <div class="mt-0.5 text-xl font-bold text-emerald-700 tabular-nums dark:text-emerald-400">
          ¥ {{ formatMoney(summary.totalAmount) }}
        </div>
      </div>
    </div>

    <!-- Cross-Archive Global Search & Multi-Batch Actions -->
    <div class="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-200 bg-white px-3 py-2.5 shadow-sm dark:border-slate-800 dark:bg-slate-900">
      <div class="flex flex-wrap items-center gap-2 flex-1">
        <div class="relative min-w-[230px] flex-1 max-w-md">
          <Search class="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
          <input
            v-model="searchFilter.keyword"
            type="text"
            placeholder="跨全部历史归档搜索：业务 / 客户 / 硬件型号 / 批次名..."
            class="w-full rounded-md border border-slate-300 bg-white py-1.5 pl-8 pr-2.5 text-xs text-slate-900 placeholder-slate-400 focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100 dark:placeholder-slate-500"
            @keydown.enter.prevent="runGlobalSearch"
          />
        </div>
        <div class="flex items-center gap-1.5 text-xs text-slate-500 dark:text-slate-400">
          <span>日期</span>
          <input
            v-model="searchFilter.startDate"
            type="date"
            class="rounded-md border border-slate-300 bg-white px-2 py-1 text-xs text-slate-700 focus:border-blue-500 focus:outline-none dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
          />
          <span>至</span>
          <input
            v-model="searchFilter.endDate"
            type="date"
            class="rounded-md border border-slate-300 bg-white px-2 py-1 text-xs text-slate-700 focus:border-blue-500 focus:outline-none dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
          />
        </div>
        <button
          type="button"
          :disabled="!hasSearchCriteria || searching"
          class="rounded-md bg-blue-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-blue-700 disabled:opacity-50"
          @click="runGlobalSearch"
        >
          {{ searching ? '搜索中...' : '全局搜索' }}
        </button>
        <button
          v-if="searchActive || hasSearchCriteria"
          type="button"
          class="rounded-md px-2.5 py-1.5 text-xs font-medium text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800"
          @click="clearGlobalSearch"
        >
          返回批次列表
        </button>
      </div>

      <div class="flex items-center gap-2">
        <div v-if="!searchActive && selectedIds.length > 0" class="flex items-center gap-2">
          <span class="text-xs font-medium text-blue-700 dark:text-blue-400">已选 {{ selectedIds.length }} 批</span>
          <button
            type="button"
            class="inline-flex items-center gap-1 rounded-md border border-emerald-200 bg-emerald-50 px-2.5 py-1.5 text-xs font-medium text-emerald-800 hover:bg-emerald-100 dark:border-emerald-900/60 dark:bg-emerald-950/60 dark:text-emerald-300 dark:hover:bg-emerald-900/60"
            @click="handleMultiReport"
          >
            <FileText class="h-3.5 w-3.5" />
            合并财务汇报
          </button>
          <button
            type="button"
            :disabled="mergingExport"
            class="inline-flex items-center gap-1 rounded-md border border-blue-200 bg-blue-50 px-2.5 py-1.5 text-xs font-medium text-blue-700 hover:bg-blue-100 disabled:opacity-50 dark:border-blue-900/60 dark:bg-blue-950/60 dark:text-blue-300 dark:hover:bg-blue-900/60"
            @click="handleMultiExport"
          >
            <Download class="h-3.5 w-3.5" />
            {{ mergingExport ? '导出中...' : '合并导出 Excel' }}
          </button>
        </div>
        <button
          v-if="!searchActive"
          type="button"
          :disabled="pickingImport"
          class="inline-flex items-center gap-1 rounded-md border border-slate-300 bg-white px-2.5 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
          @click="openImportPicker"
        >
          <Upload class="h-3.5 w-3.5" />
          {{ pickingImport ? '读取中...' : '导入历史 Excel' }}
        </button>
      </div>
    </div>

    <!-- Global Search Results View -->
    <div
      v-if="searchActive"
      class="flex flex-1 flex-col overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm dark:border-slate-800 dark:bg-slate-900"
    >
      <div class="flex items-center justify-between border-b border-slate-200 bg-slate-50/70 px-4 py-2.5 dark:border-slate-800 dark:bg-slate-800/60">
        <div class="text-xs text-slate-600 dark:text-slate-300">
          全局检索结果：共 <span class="font-bold text-slate-900 dark:text-slate-100">{{ searchSummary.orderCount }}</span> 单 ·
          <span class="font-bold text-slate-900 dark:text-slate-100">{{ searchSummary.totalMachines }}</span> 台 · 合计
          <span class="font-bold text-blue-600 dark:text-blue-400">¥ {{ formatMoney(searchSummary.totalAmount) }}</span>
        </div>
        <button
          v-if="searchOrders.length > 0"
          type="button"
          class="inline-flex items-center gap-1 rounded-md border border-emerald-200 bg-emerald-50 px-2.5 py-1 text-xs font-medium text-emerald-800 hover:bg-emerald-100 dark:border-emerald-900/60 dark:bg-emerald-950/60 dark:text-emerald-300"
          @click="showReportForOrders('搜索结果财务汇报', searchOrders)"
        >
          <FileText class="h-3.5 w-3.5" />
          复制搜索结果财务汇报
        </button>
      </div>

      <div class="flex-1 overflow-auto">
        <table class="min-w-[1640px] w-full border-collapse text-left text-xs">
          <thead class="sticky top-0 z-10 bg-slate-100 text-slate-700 shadow-[inset_0_-1px_0_0_rgb(226,232,240)] dark:bg-slate-800 dark:text-slate-200 dark:shadow-[inset_0_-1px_0_0_rgb(51,65,85)]">
            <tr>
              <th class="border-r border-slate-200 px-2.5 py-2.5 font-semibold dark:border-slate-700">所属归档批次</th>
              <th class="border-r border-slate-200 px-2.5 py-2.5 font-semibold dark:border-slate-700">日期</th>
              <th class="border-r border-slate-200 px-2.5 py-2.5 font-semibold dark:border-slate-700">业务</th>
              <th class="border-r border-slate-200 px-2.5 py-2.5 font-semibold dark:border-slate-700">客户</th>
              <th
                v-for="cat in HARDWARE_CATEGORIES"
                :key="cat"
                class="border-r border-slate-200 px-2.5 py-2.5 font-semibold dark:border-slate-700"
              >
                {{ cat }}
              </th>
              <th class="border-r border-slate-200 px-2.5 py-2.5 text-right font-semibold dark:border-slate-700">台数</th>
              <th class="border-r border-slate-200 px-2.5 py-2.5 text-right font-semibold dark:border-slate-700">单台金额</th>
              <th class="border-r border-slate-200 px-2.5 py-2.5 text-right font-semibold dark:border-slate-700">金额</th>
              <th class="sticky right-0 z-20 bg-slate-100 px-2.5 py-2.5 text-center font-semibold dark:bg-slate-800">操作</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-200 dark:divide-slate-800">
            <tr v-if="!searching && searchOrders.length === 0">
              <td colspan="18" class="px-6 py-14 text-center text-sm text-slate-400">
                在所有历史归档中未找到匹配的装机记录
              </td>
            </tr>
            <tr v-for="o in searchOrders" :key="o.id" class="hover:bg-slate-50 dark:hover:bg-slate-800/60">
              <td class="whitespace-nowrap border-r border-slate-100 px-2.5 py-2 dark:border-slate-800">
                <span class="rounded bg-blue-50 px-2 py-0.5 text-[11px] font-medium text-blue-700 dark:bg-blue-950/70 dark:text-blue-300">
                  {{ o.archiveName }}
                </span>
              </td>
              <td class="whitespace-nowrap border-r border-slate-100 px-2.5 py-2 tabular-nums dark:border-slate-800 dark:text-slate-300">{{ o.orderDate }}</td>
              <td class="whitespace-nowrap border-r border-slate-100 px-2.5 py-2 font-medium text-slate-900 dark:border-slate-800 dark:text-slate-100">{{ o.salesperson }}</td>
              <td class="border-r border-slate-100 px-2.5 py-2 dark:border-slate-800 dark:text-slate-200">{{ o.customer }}</td>
              <td
                v-for="cat in HARDWARE_CATEGORIES"
                :key="cat"
                class="border-r border-slate-100 px-2.5 py-2 text-slate-700 dark:border-slate-800 dark:text-slate-300"
              >
                {{ o.hardwareSummary?.[cat] || '-' }}
              </td>
              <td class="whitespace-nowrap border-r border-slate-100 px-2.5 py-2 text-right font-semibold tabular-nums dark:border-slate-800 dark:text-slate-100">
                {{ o.machineQty }}
              </td>
              <td class="whitespace-nowrap border-r border-slate-100 px-2.5 py-2 text-right tabular-nums dark:border-slate-800 dark:text-slate-300">
                {{ formatMoney(o.unitAmount) }}
              </td>
              <td class="whitespace-nowrap border-r border-slate-100 px-2.5 py-2 text-right font-bold text-blue-600 tabular-nums dark:border-slate-800 dark:text-blue-400">
                {{ formatMoney(o.totalAmount) }}
              </td>
              <td class="sticky right-0 bg-white px-2 py-1.5 text-center dark:bg-slate-900">
                <div class="inline-flex items-center gap-1">
                  <button
                    type="button"
                    title="复用为新单"
                    class="rounded p-1 text-slate-500 hover:bg-blue-100 hover:text-blue-700 dark:text-slate-400 dark:hover:bg-blue-950/60 dark:hover:text-blue-400"
                    @click="reuseHistoricalOrder(o.id)"
                  >
                    <Copy class="h-3.5 w-3.5" />
                  </button>
                  <button
                    type="button"
                    title="复制配置文本"
                    class="rounded p-1 text-slate-500 hover:bg-emerald-100 hover:text-emerald-700 dark:text-slate-400 dark:hover:bg-emerald-950/60 dark:hover:text-emerald-400"
                    @click="copyOrderText(o)"
                  >
                    <ClipboardCopy class="h-3.5 w-3.5" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Archive Batches Table -->
    <div v-else class="flex-1 overflow-auto rounded-xl border border-slate-200 bg-white shadow-sm dark:border-slate-800 dark:bg-slate-900">
      <table class="w-full border-collapse text-left text-sm">
        <thead class="sticky top-0 z-10 bg-slate-100 text-xs font-semibold text-slate-700 shadow-[inset_0_-1px_0_0_rgb(226,232,240)] dark:bg-slate-800 dark:text-slate-200 dark:shadow-[inset_0_-1px_0_0_rgb(51,65,85)]">
          <tr>
            <th class="w-10 px-3 py-3 text-center">
              <input
                type="checkbox"
                :checked="allSelected"
                aria-label="全选归档批次"
                class="h-3.5 w-3.5 rounded border-slate-300 text-blue-600 focus:ring-blue-500 dark:border-slate-600 dark:bg-slate-800"
                @change="toggleSelectAll"
              />
            </th>
            <th class="px-4 py-3">归档名称</th>
            <th class="px-4 py-3">装机日期区间</th>
            <th class="px-4 py-3 text-right">单数</th>
            <th class="px-4 py-3 text-right">总台数</th>
            <th class="px-4 py-3 text-right">总金额</th>
            <th class="px-4 py-3">归档时间</th>
            <th class="px-4 py-3 text-center">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-200 dark:divide-slate-800">
          <tr v-if="!loading && archives.length === 0">
            <td colspan="8" class="px-6 py-16 text-center text-sm text-slate-400">
              暂无历史归档记录。在「当前统计」点击「归档并导出 Excel」后，结算批次将永久保存在这里。
            </td>
          </tr>
          <tr
            v-for="item in archives"
            :key="item.id"
            class="transition-colors hover:bg-slate-50 dark:hover:bg-slate-800/60"
          >
            <td class="px-3 py-3 text-center">
              <input
                type="checkbox"
                :checked="selectedIds.includes(item.id)"
                class="h-3.5 w-3.5 rounded border-slate-300 text-blue-600 focus:ring-blue-500 dark:border-slate-600 dark:bg-slate-800"
                @change="toggleSelect(item.id)"
              />
            </td>
            <td class="px-4 py-3 font-medium text-slate-900 dark:text-slate-100">
              <div v-if="renamingId === item.id" class="flex items-center gap-1.5">
                <input
                  v-model="renamingName"
                  type="text"
                  class="w-full max-w-xs rounded border border-blue-400 bg-white px-2 py-1 text-xs focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-blue-600 dark:bg-slate-800 dark:text-slate-100"
                  @keydown.enter.prevent="saveRename(item)"
                  @keydown.escape.prevent="renamingId = null"
                />
                <button
                  type="button"
                  class="rounded bg-blue-600 p-1 text-white hover:bg-blue-700"
                  @click="saveRename(item)"
                >
                  <Check class="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  class="rounded border border-slate-300 p-1 text-slate-500 hover:bg-slate-100 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
                  @click="renamingId = null"
                >
                  <X class="h-3.5 w-3.5" />
                </button>
              </div>
              <div v-else class="flex items-center gap-1.5">
                <button
                  type="button"
                  class="text-left hover:text-blue-600 hover:underline dark:hover:text-blue-400"
                  @click="openDetail(item)"
                >
                  {{ item.name }}
                </button>
                <button
                  type="button"
                  title="重命名归档"
                  class="rounded p-1 text-slate-400 hover:bg-slate-200/70 hover:text-slate-700 dark:hover:bg-slate-700 dark:hover:text-slate-200"
                  @click="startRename(item)"
                >
                  <Pencil class="h-3 w-3" />
                </button>
              </div>
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-xs text-slate-600 tabular-nums dark:text-slate-400">
              {{ item.startDate }} 至 {{ item.endDate }}
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-right text-slate-700 tabular-nums dark:text-slate-300">
              {{ item.orderCount }}
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-right font-medium text-slate-900 tabular-nums dark:text-slate-100">
              {{ item.totalMachines }}
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-right font-bold text-blue-600 tabular-nums dark:text-blue-400">
              ¥ {{ formatMoney(item.totalAmount) }}
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-xs text-slate-500 tabular-nums dark:text-slate-400">
              {{ item.archivedAt }}
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-center">
              <div class="inline-flex items-center gap-1.5">
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded-md border border-slate-200 bg-white px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                  @click="openDetail(item)"
                >
                  <Eye class="h-3.5 w-3.5" />
                  明细
                </button>
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded-md border border-emerald-200 bg-emerald-50 px-2.5 py-1 text-xs font-medium text-emerald-800 hover:bg-emerald-100 dark:border-emerald-900/60 dark:bg-emerald-950/50 dark:text-emerald-300 dark:hover:bg-emerald-900/50"
                  @click="handleReportArchive(item)"
                >
                  <FileText class="h-3.5 w-3.5" />
                  财务汇报
                </button>
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded-md border border-slate-200 bg-white px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                  @click="handleExportArchive(item)"
                >
                  <Download class="h-3.5 w-3.5" />
                  重导 Excel
                </button>
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded-md border border-amber-200 bg-amber-50 px-2.5 py-1 text-xs font-medium text-amber-800 hover:bg-amber-100 dark:border-amber-900/60 dark:bg-amber-950/50 dark:text-amber-300 dark:hover:bg-amber-900/50"
                  @click="pendingUnarchive = item"
                >
                  <RotateCcw class="h-3.5 w-3.5" />
                  撤销归档
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Archive Detail Modal -->
    <Teleport to="body">
      <div
        v-if="detailVisible && detailArchive"
        class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/45 p-5 backdrop-blur-[1px]"
      >
        <div class="flex h-[88vh] w-full max-w-[94vw] flex-col rounded-xl bg-white shadow-2xl ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-800">
          <div class="flex items-center justify-between border-b border-slate-200 px-5 py-3.5 dark:border-slate-800">
            <div>
              <h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">{{ detailArchive.name }}</h3>
              <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                {{ detailArchive.startDate }} 至 {{ detailArchive.endDate }} · 共
                {{ detailArchive.orderCount }} 单 · {{ detailArchive.totalMachines }} 台 · 合计 ¥{{
                  formatMoney(detailArchive.totalAmount)
                }}
              </p>
            </div>
            <div class="flex items-center gap-2">
              <button
                type="button"
                class="inline-flex items-center gap-1.5 rounded-md border border-emerald-200 bg-emerald-50 px-3 py-1.5 text-xs font-medium text-emerald-800 hover:bg-emerald-100 dark:border-emerald-900/60 dark:bg-emerald-950/50 dark:text-emerald-300"
                @click="showReportForOrders(`财务汇报 · ${detailArchive.name}`, detailOrders)"
              >
                <FileText class="h-3.5 w-3.5" />
                财务汇报
              </button>
              <button
                type="button"
                class="inline-flex items-center gap-1.5 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                @click="handleExportArchive(detailArchive)"
              >
                <Download class="h-3.5 w-3.5" />
                重新导出 Excel
              </button>
              <button
                type="button"
                class="inline-flex items-center gap-1.5 rounded-md border border-amber-300 bg-amber-50 px-3 py-1.5 text-xs font-medium text-amber-800 hover:bg-amber-100 dark:border-amber-900/60 dark:bg-amber-950/50 dark:text-amber-300"
                @click="pendingUnarchive = detailArchive"
              >
                <RotateCcw class="h-3.5 w-3.5" />
                撤销归档
              </button>
              <button
                type="button"
                class="rounded-md p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-600 dark:hover:bg-slate-800 dark:hover:text-slate-300"
                @click="detailVisible = false"
              >
                <X class="h-5 w-5" />
              </button>
            </div>
          </div>

          <div class="flex-1 overflow-auto p-4">
            <div v-if="detailLoading" class="py-12 text-center text-sm text-slate-400">
              正在加载装机明细...
            </div>
            <table v-else class="min-w-[1580px] w-full border-collapse text-left text-xs">
              <thead class="sticky top-0 bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-200">
                <tr>
                  <th class="border border-slate-200 px-2.5 py-2 font-semibold dark:border-slate-700">日期</th>
                  <th class="border border-slate-200 px-2.5 py-2 font-semibold dark:border-slate-700">业务</th>
                  <th class="border border-slate-200 px-2.5 py-2 font-semibold dark:border-slate-700">客户</th>
                  <th
                    v-for="cat in HARDWARE_CATEGORIES"
                    :key="cat"
                    class="border border-slate-200 px-2.5 py-2 font-semibold dark:border-slate-700"
                  >
                    {{ cat }}
                  </th>
                  <th class="border border-slate-200 px-2.5 py-2 text-right font-semibold dark:border-slate-700">台数</th>
                  <th class="border border-slate-200 px-2.5 py-2 text-right font-semibold dark:border-slate-700">单台金额</th>
                  <th class="border border-slate-200 px-2.5 py-2 text-right font-semibold dark:border-slate-700">金额</th>
                  <th class="border border-slate-200 px-2.5 py-2 text-center font-semibold dark:border-slate-700">操作</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="o in detailOrders" :key="o.id" class="hover:bg-slate-50 dark:hover:bg-slate-800/60">
                  <td class="whitespace-nowrap border border-slate-200 px-2.5 py-2 tabular-nums dark:border-slate-800 dark:text-slate-300">{{ o.orderDate }}</td>
                  <td class="whitespace-nowrap border border-slate-200 px-2.5 py-2 font-medium dark:border-slate-800 dark:text-slate-100">{{ o.salesperson }}</td>
                  <td class="border border-slate-200 px-2.5 py-2 dark:border-slate-800 dark:text-slate-200">{{ o.customer }}</td>
                  <td
                    v-for="cat in HARDWARE_CATEGORIES"
                    :key="cat"
                    class="border border-slate-200 px-2.5 py-2 text-slate-700 dark:border-slate-800 dark:text-slate-300"
                  >
                    {{ o.hardwareSummary?.[cat] || '-' }}
                  </td>
                  <td class="whitespace-nowrap border border-slate-200 px-2.5 py-2 text-right font-semibold tabular-nums dark:border-slate-800 dark:text-slate-100">
                    {{ o.machineQty }}
                  </td>
                  <td class="whitespace-nowrap border border-slate-200 px-2.5 py-2 text-right tabular-nums dark:border-slate-800 dark:text-slate-300">
                    {{ formatMoney(o.unitAmount) }}
                  </td>
                  <td class="whitespace-nowrap border border-slate-200 px-2.5 py-2 text-right font-bold text-blue-600 tabular-nums dark:border-slate-800 dark:text-blue-400">
                    {{ formatMoney(o.totalAmount) }}
                  </td>
                  <td class="whitespace-nowrap border border-slate-200 px-2 py-1.5 text-center dark:border-slate-800">
                    <div class="inline-flex items-center gap-1">
                      <button
                        type="button"
                        title="复用为新单"
                        class="rounded p-1 text-slate-500 hover:bg-blue-100 hover:text-blue-700 dark:text-slate-400 dark:hover:bg-blue-950/60 dark:hover:text-blue-400"
                        @click="reuseHistoricalOrder(o.id)"
                      >
                        <Copy class="h-3.5 w-3.5" />
                      </button>
                      <button
                        type="button"
                        title="复制配置文本"
                        class="rounded p-1 text-slate-500 hover:bg-emerald-100 hover:text-emerald-700 dark:text-slate-400 dark:hover:bg-emerald-950/60 dark:hover:text-emerald-400"
                        @click="copyOrderText(o)"
                      >
                        <ClipboardCopy class="h-3.5 w-3.5" />
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
              <tfoot class="bg-slate-100 font-semibold text-slate-900 dark:bg-slate-800 dark:text-slate-100">
                <tr>
                  <td colspan="13" class="border border-slate-200 px-2.5 py-2 dark:border-slate-700">
                    合计（共 {{ detailArchive.orderCount }} 单）
                  </td>
                  <td class="border border-slate-200 px-2.5 py-2 text-right tabular-nums dark:border-slate-700">
                    {{ detailArchive.totalMachines }}
                  </td>
                  <td class="border border-slate-200 px-2.5 py-2 text-right dark:border-slate-700">-</td>
                  <td class="border border-slate-200 px-2.5 py-2 text-right text-blue-700 tabular-nums dark:border-slate-700 dark:text-blue-400">
                    ¥ {{ formatMoney(detailArchive.totalAmount) }}
                  </td>
                  <td class="border border-slate-200 px-2.5 py-2 dark:border-slate-700"></td>
                </tr>
              </tfoot>
            </table>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Finance Report Modal -->
    <FinanceReportModal
      :visible="reportModalVisible"
      :title="reportTitle"
      :report-text="reportText"
      :total-machines="reportTotals.totalMachines"
      :gpu-machines="reportTotals.gpuMachines"
      :total-amount="reportTotals.totalAmount"
      @close="reportModalVisible = false"
    />

    <!-- Historical Excel Import Modal -->
    <ExcelImportModal
      :visible="importModalVisible"
      :preview="importPreview"
      default-target-mode="archive"
      @close="importModalVisible = false"
      @reselect="openImportPicker"
      @imported="handleImported"
    />

    <!-- Unarchive Confirmation Modal -->
    <Teleport to="body">
      <div
        v-if="pendingUnarchive"
        class="fixed inset-0 z-[60] flex items-center justify-center bg-slate-900/45 p-4"
      >
        <div class="w-full max-w-sm rounded-xl bg-white p-5 shadow-xl ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-800">
          <h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">确认撤销归档？</h3>
          <p class="mt-2 text-sm text-slate-600 dark:text-slate-300">
            撤销归档「{{ pendingUnarchive.name }}」后，该批次内的 {{ pendingUnarchive.orderCount }} 条装机单将全部退回「当前统计」以便补录或修改，本归档批次记录将被移除。
          </p>
          <div class="mt-4 flex justify-end gap-2">
            <button
              type="button"
              :disabled="unarchiving"
              class="rounded-md border border-slate-300 px-3.5 py-1.5 text-sm text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800"
              @click="pendingUnarchive = null"
            >
              取消
            </button>
            <button
              type="button"
              :disabled="unarchiving"
              class="rounded-md bg-amber-600 px-3.5 py-1.5 text-sm font-medium text-white hover:bg-amber-700 disabled:opacity-50"
              @click="confirmUnarchive"
            >
              {{ unarchiving ? '处理中...' : '确认撤销归档' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
