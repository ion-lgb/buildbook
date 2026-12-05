<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import {
  Archive,
  ArrowDown,
  ArrowUp,
  ArrowUpDown,
  BarChart2,
  ClipboardCopy,
  Copy,
  Download,
  Eye,
  EyeOff,
  FileText,
  Pencil,
  Plus,
  RotateCcw,
  Search,
  Trash2,
  Upload,
} from 'lucide-vue-next'
import {
  ArchiveAndExportExcel,
  ArchiveSelectedAndExportExcel,
  DeleteOrder,
  DeleteOrdersBatch,
  DuplicateOrder,
  ExportActiveToExcel,
  ExportSelectedActiveToExcel,
  ListActiveOrders,
  PickAndPreviewExcelImport,
} from '../../wailsjs/go/main/App'
import { model } from '../../wailsjs/go/models'
import ArchiveDialog from '../components/ArchiveDialog.vue'
import ExcelImportModal from '../components/ExcelImportModal.vue'
import FinanceReportModal from '../components/FinanceReportModal.vue'
import OrderDrawer, { type DrawerMode } from '../components/OrderDrawer.vue'
import { useToast } from '../composables/useToast'
import { HARDWARE_CATEGORIES, formatMoney } from '../utils/format'
import {
  aggregateFinanceSummary,
  copyTextToClipboard,
  formatFinanceReport,
  formatSingleOrderText,
} from '../utils/report'

const props = defineProps<{
  templates: model.TemplateDTO[]
  refreshSignal: number
}>()

const emit = defineEmits<{
  activeCountChange: [count: number]
  archived: []
  templateSaved: []
  dataChanged: []
  imported: []
}>()

const toast = useToast()

const loading = ref(false)
const exporting = ref(false)
const archiving = ref(false)

const orders = ref<model.OrderDTO[]>([])
const summary = ref<model.SummaryDTO>(
  new model.SummaryDTO({ orderCount: 0, totalMachines: 0, totalAmount: 0 })
)

const filter = reactive({
  keyword: '',
  salesperson: '',
  customer: '',
  startDate: '',
  endDate: '',
})

const drawerVisible = ref(false)
const drawerMode = ref<DrawerMode>('create')
const editingOrder = ref<model.OrderDTO | null>(null)

const archiveDialogVisible = ref(false)
const archiveDialogOrders = ref<model.OrderDTO[]>([])
const archiveDialogPreselectedCount = ref(0)
const totalActiveCount = ref(0)

const selectedIds = ref<number[]>([])
const pendingBatchDelete = ref(false)
const batchDeleting = ref(false)

const importModalVisible = ref(false)
const importPreview = ref<model.ExcelImportPreviewDTO | null>(null)
const pickingImport = ref(false)

const pendingDeleteOrder = ref<model.OrderDTO | null>(null)
const deleting = ref(false)

const reportModalVisible = ref(false)
const reportText = ref('')
const reportTotals = reactive({
  totalMachines: 0,
  gpuMachines: 0,
  totalAmount: 0,
})

function openFinanceReport() {
  if (orders.value.length === 0) {
    toast.info('当前列表没有可汇报的装机单')
    return
  }
  const agg = aggregateFinanceSummary(orders.value)
  reportText.value = formatFinanceReport(orders.value)
  reportTotals.totalMachines = agg.totalMachines
  reportTotals.gpuMachines = agg.gpuMachines
  reportTotals.totalAmount = agg.totalAmount
  reportModalVisible.value = true
}

async function copyOrderText(order: model.OrderDTO) {
  try {
    await copyTextToClipboard(formatSingleOrderText(order))
    toast.success('已复制单行配置文本到剪贴板')
  } catch (err: any) {
    toast.error(err?.message || String(err))
  }
}

let filterTimer: number | undefined

const hasActiveFilter = computed(() =>
  Boolean(
    filter.keyword.trim() ||
      filter.salesperson.trim() ||
      filter.customer.trim() ||
      filter.startDate ||
      filter.endDate
  )
)

const hideEmptyCols = ref(false)
const showQuickSummary = ref(false)
type SortKey = 'orderDate' | 'machineQty' | 'unitAmount' | 'totalAmount'
const sortKey = ref<SortKey | null>(null)
const sortDir = ref<'asc' | 'desc' | null>(null)

function toggleSort(key: SortKey) {
  if (sortKey.value !== key) {
    sortKey.value = key
    sortDir.value = 'desc'
  } else if (sortDir.value === 'desc') {
    sortDir.value = 'asc'
  } else {
    sortKey.value = null
    sortDir.value = null
  }
}

const sortedOrders = computed(() => {
  if (!sortKey.value || !sortDir.value) return orders.value
  const key = sortKey.value
  const factor = sortDir.value === 'asc' ? 1 : -1
  return [...orders.value].sort((a, b) => {
    if (key === 'orderDate') {
      const cmp = a.orderDate.localeCompare(b.orderDate)
      return cmp !== 0 ? cmp * factor : (a.id - b.id) * factor
    }
    const diff = Number(a[key]) - Number(b[key])
    return diff !== 0 ? diff * factor : (a.id - b.id) * factor
  })
})

