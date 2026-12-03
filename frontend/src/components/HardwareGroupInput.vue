<script setup lang="ts">
import { Plus, Minus } from 'lucide-vue-next'
import type { model } from '../../wailsjs/go/models'
import SmartCombobox from './SmartCombobox.vue'

export interface HardwareRowItem {
  modelName: string
  quantity: number
}

const props = defineProps<{
  category: string
  rows: HardwareRowItem[]
  options: model.DictItemDTO[]
}>()

const emit = defineEmits<{
  'update:rows': [rows: HardwareRowItem[]]
}>()

function updateModelName(index: number, value: string) {
  const next = props.rows.map((r, i) => (i === index ? { ...r, modelName: value } : { ...r }))
  emit('update:rows', next)
}

function updateQuantity(index: number, event: Event) {
  const raw = Number((event.target as HTMLInputElement).value)
  const qty = Number.isFinite(raw) && raw >= 1 ? Math.floor(raw) : 1
  const next = props.rows.map((r, i) => (i === index ? { ...r, quantity: qty } : { ...r }))
  emit('update:rows', next)
}

function addRow() {
  const next = [...props.rows.map((r) => ({ ...r })), { modelName: '', quantity: 1 }]
  emit('update:rows', next)
}

function removeRow(index: number) {
  if (props.rows.length <= 1) {
    emit('update:rows', [{ modelName: '', quantity: 1 }])
    return
  }
  const next = props.rows.filter((_, i) => i !== index).map((r) => ({ ...r }))
  emit('update:rows', next)
}
</script>

<template>
  <div class="grid grid-cols-[68px_1fr] items-start gap-2.5 py-1.5">
    <label class="pt-1.5 text-right text-xs font-semibold text-slate-600 dark:text-slate-300">
      {{ category }}
    </label>
    <div class="space-y-1.5">
      <div
        v-for="(row, idx) in rows"
        :key="idx"
        class="flex items-center gap-1.5"
      >
        <div class="min-w-0 flex-1">
          <SmartCombobox
            :model-value="row.modelName"
            :options="options"
            :placeholder="`输入${category}型号（支持拼音首字母或关键词）`"
            @update:model-value="updateModelName(idx, $event)"
          />
        </div>
        <span class="text-xs font-medium text-slate-400">×</span>
        <input
          type="number"
          min="1"
          step="1"
          :value="row.quantity"
          aria-label="配件数量"
          class="w-16 rounded-md border border-slate-300 bg-white px-2 py-1.5 text-center text-sm text-slate-900 tabular-nums focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100"
          @input="updateQuantity(idx, $event)"
        />
        <button
          v-if="idx === 0"
          type="button"
          :title="`添加一行${category}`"
          class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-md border border-slate-200 bg-slate-50 text-slate-600 transition hover:border-blue-300 hover:bg-blue-50 hover:text-blue-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300 dark:hover:border-blue-600 dark:hover:bg-blue-950/60 dark:hover:text-blue-400"
          @click="addRow"
        >
          <Plus class="h-4 w-4" />
        </button>
        <button
          v-else
          type="button"
          title="删除此行"
          class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-md border border-slate-200 bg-slate-50 text-slate-500 transition hover:border-rose-300 hover:bg-rose-50 hover:text-rose-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-400 dark:hover:border-rose-700 dark:hover:bg-rose-950/60 dark:hover:text-rose-400"
          @click="removeRow(idx)"
        >
          <Minus class="h-4 w-4" />
        </button>
      </div>
    </div>
  </div>
</template>
