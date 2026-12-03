<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Download, Eye, RotateCcw, X } from 'lucide-vue-next'
import {
  ExportArchiveToExcel,
  GetArchiveOrders,
  ListArchives,
  UnarchiveBatch,
} from '../../wailsjs/go/main/App'
import { model } from '../../wailsjs/go/models'
import { useToast } from '../composables/useToast'
import { HARDWARE_CATEGORIES, formatMoney } from '../utils/format'

const emit = defineEmits<{
  unarchived: []
}>()

const toast = useToast()

const loading = ref(false)
const archives = ref<model.ArchiveDTO[]>([])
const summary = ref<model.SummaryDTO>(
  new model.SummaryDTO({ orderCount: 0, totalMachines: 0, totalAmount: 0 })
)

const detailVisible = ref(false)
const detailArchive = ref<model.ArchiveDTO | null>(null)
const detailOrders = ref<model.OrderDTO[]>([])
const detailLoading = ref(false)

const pendingUnarchive = ref<model.ArchiveDTO | null>(null)
const unarchiving = ref(false)

async function fetchArchives() {
  loading.value = true
  try {
    const res = await ListArchives()
    archives.value = res.archives || []
    summary.value = res.summary || new model.SummaryDTO({ orderCount: 0, totalMachines: 0, totalAmount: 0 })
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
  refresh: fetchArchives,
})
</script>

