<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { BarChart3, Cpu, FileText, RefreshCw, TrendingUp } from 'lucide-vue-next'
import { GetAnalytics } from '../../wailsjs/go/main/App'
import { model } from '../../wailsjs/go/models'
import FinanceReportModal from '../components/FinanceReportModal.vue'
import { useToast } from '../composables/useToast'
import { formatMoney } from '../utils/format'
import { formatFinanceReportFromStats } from '../utils/report'

type ScopeType = 'active' | 'archived' | 'all'

const toast = useToast()

const scope = ref<ScopeType>('active')
const loading = ref(false)
const data = ref<model.AnalyticsResponse>(
  new model.AnalyticsResponse({
    scope: 'active',
    summary: { orderCount: 0, totalMachines: 0, totalAmount: 0 },
    gpuMachines: 0,
    bySalesperson: [],
    byCustomer: [],
    trends: [],
  })
)

const reportModalVisible = ref(false)
const reportText = ref('')
const reportTotals = reactive({
  totalMachines: 0,
  gpuMachines: 0,
  totalAmount: 0,
})

const scopeTabs: Array<{ key: ScopeType; label: string }> = [
  { key: 'active', label: '当前未归档' },
  { key: 'archived', label: '历史已归档' },
  { key: 'all', label: '全部累计' },
]

const maxSalesAmount = computed(() =>
  Math.max(1, ...(data.value.bySalesperson || []).map((r) => r.totalAmount))
)
const maxCustomerAmount = computed(() =>
  Math.max(1, ...(data.value.byCustomer || []).map((r) => r.totalAmount))
)
const maxTrendAmount = computed(() =>
  Math.max(1, ...(data.value.trends || []).map((t) => t.totalAmount))
)
const maxTrendMachines = computed(() =>
  Math.max(1, ...(data.value.trends || []).map((t) => t.totalMachines))
)

async function fetchAnalytics() {
  loading.value = true
  try {
    data.value = await GetAnalytics(scope.value)
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    loading.value = false
  }
}

function switchScope(next: ScopeType) {
  scope.value = next
  fetchAnalytics()
}

function openFinanceReport() {
  if ((data.value.bySalesperson || []).length === 0) {
    toast.info('当前统计范围暂无装机数据')
    return
  }
  const rows = data.value.bySalesperson.map((r) => ({
    name: r.name,
    totalMachines: r.totalMachines,
    gpuMachines: r.gpuMachines,
    totalAmount: r.totalAmount,
  }))
  reportTotals.totalMachines = data.value.summary?.totalMachines || 0
  reportTotals.gpuMachines = data.value.gpuMachines || 0
  reportTotals.totalAmount = data.value.summary?.totalAmount || 0
  reportText.value = formatFinanceReportFromStats(
    rows,
    reportTotals.totalMachines,
    reportTotals.gpuMachines,
    reportTotals.totalAmount
  )
  reportModalVisible.value = true
}

onMounted(() => {
  fetchAnalytics()
})

defineExpose({
  refresh: fetchAnalytics,
})
</script>

