<script setup lang="ts">
import { ref, watch } from 'vue'
import { Archive, X } from 'lucide-vue-next'
import type { model } from '../../wailsjs/go/models'
import { formatMoney } from '../utils/format'

const props = defineProps<{
  visible: boolean
  suggestedName: string
  summary: model.SummaryDTO
  submitting: boolean
}>()

const emit = defineEmits<{
  close: []
  confirm: [name: string]
}>()

const archiveName = ref('')

watch(
  () => [props.visible, props.suggestedName] as const,
  ([vis, name]) => {
    if (vis) {
      archiveName.value = name || ''
    }
  },
  { immediate: true }
)

function handleConfirm() {
  emit('confirm', archiveName.value.trim())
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
            <h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">归档并导出 Excel</h3>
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
          <div class="grid grid-cols-3 gap-2 rounded-lg border border-slate-200 bg-slate-50 p-3 text-center dark:border-slate-800 dark:bg-slate-800/70">
            <div>
              <div class="text-xs text-slate-500 dark:text-slate-400">本批单数</div>
              <div class="mt-0.5 text-base font-bold text-slate-900 tabular-nums dark:text-slate-100">
                {{ summary.orderCount }}
              </div>
            </div>
            <div>
              <div class="text-xs text-slate-500 dark:text-slate-400">本批台数</div>
              <div class="mt-0.5 text-base font-bold text-slate-900 tabular-nums dark:text-slate-100">
                {{ summary.totalMachines }}
              </div>
            </div>
            <div>
              <div class="text-xs text-slate-500 dark:text-slate-400">本批金额</div>
              <div class="mt-0.5 text-base font-bold text-blue-600 tabular-nums dark:text-blue-400">
                ¥ {{ formatMoney(summary.totalAmount) }}
              </div>
            </div>
          </div>

          <div>
            <label class="mb-1.5 block text-xs font-semibold text-slate-700 dark:text-slate-300">
              归档批次名称
            </label>
            <input
              v-model="archiveName"
              type="text"
              placeholder="例如：2026-12-01 至 2026-12-25 装机统计"
              class="w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100"
              @keydown.enter.prevent="handleConfirm"
            />
          </div>

          <p class="rounded-md bg-amber-50/80 px-3 py-2 text-xs leading-relaxed text-amber-800 dark:bg-amber-950/50 dark:text-amber-300">
            确认后将先弹出 Excel 保存路径选择框；若取消保存，本次归档会自动中止，当前统计数据不会受影响。导出成功后本批记录将封存至「历史归档」并清空当前统计。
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
            :disabled="submitting"
            class="rounded-md bg-amber-600 px-4 py-1.5 text-sm font-medium text-white hover:bg-amber-700 disabled:opacity-50"
            @click="handleConfirm"
          >
            {{ submitting ? '处理中...' : '选择路径并归档导出' }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
