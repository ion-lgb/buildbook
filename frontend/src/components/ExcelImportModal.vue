<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { AlertCircle, CheckCircle2, FileSpreadsheet, FolderOpen, X } from 'lucide-vue-next'
import { CommitExcelImport } from '../../wailsjs/go/main/App'
import { model } from '../../wailsjs/go/models'
import { useDictStore } from '../composables/useDictStore'
import { useToast } from '../composables/useToast'
import { HARDWARE_CATEGORIES, formatMoney } from '../utils/format'

const props = withDefaults(
  defineProps<{
    visible: boolean
    preview: model.ExcelImportPreviewDTO | null
    defaultTargetMode?: 'active' | 'archive'
  }>(),
  {
    defaultTargetMode: 'active',
  }
)

const emit = defineEmits<{
  close: []
  reselect: []
  imported: [result: model.ExcelImportResultDTO]
}>()

const dictStore = useDictStore()
const toast = useToast()

const targetMode = ref<'active' | 'archive'>('active')
const archiveName = ref('')
const selectedRowNumbers = ref<number[]>([])
const submitting = ref(false)

const validRows = computed(() => (props.preview?.rows || []).filter((r) => r.valid))

const allValidSelected = computed(
  () => validRows.value.length > 0 && selectedRowNumbers.value.length === validRows.value.length
)

const selectedRows = computed(() => {
  const set = new Set(selectedRowNumbers.value)
  return validRows.value.filter((r) => set.has(r.rowNumber))
})

const selectedTotals = computed(() => {
  let machines = 0
  let amount = 0
  for (const r of selectedRows.value) {
    machines += r.machineQty
    amount = Math.round((amount + r.totalAmount) * 100) / 100
  }
  return {
    count: selectedRows.value.length,
    machines,
    amount,
  }
})

watch(
  () => [props.visible, props.preview, props.defaultTargetMode] as const,
  ([vis, prev, defMode]) => {
    if (!vis || !prev) return
    targetMode.value = defMode || 'active'
    archiveName.value = prev.suggestedArchiveName || ''
    selectedRowNumbers.value = (prev.rows || []).filter((r) => r.valid).map((r) => r.rowNumber)
  },
  { immediate: true }
)

function toggleSelectAll() {
  if (allValidSelected.value) {
    selectedRowNumbers.value = []
  } else {
    selectedRowNumbers.value = validRows.value.map((r) => r.rowNumber)
  }
}

function toggleRow(rowNum: number) {
  const idx = selectedRowNumbers.value.indexOf(rowNum)
  if (idx === -1) {
    selectedRowNumbers.value.push(rowNum)
  } else {
    selectedRowNumbers.value.splice(idx, 1)
  }
}

function hardwareChips(row: model.ExcelImportRowDTO): Array<{ cat: string; text: string }> {
  const list: Array<{ cat: string; text: string }> = []
  for (const cat of HARDWARE_CATEGORIES) {
    const val = (row.hardwareSummary?.[cat] || '').trim()
    if (val) {
      list.push({ cat, text: val })
    }
  }
  return list
}