<template>
  <div class="flex h-full flex-col gap-4 overflow-hidden p-4">
    <!-- Cumulative Historical Summary -->
    <div class="grid grid-cols-4 gap-3">
      <div class="rounded-xl border border-slate-200 bg-white px-4 py-3 shadow-sm">
        <div class="text-xs font-medium text-slate-500">历史归档批次数</div>
        <div class="mt-0.5 text-xl font-bold text-slate-900 tabular-nums">
          {{ archives.length }} <span class="text-xs font-normal text-slate-400">批</span>
        </div>
      </div>
      <div class="rounded-xl border border-slate-200 bg-white px-4 py-3 shadow-sm">
        <div class="text-xs font-medium text-slate-500">历史累计总单数</div>
        <div class="mt-0.5 text-xl font-bold text-slate-900 tabular-nums">
          {{ summary.orderCount }} <span class="text-xs font-normal text-slate-400">单</span>
        </div>
      </div>
      <div class="rounded-xl border border-slate-200 bg-white px-4 py-3 shadow-sm">
        <div class="text-xs font-medium text-slate-500">历史累计总台数</div>
        <div class="mt-0.5 text-xl font-bold text-slate-900 tabular-nums">
          {{ summary.totalMachines }} <span class="text-xs font-normal text-slate-400">台</span>
        </div>
      </div>
      <div class="rounded-xl border border-emerald-100 bg-emerald-50/70 px-4 py-3 shadow-sm">
        <div class="text-xs font-medium text-emerald-700">历史累计总金额</div>
        <div class="mt-0.5 text-xl font-bold text-emerald-700 tabular-nums">
          ¥ {{ formatMoney(summary.totalAmount) }}
        </div>
      </div>
    </div>

    <!-- Archive Batches Table -->
    <div class="flex-1 overflow-auto rounded-xl border border-slate-200 bg-white shadow-sm">
      <table class="w-full border-collapse text-left text-sm">
        <thead class="sticky top-0 z-10 bg-slate-100 text-xs font-semibold text-slate-700 shadow-[inset_0_-1px_0_0_rgb(226,232,240)]">
          <tr>
            <th class="px-4 py-3">归档名称</th>
            <th class="px-4 py-3">装机日期区间</th>
            <th class="px-4 py-3 text-right">单数</th>
            <th class="px-4 py-3 text-right">总台数</th>
            <th class="px-4 py-3 text-right">总金额</th>
            <th class="px-4 py-3">归档时间</th>
            <th class="px-4 py-3 text-center">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-200">
          <tr v-if="!loading && archives.length === 0">
            <td colspan="7" class="px-6 py-16 text-center text-sm text-slate-400">
              暂无历史归档记录。在「当前统计」点击「归档并导出 Excel」后，结算批次将永久保存在这里。
            </td>
          </tr>
          <tr
            v-for="item in archives"
            :key="item.id"
            class="transition-colors hover:bg-slate-50"
          >
            <td class="px-4 py-3 font-medium text-slate-900">
              <button
                type="button"
                class="text-left hover:text-blue-600 hover:underline"
                @click="openDetail(item)"
              >
                {{ item.name }}
              </button>
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-xs text-slate-600 tabular-nums">
              {{ item.startDate }} 至 {{ item.endDate }}
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-right text-slate-700 tabular-nums">
              {{ item.orderCount }}
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-right font-medium text-slate-900 tabular-nums">
              {{ item.totalMachines }}
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-right font-bold text-blue-600 tabular-nums">
              ¥ {{ formatMoney(item.totalAmount) }}
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-xs text-slate-500 tabular-nums">
              {{ item.archivedAt }}
            </td>
            <td class="whitespace-nowrap px-4 py-3 text-center">
              <div class="inline-flex items-center gap-1.5">
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded-md border border-slate-200 bg-white px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-100"
                  @click="openDetail(item)"
                >
                  <Eye class="h-3.5 w-3.5" />
                  明细
                </button>
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded-md border border-slate-200 bg-white px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-100"
                  @click="handleExportArchive(item)"
                >
                  <Download class="h-3.5 w-3.5" />
                  重导 Excel
                </button>
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded-md border border-amber-200 bg-amber-50 px-2.5 py-1 text-xs font-medium text-amber-800 hover:bg-amber-100"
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
        <div class="flex h-[88vh] w-full max-w-[94vw] flex-col rounded-xl bg-white shadow-2xl">
          <div class="flex items-center justify-between border-b border-slate-200 px-5 py-3.5">
            <div>
              <h3 class="text-base font-semibold text-slate-900">{{ detailArchive.name }}</h3>
              <p class="mt-0.5 text-xs text-slate-500">
                {{ detailArchive.startDate }} 至 {{ detailArchive.endDate }} · 共
                {{ detailArchive.orderCount }} 单 · {{ detailArchive.totalMachines }} 台 · 合计 ¥{{
                  formatMoney(detailArchive.totalAmount)
                }}
              </p>
            </div>
            <div class="flex items-center gap-2">
              <button
                type="button"
                class="inline-flex items-center gap-1.5 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
                @click="handleExportArchive(detailArchive)"
              >
                <Download class="h-3.5 w-3.5" />
                重新导出 Excel
              </button>
              <button
                type="button"
                class="inline-flex items-center gap-1.5 rounded-md border border-amber-300 bg-amber-50 px-3 py-1.5 text-xs font-medium text-amber-800 hover:bg-amber-100"
                @click="pendingUnarchive = detailArchive"
              >
                <RotateCcw class="h-3.5 w-3.5" />
                撤销归档
              </button>
              <button
                type="button"
                class="rounded-md p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-600"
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
            <table v-else class="min-w-[1520px] w-full border-collapse text-left text-xs">
              <thead class="sticky top-0 bg-slate-100 text-slate-700">
                <tr>
                  <th class="border border-slate-200 px-2.5 py-2 font-semibold">日期</th>
                  <th class="border border-slate-200 px-2.5 py-2 font-semibold">业务</th>
                  <th class="border border-slate-200 px-2.5 py-2 font-semibold">客户</th>
                  <th
                    v-for="cat in HARDWARE_CATEGORIES"
                    :key="cat"
                    class="border border-slate-200 px-2.5 py-2 font-semibold"
                  >
                    {{ cat }}
                  </th>
                  <th class="border border-slate-200 px-2.5 py-2 text-right font-semibold">台数</th>
                  <th class="border border-slate-200 px-2.5 py-2 text-right font-semibold">单台金额</th>
                  <th class="border border-slate-200 px-2.5 py-2 text-right font-semibold">金额</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="o in detailOrders" :key="o.id" class="hover:bg-slate-50">
                  <td class="whitespace-nowrap border border-slate-200 px-2.5 py-2 tabular-nums">{{ o.orderDate }}</td>
                  <td class="whitespace-nowrap border border-slate-200 px-2.5 py-2 font-medium">{{ o.salesperson }}</td>
                  <td class="border border-slate-200 px-2.5 py-2">{{ o.customer }}</td>
                  <td
                    v-for="cat in HARDWARE_CATEGORIES"
                    :key="cat"
                    class="border border-slate-200 px-2.5 py-2 text-slate-700"
                  >
                    {{ o.hardwareSummary?.[cat] || '-' }}
                  </td>
                  <td class="whitespace-nowrap border border-slate-200 px-2.5 py-2 text-right font-semibold tabular-nums">
                    {{ o.machineQty }}
                  </td>
                  <td class="whitespace-nowrap border border-slate-200 px-2.5 py-2 text-right tabular-nums">
                    {{ formatMoney(o.unitAmount) }}
                  </td>
                  <td class="whitespace-nowrap border border-slate-200 px-2.5 py-2 text-right font-bold text-blue-600 tabular-nums">
                    {{ formatMoney(o.totalAmount) }}
                  </td>
                </tr>
              </tbody>
              <tfoot class="bg-slate-100 font-semibold text-slate-900">
                <tr>
                  <td colspan="13" class="border border-slate-200 px-2.5 py-2">
                    合计（共 {{ detailArchive.orderCount }} 单）
                  </td>
                  <td class="border border-slate-200 px-2.5 py-2 text-right tabular-nums">
                    {{ detailArchive.totalMachines }}
                  </td>
                  <td class="border border-slate-200 px-2.5 py-2 text-right">-</td>
                  <td class="border border-slate-200 px-2.5 py-2 text-right text-blue-700 tabular-nums">
                    ¥ {{ formatMoney(detailArchive.totalAmount) }}
                  </td>
                </tr>
              </tfoot>
            </table>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Unarchive Confirmation Modal -->
    <Teleport to="body">
      <div
        v-if="pendingUnarchive"
        class="fixed inset-0 z-[60] flex items-center justify-center bg-slate-900/45 p-4"
      >
        <div class="w-full max-w-sm rounded-xl bg-white p-5 shadow-xl">
          <h3 class="text-base font-semibold text-slate-900">确认撤销归档？</h3>
          <p class="mt-2 text-sm text-slate-600">
            撤销归档「{{ pendingUnarchive.name }}」后，该批次内的 {{ pendingUnarchive.orderCount }} 条装机单将全部退回「当前统计」以便补录或修改，本归档批次记录将被移除。
          </p>
          <div class="mt-4 flex justify-end gap-2">
            <button
              type="button"
              :disabled="unarchiving"
              class="rounded-md border border-slate-300 px-3.5 py-1.5 text-sm text-slate-700 hover:bg-slate-50"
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