const visibleCategories = computed(() => {
  if (!hideEmptyCols.value || orders.value.length === 0) {
    return [...HARDWARE_CATEGORIES]
  }
  return HARDWARE_CATEGORIES.filter((cat) =>
    orders.value.some((o) => Boolean(o.hardwareSummary?.[cat]?.trim()))
  )
})

const hiddenColCount = computed(() => HARDWARE_CATEGORIES.length - visibleCategories.value.length)

const quickGroupStats = computed(() => {
  const bySales = new Map<string, { name: string; machines: number; amount: number }>()
  const byCust = new Map<string, { name: string; machines: number; amount: number }>()

  for (const o of orders.value) {
    const sp = o.salesperson || '未填写'
    const sEntry = bySales.get(sp) || { name: sp, machines: 0, amount: 0 }
    sEntry.machines += o.machineQty
    sEntry.amount = Math.round((sEntry.amount + o.totalAmount) * 100) / 100
    bySales.set(sp, sEntry)

    const cust = o.customer || '未填写'
    const cEntry = byCust.get(cust) || { name: cust, machines: 0, amount: 0 }
    cEntry.machines += o.machineQty
    cEntry.amount = Math.round((cEntry.amount + o.totalAmount) * 100) / 100
    byCust.set(cust, cEntry)
  }

  return {
    salespeople: Array.from(bySales.values()).sort((a, b) => b.amount - a.amount),
    customers: Array.from(byCust.values()).sort((a, b) => b.amount - a.amount),
  }
})

function toggleQuickSalesperson(name: string) {
  filter.salesperson = filter.salesperson.trim() === name ? '' : name
  fetchOrders()
}

function toggleQuickCustomer(name: string) {
  filter.customer = filter.customer.trim() === name ? '' : name
  fetchOrders()
}

async function fetchOrders() {
  loading.value = true
  try {
    const res = await ListActiveOrders(
      new model.OrderFilter({
        keyword: filter.keyword.trim(),
        salesperson: filter.salesperson.trim(),
        customer: filter.customer.trim(),
        startDate: filter.startDate,
        endDate: filter.endDate,
      })
    )
    orders.value = res.orders || []
    summary.value = res.summary || new model.SummaryDTO({ orderCount: 0, totalMachines: 0, totalAmount: 0 })
    const validIdSet = new Set(orders.value.map((o) => o.id))
    selectedIds.value = selectedIds.value.filter((id) => validIdSet.has(id))
    if (!hasActiveFilter.value) {
      totalActiveCount.value = summary.value.orderCount
      emit('activeCountChange', summary.value.orderCount)
    }
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    loading.value = false
  }
}

function scheduleFetch() {
  if (filterTimer) {
    window.clearTimeout(filterTimer)
  }
  filterTimer = window.setTimeout(() => {
    fetchOrders()
  }, 180)
}

function resetFilter() {
  filter.keyword = ''
  filter.salesperson = ''
  filter.customer = ''
  filter.startDate = ''
  filter.endDate = ''
  fetchOrders()
}

function openCreate() {
  drawerMode.value = 'create'
  editingOrder.value = null
  drawerVisible.value = true
}

function openEdit(order: model.OrderDTO) {
  drawerMode.value = 'edit'
  editingOrder.value = order
  drawerVisible.value = true
}

async function openDuplicate(order: model.OrderDTO) {
  try {
    const copy = await DuplicateOrder(order.id)
    drawerMode.value = 'duplicate'
    editingOrder.value = copy
    drawerVisible.value = true
  } catch (err: any) {
    toast.error(err?.message || String(err))
  }
}

function openDuplicatePreset(order: model.OrderDTO) {
  drawerMode.value = 'duplicate'
  editingOrder.value = order
  drawerVisible.value = true
}

const allSelected = computed(
  () => sortedOrders.value.length > 0 && selectedIds.value.length === sortedOrders.value.length
)

const selectedOrders = computed(() => {
  const idSet = new Set(selectedIds.value)
  return sortedOrders.value.filter((o) => idSet.has(o.id))
})

const selectedSummary = computed(() => {
  let machines = 0
  let amount = 0
  for (const o of selectedOrders.value) {
    machines += o.machineQty
    amount = Math.round((amount + o.totalAmount) * 100) / 100
  }
  return {
    count: selectedOrders.value.length,
    machines,
    amount,
  }
})