<template>
  <div class="flex h-full flex-col gap-4 overflow-y-auto p-4">
    <!-- Header & Scope Switcher -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-3">
        <div class="flex h-9 w-9 items-center justify-center rounded-lg bg-blue-50 text-blue-600 dark:bg-blue-950/60 dark:text-blue-400">
          <BarChart3 class="h-5 w-5" />
        </div>
        <div>
          <h2 class="text-base font-semibold text-slate-900 dark:text-slate-100">业务与客户统计看板</h2>
          <p class="text-xs text-slate-500 dark:text-slate-400">
            按业务员、客户汇总单数、台数、GPU 机型占比与结算金额，并展示历史周期走势
          </p>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <div class="inline-flex rounded-lg border border-slate-200 bg-white p-0.5 shadow-sm dark:border-slate-800 dark:bg-slate-900">
          <button
            v-for="tab in scopeTabs"
            :key="tab.key"
            type="button"
            class="rounded-md px-3 py-1.5 text-xs font-medium transition"
            :class="
              scope === tab.key
                ? 'bg-blue-600 text-white shadow-sm'
                : 'text-slate-600 hover:text-slate-900 dark:text-slate-300 dark:hover:text-slate-100'
            "
            @click="switchScope(tab.key)"
          >
            {{ tab.label }}
          </button>
        </div>
        <button
          type="button"
          :disabled="loading"
          class="inline-flex items-center gap-1 rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
          @click="fetchAnalytics"
        >
          <RefreshCw class="h-3.5 w-3.5" :class="loading ? 'animate-spin' : ''" />
          刷新
        </button>
        <button
          type="button"
          :disabled="(data.bySalesperson || []).length === 0"
          class="inline-flex items-center gap-1.5 rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-1.5 text-xs font-medium text-emerald-800 hover:bg-emerald-100 disabled:opacity-50 dark:border-emerald-900/60 dark:bg-emerald-950/60 dark:text-emerald-300 dark:hover:bg-emerald-900/60"
          @click="openFinanceReport"
        >
          <FileText class="h-3.5 w-3.5 text-emerald-600 dark:text-emerald-400" />
          复制财务汇报
        </button>
      </div>
    </div>

    <!-- KPI Cards -->
    <div class="grid grid-cols-2 gap-3 md:grid-cols-4">
      <div class="rounded-xl border border-slate-200 bg-white px-4 py-3 shadow-sm dark:border-slate-800 dark:bg-slate-900">
        <div class="text-xs font-medium text-slate-500 dark:text-slate-400">总单数</div>
        <div class="mt-1 text-2xl font-bold text-slate-900 tabular-nums dark:text-slate-100">
          {{ data.summary?.orderCount || 0 }}
          <span class="text-xs font-normal text-slate-400 dark:text-slate-500">单</span>
        </div>
      </div>
      <div class="rounded-xl border border-slate-200 bg-white px-4 py-3 shadow-sm dark:border-slate-800 dark:bg-slate-900">
        <div class="text-xs font-medium text-slate-500 dark:text-slate-400">总装配台数</div>
        <div class="mt-1 text-2xl font-bold text-slate-900 tabular-nums dark:text-slate-100">
          {{ data.summary?.totalMachines || 0 }}
          <span class="text-xs font-normal text-slate-400 dark:text-slate-500">台</span>
        </div>
      </div>
      <div class="rounded-xl border border-indigo-100 bg-indigo-50/70 px-4 py-3 shadow-sm dark:border-indigo-900/60 dark:bg-indigo-950/40">
        <div class="flex items-center gap-1 text-xs font-medium text-indigo-700 dark:text-indigo-300">
          <Cpu class="h-3.5 w-3.5" />
          含 GPU 机型台数
        </div>
        <div class="mt-1 text-2xl font-bold text-indigo-700 tabular-nums dark:text-indigo-300">
          {{ data.gpuMachines || 0 }}
          <span class="text-xs font-normal text-indigo-400">台</span>
        </div>
      </div>
      <div class="rounded-xl border border-blue-100 bg-blue-50/70 px-4 py-3 shadow-sm dark:border-blue-900/60 dark:bg-blue-950/40">
        <div class="text-xs font-medium text-blue-700 dark:text-blue-300">总提成金额</div>
        <div class="mt-1 text-2xl font-bold text-blue-600 tabular-nums dark:text-blue-400">
          ¥ {{ formatMoney(data.summary?.totalAmount || 0) }}
        </div>
      </div>
    </div>

    <!-- Side-by-side Breakdowns -->
    <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
      <!-- By Salesperson -->
      <div class="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm dark:border-slate-800 dark:bg-slate-900">
        <div class="border-b border-slate-200 px-4 py-3 dark:border-slate-800">
          <h3 class="text-sm font-semibold text-slate-900 dark:text-slate-100">按业务员汇总</h3>
        </div>
        <div class="max-h-72 overflow-auto">
          <table class="w-full border-collapse text-left text-xs">
            <thead class="sticky top-0 bg-slate-50 text-slate-600 shadow-[inset_0_-1px_0_0_rgb(226,232,240)] dark:bg-slate-800 dark:text-slate-300 dark:shadow-[inset_0_-1px_0_0_rgb(51,65,85)]">
              <tr>
                <th class="px-4 py-2 font-semibold">业务员</th>
                <th class="px-3 py-2 text-right font-semibold">单数</th>
                <th class="px-3 py-2 text-right font-semibold">总台数</th>
                <th class="px-3 py-2 text-right font-semibold">GPU台数</th>
                <th class="px-4 py-2 text-right font-semibold">总金额</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100 dark:divide-slate-800">
              <tr v-if="(data.bySalesperson || []).length === 0">
                <td colspan="5" class="px-4 py-8 text-center text-slate-400">暂无数据</td>
              </tr>
              <tr v-for="row in data.bySalesperson" :key="row.name" class="hover:bg-slate-50 dark:hover:bg-slate-800/60">
                <td class="px-4 py-2.5">
                  <div class="font-medium text-slate-900 dark:text-slate-100">{{ row.name }}</div>
                  <div class="mt-1 h-1.5 w-full overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800">
                    <div
                      class="h-full rounded-full bg-blue-500"
                      :style="{ width: `${Math.max(4, (row.totalAmount / maxSalesAmount) * 100)}%` }"
                    ></div>
                  </div>
                </td>
                <td class="px-3 py-2.5 text-right text-slate-600 tabular-nums dark:text-slate-300">{{ row.orderCount }}</td>
                <td class="px-3 py-2.5 text-right font-semibold text-slate-900 tabular-nums dark:text-slate-100">{{ row.totalMachines }}</td>
                <td class="px-3 py-2.5 text-right text-indigo-600 tabular-nums dark:text-indigo-400">{{ row.gpuMachines }}</td>
                <td class="px-4 py-2.5 text-right font-bold text-blue-600 tabular-nums dark:text-blue-400">
                  ¥ {{ formatMoney(row.totalAmount) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- By Customer -->
      <div class="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm dark:border-slate-800 dark:bg-slate-900">
        <div class="border-b border-slate-200 px-4 py-3 dark:border-slate-800">
          <h3 class="text-sm font-semibold text-slate-900 dark:text-slate-100">按客户汇总</h3>
        </div>
        <div class="max-h-72 overflow-auto">
          <table class="w-full border-collapse text-left text-xs">
            <thead class="sticky top-0 bg-slate-50 text-slate-600 shadow-[inset_0_-1px_0_0_rgb(226,232,240)] dark:bg-slate-800 dark:text-slate-300 dark:shadow-[inset_0_-1px_0_0_rgb(51,65,85)]">
              <tr>
                <th class="px-4 py-2 font-semibold">客户</th>
                <th class="px-3 py-2 text-right font-semibold">单数</th>
                <th class="px-3 py-2 text-right font-semibold">总台数</th>
                <th class="px-3 py-2 text-right font-semibold">GPU台数</th>
                <th class="px-4 py-2 text-right font-semibold">总金额</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100 dark:divide-slate-800">
              <tr v-if="(data.byCustomer || []).length === 0">
                <td colspan="5" class="px-4 py-8 text-center text-slate-400">暂无数据</td>
              </tr>
              <tr v-for="row in data.byCustomer" :key="row.name" class="hover:bg-slate-50 dark:hover:bg-slate-800/60">
                <td class="px-4 py-2.5">
                  <div class="font-medium text-slate-900 dark:text-slate-100">{{ row.name }}</div>
                  <div class="mt-1 h-1.5 w-full overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800">
                    <div
                      class="h-full rounded-full bg-emerald-500"
                      :style="{ width: `${Math.max(4, (row.totalAmount / maxCustomerAmount) * 100)}%` }"
                    ></div>
                  </div>
                </td>
                <td class="px-3 py-2.5 text-right text-slate-600 tabular-nums dark:text-slate-300">{{ row.orderCount }}</td>
                <td class="px-3 py-2.5 text-right font-semibold text-slate-900 tabular-nums dark:text-slate-100">{{ row.totalMachines }}</td>
                <td class="px-3 py-2.5 text-right text-indigo-600 tabular-nums dark:text-indigo-400">{{ row.gpuMachines }}</td>
                <td class="px-4 py-2.5 text-right font-bold text-emerald-700 tabular-nums dark:text-emerald-400">
                  ¥ {{ formatMoney(row.totalAmount) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Historical Archive Trends -->
    <div class="rounded-xl border border-slate-200 bg-white p-4 shadow-sm dark:border-slate-800 dark:bg-slate-900">
      <div class="mb-3 flex items-center justify-between">
        <div class="flex items-center gap-2">
          <TrendingUp class="h-4 w-4 text-blue-600 dark:text-blue-400" />
          <h3 class="text-sm font-semibold text-slate-900 dark:text-slate-100">历史归档周期走势</h3>
        </div>
        <div class="flex items-center gap-3 text-[11px] text-slate-500 dark:text-slate-400">
          <span class="inline-flex items-center gap-1">
            <span class="h-2.5 w-2.5 rounded-sm bg-blue-500"></span> 金额
          </span>
          <span class="inline-flex items-center gap-1">
            <span class="h-2.5 w-2.5 rounded-sm bg-emerald-500"></span> 台数
          </span>
        </div>
      </div>

      <div v-if="(data.trends || []).length === 0" class="py-8 text-center text-xs text-slate-400">
        暂无历史归档批次走势（在「当前统计」执行一次归档后将自动生成周期对比图表）
      </div>

      <div v-else class="space-y-2.5">
        <div
          v-for="item in data.trends"
          :key="item.archiveId"
          class="grid grid-cols-[minmax(160px,240px)_1fr_170px] items-center gap-3 text-xs"
        >
          <div class="truncate">
            <div class="truncate font-medium text-slate-800 dark:text-slate-200">{{ item.name }}</div>
            <div class="text-[11px] text-slate-400 tabular-nums dark:text-slate-500">{{ item.startDate }} ~ {{ item.endDate }}</div>
          </div>

          <div class="space-y-1">
            <div class="h-2.5 w-full overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800">
              <div
                class="h-full rounded-full bg-blue-500 transition-all"
                :style="{ width: `${Math.max(3, (item.totalAmount / maxTrendAmount) * 100)}%` }"
              ></div>
            </div>
            <div class="h-2 w-full overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800">
              <div
                class="h-full rounded-full bg-emerald-500 transition-all"
                :style="{ width: `${Math.max(3, (item.totalMachines / maxTrendMachines) * 100)}%` }"
              ></div>
            </div>
          </div>

          <div class="text-right tabular-nums">
            <div class="font-bold text-blue-600 dark:text-blue-400">¥ {{ formatMoney(item.totalAmount) }}</div>
            <div class="text-[11px] text-slate-500 dark:text-slate-400">
              {{ item.totalMachines }} 台（GPU {{ item.gpuMachines }}）
            </div>
          </div>
        </div>
      </div>
    </div>

    <FinanceReportModal
      :visible="reportModalVisible"
      title="统计看板 · 财务结算汇报"
      :report-text="reportText"
      :total-machines="reportTotals.totalMachines"
      :gpu-machines="reportTotals.gpuMachines"
      :total-amount="reportTotals.totalAmount"
      @close="reportModalVisible = false"
    />
  </div>
</template>
