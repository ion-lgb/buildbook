<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Archive, Calendar, X } from 'lucide-vue-next'
import type { model } from '../../wailsjs/go/models'
import { formatMoney, todayString } from '../utils/format'

const props = defineProps<{
  visible: boolean
  orders: model.OrderDTO[]
  preselectedCount: number
  totalActiveCount: number
  submitting: boolean
}>()

const emit = defineEmits<{
  close: []
  confirm: [payload: { name: string; orderIds: number[] }]
}>()

const scopeMode = ref<'all' | 'cutoff'>('all')
const cutoffDate = ref(todayString())
const archiveName = ref('')
const userEditedName = ref(false)

const targetOrders = computed(() => {
  if (props.preselectedCount > 0 || scopeMode.value === 'all') {
    return props.orders
  }
  if (!cutoffDate.value) return props.orders
  return props.orders.filter((o) => o.orderDate <= cutoffDate.value)
})

const computedSummary = computed(() => {
  let totalMachines = 0
  let totalAmount = 0
  for (const o of targetOrders.value) {
    totalMachines += o.machineQty
    totalAmount = Math.round((totalAmount + o.totalAmount) * 100) / 100
  }
  return {
    orderCount: targetOrders.value.length,
    totalMachines,
    totalAmount,
  }
})

const remainingCount = computed(() => Math.max(0, props.totalActiveCount - targetOrders.value.length))

const isPartial = computed(
  () => props.preselectedCount > 0 || (scopeMode.value === 'cutoff' && remainingCount.value > 0)
)

function buildSuggestedName(list: model.OrderDTO[]): string {
  if (list.length === 0) return ''
  let minDate = list[0].orderDate
  let maxDate = list[0].orderDate
  for (const o of list) {
    if (o.orderDate < minDate) minDate = o.orderDate
    if (o.orderDate > maxDate) maxDate = o.orderDate
  }
  return `${minDate} 至 ${maxDate} 装机统计`
}

watch(
  () => props.visible,
  (vis) => {
    if (!vis) return
    scopeMode.value = 'all'
    userEditedName.value = false
    const latestDate = props.orders.reduce(
      (max, o) => (o.orderDate > max ? o.orderDate : max),
      ''
    )
    cutoffDate.value = latestDate || todayString()
    archiveName.value = buildSuggestedName(targetOrders.value)
  },
  { immediate: true }
)

watch([scopeMode, cutoffDate, () => props.orders], () => {
  if (!props.visible || userEditedName.value) return
  archiveName.value = buildSuggestedName(targetOrders.value)
})

function handleNameInput(e: Event) {
  userEditedName.value = true
  archiveName.value = (e.target as HTMLInputElement).value
}

