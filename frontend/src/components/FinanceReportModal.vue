<script setup lang="ts">
import { ref, watch } from 'vue'
import { Check, Copy, FileText, X } from 'lucide-vue-next'
import { useToast } from '../composables/useToast'
import { formatMoney } from '../utils/format'
import { copyTextToClipboard } from '../utils/report'

const props = withDefaults(
  defineProps<{
    visible: boolean
    title?: string
    reportText: string
    totalMachines: number
    gpuMachines: number
    totalAmount: number
  }>(),
  {
    title: '财务结算汇报文本',
  }
)

const emit = defineEmits<{
  close: []
}>()

const toast = useToast()
const editableText = ref('')
const copied = ref(false)

watch(
  () => [props.visible, props.reportText] as const,
  ([vis, text]) => {
    if (vis) {
      editableText.value = text
      copied.value = false
    }
  },
  { immediate: true }
)

async function handleCopy() {
  try {
    await copyTextToClipboard(editableText.value)
    copied.value = true
    toast.success('财务汇报文本已复制到剪贴板')
    window.setTimeout(() => {
      copied.value = false
    }, 1800)
  } catch (err: any) {
    toast.error(err?.message || String(err))
  }
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="visible"
      class="fixed inset-0 z-[70] flex items-center justify-center bg-slate-900/45 p-4 backdrop-blur-[1px]"
    >
      <div class="w-full max-w-lg rounded-xl bg-white shadow-2xl ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-800">
        <div class="flex items-center justify-between border-b border-slate-200 px-5 py-3.5 dark:border-slate-800">
          <div class="flex items-center gap-2">
            <div class="flex h-8 w-8 items-center justify-center rounded-lg bg-emerald-50 text-emerald-600 dark:bg-emerald-950/60 dark:text-emerald-400">
              <FileText class="h-4 w-4" />
            </div>
            <h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">{{ title }}</h3>
          </div>
          <button
            type="button"
            class="rounded-md p-1 text-slate-400 hover:bg-slate-100 hover:text-slate-600 dark:hover:bg-slate-800 dark:hover:text-slate-300"
            @click="emit('close')"
          >
            <X class="h-4 w-4" />
          </button>
        </div>

        <div class="space-y-3 px-5 py-4">
          <div class="grid grid-cols-3 gap-2 rounded-lg border border-slate-200 bg-slate-50 p-2.5 text-center dark:border-slate-800 dark:bg-slate-800/70">
            <div>
              <div class="text-[11px] text-slate-500 dark:text-slate-400">总台数</div>
              <div class="mt-0.5 text-sm font-bold text-slate-900 tabular-nums dark:text-slate-100">
                {{ totalMachines }} 台
              </div>
            </div>
            <div>
              <div class="text-[11px] text-slate-500 dark:text-slate-400">含 GPU 台数</div>
              <div class="mt-0.5 text-sm font-bold text-indigo-600 tabular-nums dark:text-indigo-400">
                {{ gpuMachines }} 台
              </div>
            </div>
            <div>
              <div class="text-[11px] text-slate-500 dark:text-slate-400">总金额</div>
              <div class="mt-0.5 text-sm font-bold text-blue-600 tabular-nums dark:text-blue-400">
                ¥ {{ formatMoney(totalAmount) }}
              </div>
            </div>
          </div>

          <div>
            <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>可直接编辑微调后再复制发群</span>
              <span>已按业务员自动统计 GPU 台数</span>
            </div>
            <textarea
              v-model="editableText"
              rows="11"
              class="w-full rounded-lg border border-slate-300 bg-slate-50/50 p-3 font-mono text-xs leading-relaxed text-slate-800 focus:border-blue-500 focus:bg-white focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100 dark:focus:bg-slate-800"
            ></textarea>
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 border-t border-slate-200 bg-slate-50 px-5 py-3 dark:border-slate-800 dark:bg-slate-800/60">
          <button
            type="button"
            class="rounded-md border border-slate-300 bg-white px-4 py-1.5 text-sm font-medium text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
            @click="emit('close')"
          >
            关闭
          </button>
          <button
            type="button"
            class="inline-flex items-center gap-1.5 rounded-md bg-emerald-600 px-4 py-1.5 text-sm font-medium text-white shadow-sm hover:bg-emerald-700"
            @click="handleCopy"
          >
            <Check v-if="copied" class="h-4 w-4" />
            <Copy v-else class="h-4 w-4" />
            {{ copied ? '已复制' : '复制到剪贴板' }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