async function handleCommit() {
  if (selectedRows.value.length === 0) {
    toast.error('请至少勾选一条可导入的装机单')
    return
  }
  if (targetMode.value === 'archive' && !archiveName.value.trim()) {
    toast.error('请填写归档批次名称')
    return
  }

  submitting.value = true
  try {
    const orders = selectedRows.value.map(
      (r) =>
        new model.SaveOrderReq({
          orderDate: r.orderDate,
          salesperson: r.salesperson,
          customer: r.customer,
          machineQty: r.machineQty,
          unitAmount: r.unitAmount,
          hardwareItems: (r.hardwareItems || []).map(
            (it) =>
              new model.HardwareItemInput({
                category: it.category,
                modelName: it.modelName,
                quantity: it.quantity,
              })
          ),
        })
    )

    const res = await CommitExcelImport(
      new model.ExcelImportReq({
        orders,
        targetMode: targetMode.value,
        archiveName: archiveName.value.trim(),
      })
    )

    await dictStore.refreshDict()
    if (res.archive) {
      toast.success(`已导入 ${res.importedCount} 单并生成归档「${res.archive.name}」`)
    } else {
      toast.success(`已导入 ${res.importedCount} 单到当前统计（共 ${res.totalMachines} 台）`)
    }
    emit('imported', res)
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="visible && preview"
      class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/45 p-4 backdrop-blur-[1px]"
    >
      <div class="flex h-[88vh] w-full max-w-6xl flex-col rounded-xl bg-white shadow-2xl ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-800">
        <!-- Header -->
        <div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 px-5 py-3.5 dark:border-slate-800">
          <div class="flex items-center gap-2.5">
            <div class="flex h-9 w-9 items-center justify-center rounded-lg bg-emerald-50 text-emerald-600 dark:bg-emerald-950/60 dark:text-emerald-400">
              <FileSpreadsheet class="h-5 w-5" />
            </div>
            <div>
              <h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">
                导入 Excel 装机统计预览
              </h3>
              <p class="text-xs text-slate-500 dark:text-slate-400">
                文件：<span class="font-medium text-slate-700 dark:text-slate-200">{{ preview.fileName }}</span>
                · 工作表：<span class="font-medium text-slate-700 dark:text-slate-200">{{ preview.sheetName }}</span>
              </p>
            </div>
          </div>

          <div class="flex items-center gap-2">
            <button
              type="button"
              :disabled="submitting"
              class="inline-flex items-center gap-1.5 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
              @click="emit('reselect')"
            >
              <FolderOpen class="h-3.5 w-3.5" />
              重新选择文件
            </button>
            <button
              type="button"
              :disabled="submitting"
              class="rounded-md p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-600 dark:hover:bg-slate-800 dark:hover:text-slate-300"
              @click="emit('close')"
            >
              <X class="h-5 w-5" />
            </button>
          </div>
        </div>

        <!-- Summary & Target Mode Bar -->
        <div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 bg-slate-50/70 px-5 py-3 dark:border-slate-800 dark:bg-slate-800/50">
          <div class="flex flex-wrap items-center gap-3 text-xs">
            <span class="rounded-md bg-white px-2.5 py-1 text-slate-600 ring-1 ring-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:ring-slate-700">
              解析 {{ preview.totalRows }} 行
            </span>
            <span class="rounded-md bg-emerald-50 px-2.5 py-1 font-medium text-emerald-700 ring-1 ring-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 dark:ring-emerald-900">
              可导入 {{ preview.validCount }} 行
            </span>
            <span
              v-if="preview.errorCount > 0"
              class="rounded-md bg-rose-50 px-2.5 py-1 font-medium text-rose-700 ring-1 ring-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:ring-rose-900"
            >
              异常跳过 {{ preview.errorCount }} 行
            </span>
            <span class="text-slate-600 tabular-nums dark:text-slate-300">
              已勾选：<span class="font-bold text-slate-900 dark:text-slate-100">{{ selectedTotals.count }}</span> 单 ·
              <span class="font-bold text-slate-900 dark:text-slate-100">{{ selectedTotals.machines }}</span> 台 ·
              <span class="font-bold text-blue-600 dark:text-blue-400">¥ {{ formatMoney(selectedTotals.amount) }}</span>
            </span>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <div class="inline-flex rounded-lg border border-slate-200 bg-white p-0.5 dark:border-slate-700 dark:bg-slate-900">
              <button
                type="button"
                class="rounded-md px-3 py-1 text-xs font-medium transition"
                :class="
                  targetMode === 'active'
                    ? 'bg-blue-600 text-white shadow-sm'
                    : 'text-slate-600 hover:text-slate-900 dark:text-slate-300 dark:hover:text-slate-100'
                "
                @click="targetMode = 'active'"
              >
                导入到当前统计
              </button>
              <button
                type="button"
                class="rounded-md px-3 py-1 text-xs font-medium transition"
                :class="
                  targetMode === 'archive'
                    ? 'bg-amber-600 text-white shadow-sm'
                    : 'text-slate-600 hover:text-slate-900 dark:text-slate-300 dark:hover:text-slate-100'
                "
                @click="targetMode = 'archive'"
              >
                直接生成历史归档
              </button>
            </div>

            <input
              v-if="targetMode === 'archive'"
              v-model="archiveName"
              type="text"
              placeholder="输入归档批次名称"
              class="w-64 rounded-md border border-amber-300 bg-white px-2.5 py-1 text-xs text-slate-900 focus:border-amber-500 focus:outline-none dark:border-amber-800 dark:bg-slate-800 dark:text-slate-100"
            />
          </div>
        </div>

        <!-- Preview Table -->
        <div class="flex-1 overflow-auto p-4">
          <table class="w-full border-collapse text-left text-xs">
            <thead class="sticky top-0 z-10 bg-slate-100 text-slate-700 shadow-[inset_0_-1px_0_0_rgb(226,232,240)] dark:bg-slate-800 dark:text-slate-200 dark:shadow-[inset_0_-1px_0_0_rgb(51,65,85)]">
              <tr>
                <th class="w-10 px-2.5 py-2.5 text-center">
                  <input
                    type="checkbox"
                    :checked="allValidSelected"
                    :disabled="validRows.length === 0"
                    class="h-3.5 w-3.5 rounded border-slate-300 text-blue-600 focus:ring-blue-500 dark:border-slate-600 dark:bg-slate-800"
                    @change="toggleSelectAll"
                  />
                </th>
                <th class="w-14 px-2.5 py-2.5 font-semibold">行号</th>
                <th class="w-28 px-2.5 py-2.5 font-semibold">日期</th>
                <th class="w-24 px-2.5 py-2.5 font-semibold">业务</th>
                <th class="w-32 px-2.5 py-2.5 font-semibold">客户</th>
                <th class="px-2.5 py-2.5 font-semibold">硬件配置摘要</th>
                <th class="w-16 px-2.5 py-2.5 text-right font-semibold">台数</th>
                <th class="w-24 px-2.5 py-2.5 text-right font-semibold">单台金额</th>
                <th class="w-24 px-2.5 py-2.5 text-right font-semibold">金额</th>
                <th class="w-48 px-2.5 py-2.5 font-semibold">校验状态</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-200 dark:divide-slate-800">
              <tr
                v-for="row in preview.rows"
                :key="row.rowNumber"
                :class="
                  !row.valid
                    ? 'bg-rose-50/50 dark:bg-rose-950/20'
                    : 'hover:bg-slate-50 dark:hover:bg-slate-800/60'
                "
              >
                <td class="px-2.5 py-2 text-center">
                  <input
                    type="checkbox"
                    :disabled="!row.valid"
                    :checked="row.valid && selectedRowNumbers.includes(row.rowNumber)"
                    class="h-3.5 w-3.5 rounded border-slate-300 text-blue-600 focus:ring-blue-500 disabled:opacity-40 dark:border-slate-600 dark:bg-slate-800"
                    @change="toggleRow(row.rowNumber)"
                  />
                </td>
                <td class="px-2.5 py-2 text-slate-500 tabular-nums dark:text-slate-400">#{{ row.rowNumber }}</td>
                <td class="whitespace-nowrap px-2.5 py-2 tabular-nums text-slate-700 dark:text-slate-300">
                  {{ row.orderDate || '-' }}
                </td>
                <td class="whitespace-nowrap px-2.5 py-2 font-medium text-slate-900 dark:text-slate-100">
                  {{ row.salesperson || '-' }}
                </td>
                <td class="px-2.5 py-2 text-slate-800 dark:text-slate-200">
                  {{ row.customer || '-' }}
                </td>
                <td class="px-2.5 py-2">
                  <div class="flex flex-wrap gap-1">
                    <span
                      v-for="chip in hardwareChips(row)"
                      :key="chip.cat"
                      class="inline-flex items-center rounded bg-slate-100 px-1.5 py-0.5 text-[11px] text-slate-700 dark:bg-slate-800 dark:text-slate-300"
                    >
                      <span class="mr-1 font-semibold text-slate-500 dark:text-slate-400">{{ chip.cat }}:</span>
                      {{ chip.text }}
                    </span>
                    <span v-if="hardwareChips(row).length === 0" class="text-slate-400">-</span>
                  </div>
                </td>
                <td class="whitespace-nowrap px-2.5 py-2 text-right font-semibold tabular-nums text-slate-900 dark:text-slate-100">
                  {{ row.machineQty }}
                </td>
                <td class="whitespace-nowrap px-2.5 py-2 text-right tabular-nums text-slate-700 dark:text-slate-300">
                  {{ formatMoney(row.unitAmount) }}
                </td>
                <td class="whitespace-nowrap px-2.5 py-2 text-right font-bold tabular-nums text-blue-600 dark:text-blue-400">
                  {{ formatMoney(row.totalAmount) }}
                </td>
                <td class="px-2.5 py-2">
                  <div v-if="!row.valid" class="space-y-0.5 text-[11px] text-rose-600 dark:text-rose-400">
                    <div v-for="(err, idx) in row.errors" :key="idx" class="flex items-start gap-1">
                      <AlertCircle class="mt-0.5 h-3 w-3 shrink-0" />
                      <span>{{ err }}</span>
                    </div>
                  </div>
                  <div v-else-if="row.warnings && row.warnings.length > 0" class="space-y-0.5 text-[11px] text-amber-700 dark:text-amber-300">
                    <div v-for="(w, idx) in row.warnings" :key="idx">{{ w }}</div>
                  </div>
                  <span v-else class="inline-flex items-center gap-1 text-[11px] text-emerald-700 dark:text-emerald-400">
                    <CheckCircle2 class="h-3.5 w-3.5" />
                    正常
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Footer -->
        <div class="flex flex-wrap items-center justify-between gap-3 border-t border-slate-200 bg-slate-50 px-5 py-3 dark:border-slate-800 dark:bg-slate-800/60">
          <p class="text-xs text-slate-500 dark:text-slate-400">
            导入前会自动在 <code class="font-mono">backups/</code> 创建数据库安全快照，并同步将业务、客户与硬件型号沉淀至联想词库。
          </p>
          <div class="flex items-center gap-2">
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
              :disabled="submitting || selectedTotals.count === 0"
              class="rounded-md bg-blue-600 px-4 py-1.5 text-sm font-medium text-white shadow-sm hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-50"
              @click="handleCommit"
            >
              {{ submitting ? '导入中...' : `确认导入 (${selectedTotals.count} 单)` }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>