function toggleSelectAll() {
  if (allSelected.value) {
    selectedIds.value = []
  } else {
    selectedIds.value = sortedOrders.value.map((o) => o.id)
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

async function handleExportSelected() {
  if (selectedIds.value.length === 0) return
  exporting.value = true
  try {
    const filePath = await ExportSelectedActiveToExcel(selectedIds.value)
    if (filePath) {
      toast.success(`已导出已选 ${selectedIds.value.length} 单 Excel：${filePath}`)
    }
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    exporting.value = false
  }
}

function openSelectedFinanceReport() {
  if (selectedOrders.value.length === 0) return
  const agg = aggregateFinanceSummary(selectedOrders.value)
  reportText.value = formatFinanceReport(selectedOrders.value)
  reportTotals.totalMachines = agg.totalMachines
  reportTotals.gpuMachines = agg.gpuMachines
  reportTotals.totalAmount = agg.totalAmount
  reportModalVisible.value = true
}

async function confirmBatchDelete() {
  if (selectedIds.value.length === 0) return
  batchDeleting.value = true
  try {
    const deleted = await DeleteOrdersBatch(selectedIds.value)
    toast.success(`已批量删除 ${deleted} 条装机单`)
    pendingBatchDelete.value = false
    selectedIds.value = []
    await fetchOrders()
    emit('dataChanged')
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    batchDeleting.value = false
  }
}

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
  await fetchOrders()
  emit('imported')
}

async function handleOrderSaved() {
  drawerVisible.value = false
  await fetchOrders()
  emit('dataChanged')
}

async function handleOrderSavedAndContinue() {
  await fetchOrders()
  emit('dataChanged')
}

async function confirmDeleteOrder() {
  if (!pendingDeleteOrder.value) return
  deleting.value = true
  try {
    await DeleteOrder(pendingDeleteOrder.value.id)
    toast.success('装机单已删除')
    pendingDeleteOrder.value = null
    await fetchOrders()
    emit('dataChanged')
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    deleting.value = false
  }
}

async function handleExportOnly() {
  if (orders.value.length === 0) {
    toast.info('当前列表没有可导出的装机单')
    return
  }
  exporting.value = true
  try {
    const filePath = await ExportActiveToExcel(
      new model.OrderFilter({
        keyword: filter.keyword.trim(),
        salesperson: filter.salesperson.trim(),
        customer: filter.customer.trim(),
        startDate: filter.startDate,
        endDate: filter.endDate,
      })
    )
    if (filePath) {
      toast.success(`已导出 Excel：${filePath}`)
    }
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    exporting.value = false
  }
}

async function openArchiveDialog() {
  try {
    let allOrders = orders.value
    if (hasActiveFilter.value) {
      const res = await ListActiveOrders(new model.OrderFilter())
      allOrders = res.orders || []
      totalActiveCount.value = res.summary?.orderCount || allOrders.length
    }
    if (allOrders.length === 0) {
      toast.info('当前统计中没有可归档的装机单')
      return
    }
    archiveDialogOrders.value = allOrders
    archiveDialogPreselectedCount.value = 0
    archiveDialogVisible.value = true
  } catch (err: any) {
    toast.error(err?.message || String(err))
  }
}

function openPartialArchiveDialog() {
  if (selectedOrders.value.length === 0) return
  archiveDialogOrders.value = selectedOrders.value
  archiveDialogPreselectedCount.value = selectedOrders.value.length
  archiveDialogVisible.value = true
}

async function handleArchiveConfirm(payload: { name: string; orderIds: number[] }) {
  archiving.value = true
  try {
    const res =
      payload.orderIds.length > 0
        ? await ArchiveSelectedAndExportExcel(payload.name, payload.orderIds)
        : await ArchiveAndExportExcel(payload.name)
    if (res.cancelled) {
      toast.info('已取消保存，本次未执行归档')
      return
    }
    archiveDialogVisible.value = false
    selectedIds.value = []
    toast.success(`归档「${res.archive.name}」成功，Excel 已导出`)
    await fetchOrders()
    emit('archived')
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    archiving.value = false
  }
}

onMounted(() => {
  fetchOrders()
})

defineExpose({
  refresh: fetchOrders,
  openCreate,
  openDuplicatePreset,
})
</script>

<template>
  <div class="flex h-full flex-col gap-3 overflow-hidden p-4">
    <!-- Top Summary Cards + Primary Actions -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="grid grid-cols-3 gap-3">
        <div class="min-w-[130px] rounded-xl border border-slate-200 bg-white px-4 py-2.5 shadow-sm dark:border-slate-800 dark:bg-slate-900">
          <div class="text-xs font-medium text-slate-500 dark:text-slate-400">
            {{ hasActiveFilter ? '筛选单数' : '当前总单数' }}
          </div>
          <div class="mt-0.5 text-xl font-bold text-slate-900 tabular-nums dark:text-slate-100">
            {{ summary.orderCount }}
            <span class="text-xs font-normal text-slate-400 dark:text-slate-500">单</span>
          </div>
        </div>
        <div class="min-w-[130px] rounded-xl border border-slate-200 bg-white px-4 py-2.5 shadow-sm dark:border-slate-800 dark:bg-slate-900">
          <div class="text-xs font-medium text-slate-500 dark:text-slate-400">
            {{ hasActiveFilter ? '筛选台数' : '当前总台数' }}
          </div>
          <div class="mt-0.5 text-xl font-bold text-slate-900 tabular-nums dark:text-slate-100">
            {{ summary.totalMachines }}
            <span class="text-xs font-normal text-slate-400 dark:text-slate-500">台</span>
          </div>
        </div>
        <div class="min-w-[160px] rounded-xl border border-blue-100 bg-blue-50/60 px-4 py-2.5 shadow-sm dark:border-blue-900/60 dark:bg-blue-950/40">
          <div class="text-xs font-medium text-blue-700 dark:text-blue-300">
            {{ hasActiveFilter ? '筛选总金额' : '当前总金额' }}
          </div>
          <div class="mt-0.5 text-xl font-bold text-blue-600 tabular-nums dark:text-blue-400">
            ¥ {{ formatMoney(summary.totalAmount) }}
          </div>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <button
          type="button"
          :disabled="orders.length === 0"
          class="inline-flex items-center gap-1.5 rounded-lg border border-emerald-200 bg-emerald-50 px-3.5 py-2 text-sm font-medium text-emerald-800 shadow-sm transition hover:bg-emerald-100 disabled:cursor-not-allowed disabled:opacity-50 dark:border-emerald-900/60 dark:bg-emerald-950/50 dark:text-emerald-300 dark:hover:bg-emerald-900/50"
          @click="openFinanceReport"
        >
          <FileText class="h-4 w-4 text-emerald-600 dark:text-emerald-400" />
          财务汇报
        </button>
        <button
          type="button"
          :disabled="pickingImport"
          class="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3.5 py-2 text-sm font-medium text-slate-700 shadow-sm transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
          @click="openImportPicker"
        >
          <Upload class="h-4 w-4 text-slate-500 dark:text-slate-400" />
          {{ pickingImport ? '读取中...' : '导入 Excel' }}
        </button>
        <button
          type="button"
          :disabled="exporting || orders.length === 0"
          class="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3.5 py-2 text-sm font-medium text-slate-700 shadow-sm transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
          @click="handleExportOnly"
        >
          <Download class="h-4 w-4 text-slate-500 dark:text-slate-400" />
          {{ exporting ? '导出中...' : '仅导出 Excel' }}
        </button>
        <button
          type="button"
          :disabled="archiving || totalActiveCount === 0"
          class="inline-flex items-center gap-1.5 rounded-lg border border-amber-300 bg-amber-50 px-3.5 py-2 text-sm font-medium text-amber-800 shadow-sm transition hover:bg-amber-100 disabled:cursor-not-allowed disabled:opacity-50 dark:border-amber-900/60 dark:bg-amber-950/50 dark:text-amber-300 dark:hover:bg-amber-900/50"
          @click="openArchiveDialog"
        >
          <Archive class="h-4 w-4 text-amber-600 dark:text-amber-400" />
          归档并导出 Excel
        </button>
        <button
          type="button"
          class="inline-flex items-center gap-1.5 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-blue-700"
          @click="openCreate"
        >
          <Plus class="h-4 w-4" />
          新建装机单
        </button>
      </div>
    </div>

    <!-- Filter Bar -->
    <div class="flex flex-wrap items-center gap-2 rounded-xl border border-slate-200 bg-white px-3 py-2.5 shadow-sm dark:border-slate-800 dark:bg-slate-900">
      <div class="relative min-w-[200px] flex-1">
        <Search class="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
        <input
          v-model="filter.keyword"
          type="text"
          placeholder="搜索业务 / 客户 / 硬件型号关键词..."
          class="w-full rounded-md border border-slate-300 bg-white py-1.5 pl-8 pr-2.5 text-xs text-slate-900 placeholder-slate-400 focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100 dark:placeholder-slate-500"
          @input="scheduleFetch"
        />
      </div>
      <input
        v-model="filter.salesperson"
        type="text"
        placeholder="按业务筛选"
        class="w-28 rounded-md border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 placeholder-slate-400 focus:border-blue-500 focus:outline-none dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100 dark:placeholder-slate-500"
        @input="scheduleFetch"
      />
      <input
        v-model="filter.customer"
        type="text"
        placeholder="按客户筛选"
        class="w-32 rounded-md border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 placeholder-slate-400 focus:border-blue-500 focus:outline-none dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100 dark:placeholder-slate-500"
        @input="scheduleFetch"
      />
      <div class="flex items-center gap-1.5 text-xs text-slate-500 dark:text-slate-400">
        <span>日期</span>
        <input
          v-model="filter.startDate"
          type="date"
          class="rounded-md border border-slate-300 bg-white px-2 py-1 text-xs text-slate-700 focus:border-blue-500 focus:outline-none dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
          @change="fetchOrders"
        />
        <span>至</span>
        <input
          v-model="filter.endDate"
          type="date"
          class="rounded-md border border-slate-300 bg-white px-2 py-1 text-xs text-slate-700 focus:border-blue-500 focus:outline-none dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
          @change="fetchOrders"
        />
      </div>
      <button
        type="button"
        class="inline-flex items-center gap-1 rounded-md border px-2.5 py-1.5 text-xs font-medium transition"
        :class="
          hideEmptyCols
            ? 'border-blue-300 bg-blue-50 text-blue-700 dark:border-blue-800 dark:bg-blue-950/60 dark:text-blue-300'
            : 'border-slate-200 bg-slate-50 text-slate-600 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-slate-700'
        "
        @click="hideEmptyCols = !hideEmptyCols"
      >
        <EyeOff v-if="hideEmptyCols" class="h-3.5 w-3.5" />
        <Eye v-else class="h-3.5 w-3.5" />
        <span>{{ hideEmptyCols && hiddenColCount > 0 ? `已隐藏 ${hiddenColCount} 空列` : '隐藏空列' }}</span>
      </button>
      <button
        type="button"
        class="inline-flex items-center gap-1 rounded-md border px-2.5 py-1.5 text-xs font-medium transition"
        :class="
          showQuickSummary
            ? 'border-blue-300 bg-blue-50 text-blue-700 dark:border-blue-800 dark:bg-blue-950/60 dark:text-blue-300'
            : 'border-slate-200 bg-slate-50 text-slate-600 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-slate-700'
        "
        @click="showQuickSummary = !showQuickSummary"
      >
        <BarChart2 class="h-3.5 w-3.5" />
        快速汇总
      </button>
      <button
        v-if="hasActiveFilter"
        type="button"
        class="inline-flex items-center gap-1 rounded-md px-2.5 py-1.5 text-xs font-medium text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800"
        @click="resetFilter"
      >
        <RotateCcw class="h-3.5 w-3.5" />
        重置
      </button>
    </div>

    <!-- Collapsible Quick Salesperson / Customer Summary Strip -->
    <div
      v-if="showQuickSummary && orders.length > 0"
      class="flex flex-col gap-2 rounded-xl border border-slate-200 bg-white px-3.5 py-2.5 text-xs shadow-sm dark:border-slate-800 dark:bg-slate-900"
    >
      <div class="flex flex-wrap items-center gap-1.5">
        <span class="shrink-0 font-semibold text-slate-500 dark:text-slate-400">按业务：</span>
        <button
          v-for="sp in quickGroupStats.salespeople"
          :key="sp.name"
          type="button"
          class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 transition tabular-nums"
          :class="
            filter.salesperson.trim() === sp.name
              ? 'border-blue-500 bg-blue-600 text-white'
              : 'border-slate-200 bg-slate-50 text-slate-700 hover:border-blue-300 hover:bg-blue-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:border-blue-600 dark:hover:bg-blue-950/60'
          "
          @click="toggleQuickSalesperson(sp.name)"
        >
          <span class="font-medium">{{ sp.name }}</span>
          <span class="opacity-80">{{ sp.machines }}台 · ¥{{ formatMoney(sp.amount) }}</span>
        </button>
      </div>
      <div class="flex flex-wrap items-center gap-1.5">
        <span class="shrink-0 font-semibold text-slate-500 dark:text-slate-400">按客户：</span>
        <button
          v-for="cust in quickGroupStats.customers"
          :key="cust.name"
          type="button"
          class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 transition tabular-nums"
          :class="
            filter.customer.trim() === cust.name
              ? 'border-indigo-500 bg-indigo-600 text-white'
              : 'border-slate-200 bg-slate-50 text-slate-700 hover:border-indigo-300 hover:bg-indigo-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:border-indigo-600 dark:hover:bg-indigo-950/60'
          "
          @click="toggleQuickCustomer(cust.name)"
        >
          <span class="font-medium">{{ cust.name }}</span>
          <span class="opacity-80">{{ cust.machines }}台 · ¥{{ formatMoney(cust.amount) }}</span>
        </button>
      </div>
    </div>

    <!-- Batch Action Bar -->
    <div
      v-if="selectedIds.length > 0"
      class="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-blue-200 bg-blue-50/70 px-3.5 py-2 text-xs shadow-sm dark:border-blue-900/60 dark:bg-blue-950/40"
    >
      <div class="flex items-center gap-2 text-blue-800 dark:text-blue-200">
        <span class="font-semibold">已选 {{ selectedSummary.count }} 单</span>
        <span class="text-blue-600/80 tabular-nums dark:text-blue-300">
          · {{ selectedSummary.machines }} 台 · ¥ {{ formatMoney(selectedSummary.amount) }}
        </span>
      </div>
      <div class="flex flex-wrap items-center gap-1.5">
        <button
          type="button"
          :disabled="archiving"
          class="inline-flex items-center gap-1 rounded-md border border-amber-300 bg-amber-50 px-2.5 py-1 font-medium text-amber-800 hover:bg-amber-100 disabled:opacity-50 dark:border-amber-800 dark:bg-amber-950/60 dark:text-amber-300"
          @click="openPartialArchiveDialog"
        >
          <Archive class="h-3.5 w-3.5" />
          归档并导出已选
        </button>
        <button
          type="button"
          :disabled="exporting"
          class="inline-flex items-center gap-1 rounded-md border border-slate-300 bg-white px-2.5 py-1 font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
          @click="handleExportSelected"
        >
          <Download class="h-3.5 w-3.5" />
          仅导出已选 Excel
        </button>
        <button
          type="button"
          class="inline-flex items-center gap-1 rounded-md border border-emerald-200 bg-emerald-50 px-2.5 py-1 font-medium text-emerald-800 hover:bg-emerald-100 dark:border-emerald-900/60 dark:bg-emerald-950/60 dark:text-emerald-300"
          @click="openSelectedFinanceReport"
        >
          <FileText class="h-3.5 w-3.5" />
          已选财务汇报
        </button>
        <button
          type="button"
          class="inline-flex items-center gap-1 rounded-md border border-rose-200 bg-rose-50 px-2.5 py-1 font-medium text-rose-700 hover:bg-rose-100 dark:border-rose-900/60 dark:bg-rose-950/60 dark:text-rose-300"
          @click="pendingBatchDelete = true"
        >
          <Trash2 class="h-3.5 w-3.5" />
          批量删除
        </button>
        <button
          type="button"
          class="rounded-md px-2 py-1 text-slate-500 hover:bg-slate-200/70 dark:text-slate-400 dark:hover:bg-slate-800"
          @click="selectedIds = []"
        >
          取消选择
        </button>
      </div>
    </div>

    <!-- 16-Column Data Table -->
    <div class="relative flex-1 overflow-auto rounded-xl border border-slate-200 bg-white shadow-sm dark:border-slate-800 dark:bg-slate-900">
      <table
        class="w-full border-collapse text-left text-xs"
        :class="hideEmptyCols && hiddenColCount > 0 ? 'min-w-[990px]' : 'min-w-[1650px]'"
      >
        <thead class="sticky top-0 z-20 bg-slate-100 text-slate-700 shadow-[inset_0_-1px_0_0_rgb(226,232,240)] dark:bg-slate-800 dark:text-slate-200 dark:shadow-[inset_0_-1px_0_0_rgb(51,65,85)]">
          <tr>
            <th class="w-9 border-r border-slate-200 px-2 py-2.5 text-center dark:border-slate-700">
              <input
                type="checkbox"
                :checked="allSelected"
                :disabled="sortedOrders.length === 0"
                aria-label="全选当前装机单"
                class="h-3.5 w-3.5 rounded border-slate-300 text-blue-600 focus:ring-blue-500 dark:border-slate-600 dark:bg-slate-800"
                @change="toggleSelectAll"
              />
            </th>
            <th
              class="cursor-pointer select-none whitespace-nowrap border-r border-slate-200 px-2.5 py-2.5 font-semibold hover:bg-slate-200/60 dark:border-slate-700 dark:hover:bg-slate-700/60 w-[104px]"
              @click="toggleSort('orderDate')"
            >
              <span class="inline-flex items-center gap-1">
                日期
                <ArrowUp v-if="sortKey === 'orderDate' && sortDir === 'asc'" class="h-3 w-3 text-blue-600 dark:text-blue-400" />
                <ArrowDown v-else-if="sortKey === 'orderDate' && sortDir === 'desc'" class="h-3 w-3 text-blue-600 dark:text-blue-400" />
                <ArrowUpDown v-else class="h-3 w-3 text-slate-400" />
              </span>
            </th>
            <th class="whitespace-nowrap border-r border-slate-200 px-2.5 py-2.5 font-semibold dark:border-slate-700 w-[80px]">业务</th>
            <th class="whitespace-nowrap border-r border-slate-200 px-2.5 py-2.5 font-semibold dark:border-slate-700 w-[110px]">客户</th>
            <th
              v-for="cat in visibleCategories"
              :key="cat"
              class="whitespace-nowrap border-r border-slate-200 px-2.5 py-2.5 font-semibold dark:border-slate-700"
              :class="cat === '硬盘' || cat === 'CPU' || cat === '内存' ? 'min-w-[145px]' : 'min-w-[105px]'"
            >
              {{ cat }}
            </th>
            <th
              class="cursor-pointer select-none whitespace-nowrap border-r border-slate-200 px-2.5 py-2.5 text-right font-semibold hover:bg-slate-200/60 dark:border-slate-700 dark:hover:bg-slate-700/60 w-[72px]"
              @click="toggleSort('machineQty')"
            >
              <span class="inline-flex items-center justify-end gap-1">
                台数
                <ArrowUp v-if="sortKey === 'machineQty' && sortDir === 'asc'" class="h-3 w-3 text-blue-600 dark:text-blue-400" />
                <ArrowDown v-else-if="sortKey === 'machineQty' && sortDir === 'desc'" class="h-3 w-3 text-blue-600 dark:text-blue-400" />
                <ArrowUpDown v-else class="h-3 w-3 text-slate-400" />
              </span>
            </th>
            <th
              class="cursor-pointer select-none whitespace-nowrap border-r border-slate-200 px-2.5 py-2.5 text-right font-semibold hover:bg-slate-200/60 dark:border-slate-700 dark:hover:bg-slate-700/60 w-[90px]"
              @click="toggleSort('unitAmount')"
            >
              <span class="inline-flex items-center justify-end gap-1">
                单台金额
                <ArrowUp v-if="sortKey === 'unitAmount' && sortDir === 'asc'" class="h-3 w-3 text-blue-600 dark:text-blue-400" />
                <ArrowDown v-else-if="sortKey === 'unitAmount' && sortDir === 'desc'" class="h-3 w-3 text-blue-600 dark:text-blue-400" />
                <ArrowUpDown v-else class="h-3 w-3 text-slate-400" />
              </span>
            </th>
            <th
              class="cursor-pointer select-none whitespace-nowrap border-r border-slate-200 px-2.5 py-2.5 text-right font-semibold hover:bg-slate-200/60 dark:border-slate-700 dark:hover:bg-slate-700/60 w-[96px]"
              @click="toggleSort('totalAmount')"
            >
              <span class="inline-flex items-center justify-end gap-1">
                金额
                <ArrowUp v-if="sortKey === 'totalAmount' && sortDir === 'asc'" class="h-3 w-3 text-blue-600 dark:text-blue-400" />
                <ArrowDown v-else-if="sortKey === 'totalAmount' && sortDir === 'desc'" class="h-3 w-3 text-blue-600 dark:text-blue-400" />
                <ArrowUpDown v-else class="h-3 w-3 text-slate-400" />
              </span>
            </th>
            <th class="sticky right-0 z-30 whitespace-nowrap bg-slate-100 px-2.5 py-2.5 text-center font-semibold shadow-[-4px_0_8px_-4px_rgba(15,23,42,0.08)] dark:bg-slate-800 dark:shadow-[-4px_0_8px_-4px_rgba(0,0,0,0.4)] w-[144px]">
              操作
            </th>
          </tr>
        </thead>

        <tbody class="divide-y divide-slate-200 dark:divide-slate-800">
          <tr v-if="!loading && sortedOrders.length === 0">
            <td :colspan="8 + visibleCategories.length" class="px-6 py-16 text-center text-sm text-slate-400 dark:text-slate-500">
              <div class="mx-auto max-w-sm space-y-2">
                <p class="font-medium text-slate-500 dark:text-slate-300">
                  {{ hasActiveFilter ? '没有符合筛选条件的装机单' : '当前统计周期暂无装机记录' }}
                </p>
                <p class="text-xs text-slate-400 dark:text-slate-500">
                  点击右上角「新建装机单」（或按 ⌘/Ctrl+N）开始录入，支持拼音首字母智能联想与多型号硬盘组合
                </p>
              </div>
            </td>
          </tr>

          <tr
            v-for="order in sortedOrders"
            :key="order.id"
            title="双击可快速编辑"
            class="group cursor-pointer transition-colors hover:bg-blue-50/40 dark:hover:bg-slate-800/70"
            :class="selectedIds.includes(order.id) ? 'bg-blue-50/30 dark:bg-blue-950/20' : ''"
            @dblclick="openEdit(order)"
          >
            <td
              class="border-r border-slate-100 px-2 py-2 text-center dark:border-slate-800"
              @click.stop
              @dblclick.stop
            >
              <input
                type="checkbox"
                :checked="selectedIds.includes(order.id)"
                class="h-3.5 w-3.5 rounded border-slate-300 text-blue-600 focus:ring-blue-500 dark:border-slate-600 dark:bg-slate-800"
                @change="toggleSelect(order.id)"
              />
            </td>
            <td class="whitespace-nowrap border-r border-slate-100 px-2.5 py-2 text-slate-700 tabular-nums dark:border-slate-800 dark:text-slate-300">
              {{ order.orderDate }}
            </td>
            <td class="whitespace-nowrap border-r border-slate-100 px-2.5 py-2 font-medium text-slate-900 dark:border-slate-800 dark:text-slate-100">
              {{ order.salesperson }}
            </td>
            <td class="border-r border-slate-100 px-2.5 py-2 font-medium text-slate-800 dark:border-slate-800 dark:text-slate-200">
              {{ order.customer }}
            </td>
            <td
              v-for="cat in visibleCategories"
              :key="cat"
              class="border-r border-slate-100 px-2.5 py-2 leading-relaxed text-slate-700 dark:border-slate-800 dark:text-slate-300"
            >
              <span v-if="order.hardwareSummary?.[cat]">{{ order.hardwareSummary[cat] }}</span>
              <span v-else class="text-slate-300 dark:text-slate-600">-</span>
            </td>
            <td class="whitespace-nowrap border-r border-slate-100 px-2.5 py-2 text-right font-semibold text-slate-900 tabular-nums dark:border-slate-800 dark:text-slate-100">
              {{ order.machineQty }}
            </td>
            <td class="whitespace-nowrap border-r border-slate-100 px-2.5 py-2 text-right text-slate-700 tabular-nums dark:border-slate-800 dark:text-slate-300">
              {{ formatMoney(order.unitAmount) }}
            </td>
            <td class="whitespace-nowrap border-r border-slate-100 px-2.5 py-2 text-right font-bold text-blue-600 tabular-nums dark:border-slate-800 dark:text-blue-400">
              {{ formatMoney(order.totalAmount) }}
            </td>
            <td
              class="sticky right-0 z-10 whitespace-nowrap bg-white px-2 py-1.5 text-center shadow-[-4px_0_8px_-4px_rgba(15,23,42,0.08)] group-hover:bg-blue-50/80 dark:bg-slate-900 dark:shadow-[-4px_0_8px_-4px_rgba(0,0,0,0.4)] dark:group-hover:bg-slate-800"
              @dblclick.stop
            >
              <div class="inline-flex items-center gap-1">
                <button
                  type="button"
                  title="复制配置文本"
                  class="rounded p-1 text-slate-500 hover:bg-emerald-100 hover:text-emerald-700 dark:text-slate-400 dark:hover:bg-emerald-950/60 dark:hover:text-emerald-400"
                  @click="copyOrderText(order)"
                >
                  <ClipboardCopy class="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  title="复制为新单"
                  class="rounded p-1 text-slate-500 hover:bg-blue-100 hover:text-blue-700 dark:text-slate-400 dark:hover:bg-blue-950/60 dark:hover:text-blue-400"
                  @click="openDuplicate(order)"
                >
                  <Copy class="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  title="编辑"
                  class="rounded p-1 text-slate-500 hover:bg-slate-200 hover:text-slate-800 dark:text-slate-400 dark:hover:bg-slate-700 dark:hover:text-slate-200"
                  @click="openEdit(order)"
                >
                  <Pencil class="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  title="删除"
                  class="rounded p-1 text-slate-400 hover:bg-rose-100 hover:text-rose-600 dark:text-slate-500 dark:hover:bg-rose-950/60 dark:hover:text-rose-400"
                  @click="pendingDeleteOrder = order"
                >
                  <Trash2 class="h-3.5 w-3.5" />
                </button>
              </div>
            </td>
          </tr>
        </tbody>

        <tfoot
          v-if="sortedOrders.length > 0"
          class="sticky bottom-0 z-20 bg-slate-100 font-semibold text-slate-900 shadow-[inset_0_1px_0_0_rgb(203,213,225)] dark:bg-slate-800 dark:text-slate-100 dark:shadow-[inset_0_1px_0_0_rgb(51,65,85)]"
        >
          <tr>
            <td :colspan="4 + visibleCategories.length" class="border-r border-slate-200 px-3 py-2.5 text-left dark:border-slate-700">
              合计（共 {{ summary.orderCount }} 单）
            </td>
            <td class="border-r border-slate-200 px-2.5 py-2.5 text-right tabular-nums dark:border-slate-700">
              {{ summary.totalMachines }}
            </td>
            <td class="border-r border-slate-200 px-2.5 py-2.5 text-right text-slate-400 dark:border-slate-700 dark:text-slate-500">-</td>
            <td class="border-r border-slate-200 px-2.5 py-2.5 text-right text-blue-700 tabular-nums dark:border-slate-700 dark:text-blue-400">
              ¥ {{ formatMoney(summary.totalAmount) }}
            </td>
            <td class="sticky right-0 z-30 bg-slate-100 px-2.5 py-2.5 dark:bg-slate-800"></td>
          </tr>
        </tfoot>
      </table>
    </div>

    <!-- Order Create / Edit / Duplicate Drawer -->
    <OrderDrawer
      :visible="drawerVisible"
      :mode="drawerMode"
      :initial-order="editingOrder"
      :templates="props.templates"
      @close="drawerVisible = false"
      @saved="handleOrderSaved"
      @saved-and-continue="handleOrderSavedAndContinue"
      @template-saved="emit('templateSaved')"
    />

    <!-- Archive Confirmation Dialog -->
    <ArchiveDialog
      :visible="archiveDialogVisible"
      :orders="archiveDialogOrders"
      :preselected-count="archiveDialogPreselectedCount"
      :total-active-count="totalActiveCount"
      :submitting="archiving"
      @close="archiveDialogVisible = false"
      @confirm="handleArchiveConfirm"
    />

    <!-- Excel Import Preview Modal -->
    <ExcelImportModal
      :visible="importModalVisible"
      :preview="importPreview"
      default-target-mode="active"
      @close="importModalVisible = false"
      @reselect="openImportPicker"
      @imported="handleImported"
    />

    <!-- Finance Report Modal -->
    <FinanceReportModal
      :visible="reportModalVisible"
      :report-text="reportText"
      :total-machines="reportTotals.totalMachines"
      :gpu-machines="reportTotals.gpuMachines"
      :total-amount="reportTotals.totalAmount"
      @close="reportModalVisible = false"
    />

    <!-- Batch Delete Confirmation Modal -->
    <Teleport to="body">
      <div
        v-if="pendingBatchDelete"
        class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4"
      >
        <div class="w-full max-w-sm rounded-xl bg-white p-5 shadow-xl ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-800">
          <h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">确认批量删除装机单？</h3>
          <p class="mt-2 text-sm text-slate-600 dark:text-slate-300">
            将永久删除已选中的 <span class="font-bold">{{ selectedSummary.count }}</span> 条装机单（共
            {{ selectedSummary.machines }} 台，¥{{ formatMoney(selectedSummary.amount) }}），删除后不可恢复。
          </p>
          <div class="mt-4 flex justify-end gap-2">
            <button
              type="button"
              :disabled="batchDeleting"
              class="rounded-md border border-slate-300 px-3.5 py-1.5 text-sm text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800"
              @click="pendingBatchDelete = false"
            >
              取消
            </button>
            <button
              type="button"
              :disabled="batchDeleting"
              class="rounded-md bg-rose-600 px-3.5 py-1.5 text-sm font-medium text-white hover:bg-rose-700 disabled:opacity-50"
              @click="confirmBatchDelete"
            >
              {{ batchDeleting ? '删除中...' : '确认删除' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Delete Confirmation Modal -->
    <Teleport to="body">
      <div
        v-if="pendingDeleteOrder"
        class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4"
      >
        <div class="w-full max-w-sm rounded-xl bg-white p-5 shadow-xl ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-800">
          <h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">确认删除装机单？</h3>
          <p class="mt-2 text-sm text-slate-600 dark:text-slate-300">
            将删除 {{ pendingDeleteOrder.orderDate }} · {{ pendingDeleteOrder.salesperson }} ·
            {{ pendingDeleteOrder.customer }}（{{ pendingDeleteOrder.machineQty }} 台，¥{{
              formatMoney(pendingDeleteOrder.totalAmount)
            }}），删除后不可恢复。
          </p>
          <div class="mt-4 flex justify-end gap-2">
            <button
              type="button"
              :disabled="deleting"
              class="rounded-md border border-slate-300 px-3.5 py-1.5 text-sm text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800"
              @click="pendingDeleteOrder = null"
            >
              取消
            </button>
            <button
              type="button"
              :disabled="deleting"
              class="rounded-md bg-rose-600 px-3.5 py-1.5 text-sm font-medium text-white hover:bg-rose-700 disabled:opacity-50"
              @click="confirmDeleteOrder"
            >
              {{ deleting ? '删除中...' : '确认删除' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