function handleConfirm() {
  if (targetOrders.value.length === 0) return
  const orderIds =
    props.preselectedCount > 0 || scopeMode.value === 'cutoff'
      ? targetOrders.value.map((o) => o.id)
      : []
  emit('confirm', {
    name: archiveName.value.trim(),
    orderIds,
  })
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="visible"
      class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4 backdrop-blur-[1px]"
    >
      <div class="w-full max-w-md rounded-xl bg-white shadow-xl ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-800">
        <div class="flex items-center justify-between border-b border-slate-200 px-5 py-3.5 dark:border-slate-800">
          <div class="flex items-center gap-2">
            <div class="flex h-8 w-8 items-center justify-center rounded-lg bg-amber-50 text-amber-600 dark:bg-amber-950/60 dark:text-amber-400">
              <Archive class="h-4 w-4" />
            </div>
            <h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">
              {{ preselectedCount > 0 ? '部分归档并导出 Excel' : '归档并导出 Excel' }}
            </h3>
          </div>
          <button
            type="button"
            class="rounded-md p-1 text-slate-400 hover:bg-slate-100 hover:text-slate-600 dark:hover:bg-slate-800 dark:hover:text-slate-300"
            @click="emit('close')"
          >
            <X class="h-4 w-4" />
          </button>
        </div>

        <div class="space-y-4 px-5 py-4">
          <!-- Partial / Scope Banner or Switcher -->
          <div
            v-if="preselectedCount > 0"
            class="rounded-lg border border-blue-200 bg-blue-50/70 px-3 py-2 text-xs text-blue-800 dark:border-blue-900/60 dark:bg-blue-950/40 dark:text-blue-300"
          >
            部分归档：已勾选 <span class="font-bold">{{ preselectedCount }}</span> 单
            <span v-if="remainingCount > 0">（其余 {{ remainingCount }} 单保留在当前统计）</span>
          </div>

          <div v-else class="space-y-2">
            <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300">归档范围</label>
            <div class="grid grid-cols-2 gap-1.5 rounded-lg border border-slate-200 bg-slate-50 p-1 dark:border-slate-700 dark:bg-slate-800/70">
              <button
                type="button"
                class="rounded-md py-1.5 text-xs font-medium transition"
                :class="
                  scopeMode === 'all'
                    ? 'bg-white text-slate-900 shadow-sm dark:bg-slate-700 dark:text-slate-100'
                    : 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-200'
                "
                @click="scopeMode = 'all'"
              >
                全部未归档 ({{ totalActiveCount }} 单)
              </button>
              <button
                type="button"
                class="rounded-md py-1.5 text-xs font-medium transition"
                :class="
                  scopeMode === 'cutoff'
                    ? 'bg-white text-slate-900 shadow-sm dark:bg-slate-700 dark:text-slate-100'
                    : 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-200'
                "
                @click="scopeMode = 'cutoff'"
              >
                按截止日期部分归档
              </button>
            </div>

            <div
              v-if="scopeMode === 'cutoff'"
              class="flex items-center justify-between gap-2 rounded-lg border border-slate-200 bg-slate-50/70 px-3 py-2 dark:border-slate-700 dark:bg-slate-800/50"
            >
              <div class="flex items-center gap-1.5 text-xs text-slate-600 dark:text-slate-300">
                <Calendar class="h-3.5 w-3.5 text-slate-400" />
                <span>归档截止日期（含当日）：</span>
              </div>
              <input
                v-model="cutoffDate"
                type="date"
                class="rounded-md border border-slate-300 bg-white px-2 py-1 text-xs text-slate-800 focus:border-blue-500 focus:outline-none dark:border-slate-600 dark:bg-slate-800 dark:text-slate-100"
              />
            </div>
          </div>

          <div class="grid grid-cols-3 gap-2 rounded-lg border border-slate-200 bg-slate-50 p-3 text-center dark:border-slate-800 dark:bg-slate-800/70">
            <div>
              <div class="text-xs text-slate-500 dark:text-slate-400">本批单数</div>
              <div class="mt-0.5 text-base font-bold text-slate-900 tabular-nums dark:text-slate-100">
                {{ computedSummary.orderCount }}
              </div>
            </div>
            <div>
              <div class="text-xs text-slate-500 dark:text-slate-400">本批台数</div>
              <div class="mt-0.5 text-base font-bold text-slate-900 tabular-nums dark:text-slate-100">
                {{ computedSummary.totalMachines }}
              </div>
            </div>
            <div>
              <div class="text-xs text-slate-500 dark:text-slate-400">本批金额</div>
              <div class="mt-0.5 text-base font-bold text-blue-600 tabular-nums dark:text-blue-400">
                ¥ {{ formatMoney(computedSummary.totalAmount) }}
              </div>
            </div>
          </div>

          <div>
            <label class="mb-1.5 block text-xs font-semibold text-slate-700 dark:text-slate-300">
              归档批次名称
            </label>
            <input
              :value="archiveName"
              type="text"
              placeholder="例如：2026-12-01 至 2026-12-25 装机统计"
              class="w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100"
              @input="handleNameInput"
              @keydown.enter.prevent="handleConfirm"
            />
          </div>

          <p class="rounded-md bg-amber-50/80 px-3 py-2 text-xs leading-relaxed text-amber-800 dark:bg-amber-950/50 dark:text-amber-300">
            <template v-if="computedSummary.orderCount === 0">
              当前选定范围内没有可归档的装机单，请调整截止日期或勾选记录。
            </template>
            <template v-else-if="isPartial">
              确认后将先弹出 Excel 保存路径选择框；若取消保存，本次归档会自动中止。导出成功后仅封存本批 {{ computedSummary.orderCount }} 单，其余 {{ remainingCount }} 单将继续保留在「当前统计」。
            </template>
            <template v-else>
              确认后将先弹出 Excel 保存路径选择框；若取消保存，本次归档会自动中止，当前统计数据不会受影响。导出成功后本批记录将封存至「历史归档」并清空当前统计。
            </template>
          </p>
        </div>

        <div class="flex items-center justify-end gap-2 border-t border-slate-200 bg-slate-50 px-5 py-3 dark:border-slate-800 dark:bg-slate-800/60">
          <button
            type="button"
            :disabled="submitting"
            class="rounded-md border border-slate-300 bg-white px-4 py-1.5 text-sm font-medium text-slate-700 hover:bg-slate-100 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
            @click="emit('close')"
          >
            取消
          </button>
          <button
            type="button"
            :disabled="submitting || computedSummary.orderCount === 0"
            class="rounded-md bg-amber-600 px-4 py-1.5 text-sm font-medium text-white hover:bg-amber-700 disabled:cursor-not-allowed disabled:opacity-50"
            @click="handleConfirm"
          >
            {{ submitting ? '处理中...' : '选择路径并归档导出' }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
