<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { BookmarkPlus, ClipboardPaste, Sparkles, X } from 'lucide-vue-next'
import { CreateOrder, SaveTemplate, UpdateOrder } from '../../wailsjs/go/main/App'
import { model } from '../../wailsjs/go/models'
import { useDictStore } from '../composables/useDictStore'
import { useToast } from '../composables/useToast'
import {
  HARDWARE_CATEGORIES,
  formatMoney,
  hardwareDictType,
  todayString,
} from '../utils/format'
import { parseOrderConfigText } from '../utils/textParser'
import HardwareGroupInput, { type HardwareRowItem } from './HardwareGroupInput.vue'
import SmartCombobox from './SmartCombobox.vue'

export type DrawerMode = 'create' | 'edit' | 'duplicate'

const props = defineProps<{
  visible: boolean
  mode: DrawerMode
  initialOrder: model.OrderDTO | null
  templates: model.TemplateDTO[]
}>()

const emit = defineEmits<{
  close: []
  saved: [order: model.OrderDTO]
  savedAndContinue: [order: model.OrderDTO]
  templateSaved: []
}>()

const PRESET_STORAGE_KEY = 'buildbook_unit_amount_presets'
const DEFAULT_PRESETS = [30, 50, 80, 100]

function loadPresets(): number[] {
  try {
    const raw = localStorage.getItem(PRESET_STORAGE_KEY)
    if (!raw) return [...DEFAULT_PRESETS]
    const parsed = JSON.parse(raw)
    if (Array.isArray(parsed)) {
      const nums = parsed
        .map((v) => Number(v))
        .filter((n) => Number.isFinite(n) && n > 0)
      if (nums.length > 0) return Array.from(new Set(nums)).sort((a, b) => a - b)
    }
  } catch {
    // Ignore storage errors
  }
  return [...DEFAULT_PRESETS]
}

const dictStore = useDictStore()
const toast = useToast()

const saving = ref(false)
const selectedTemplateId = ref<string>('')
const showSaveTemplateBox = ref(false)
const newTemplateName = ref('')
const savingTemplate = ref(false)
const keepBasicOnContinue = ref(true)
const amountPresets = ref<number[]>(loadPresets())
const editingPresets = ref(false)
const newPresetInput = ref<number | null>(null)

const showTextParser = ref(false)
const rawPasteText = ref('')
const matchDictOnParse = ref(true)
const replaceHardwareOnParse = ref(false)

const parsedPreview = computed(() =>
  parseOrderConfigText(rawPasteText.value, {
    dictMap: dictStore.state.dictMap,
    matchDict: matchDictOnParse.value,
  })
)

const hasParsedContent = computed(() => {
  const p = parsedPreview.value
  return Boolean(
    p.orderDate ||
      p.salesperson ||
      p.customer ||
      p.machineQty !== undefined ||
      p.unitAmount !== undefined ||
      p.hardwareItems.length > 0
  )
})

async function pasteFromClipboard() {
  try {
    if (navigator.clipboard && navigator.clipboard.readText) {
      const text = await navigator.clipboard.readText()
      if (text) {
        rawPasteText.value = text
        return
      }
      toast.info('剪贴板为空')
      return
    }
    toast.info('请直接在下方文本框中使用 ⌘/Ctrl+V 粘贴')
  } catch {
    toast.info('请直接在下方文本框中使用 ⌘/Ctrl+V 粘贴')
  }
}

function applyParsedConfig() {
  const p = parsedPreview.value
  if (!hasParsedContent.value) {
    toast.info('未识别到可填入的字段或硬件配置')
    return
  }

  if (p.orderDate) form.orderDate = p.orderDate
  if (p.salesperson) form.salesperson = p.salesperson
  if (p.customer) form.customer = p.customer
  if (p.machineQty !== undefined) form.machineQty = p.machineQty
  if (p.unitAmount !== undefined) form.unitAmount = p.unitAmount

  if (p.hardwareItems.length > 0) {
    const baseGroups: Record<string, HardwareRowItem[]> = replaceHardwareOnParse.value
      ? createEmptyGroups()
      : Object.fromEntries(
          HARDWARE_CATEGORIES.map((cat) => [
            cat,
            (form.groups[cat] || []).filter((r) => r.modelName.trim().length > 0),
          ])
        )

    for (const item of p.hardwareItems) {
      if (!baseGroups[item.category]) baseGroups[item.category] = []
      baseGroups[item.category].push({
        modelName: item.modelName,
        quantity: item.quantity >= 1 ? item.quantity : 1,
      })
    }

    for (const cat of HARDWARE_CATEGORIES) {
      if (!baseGroups[cat] || baseGroups[cat].length === 0) {
        baseGroups[cat] = [{ modelName: '', quantity: 1 }]
      }
    }
    form.groups = baseGroups
  }

  showTextParser.value = false
  toast.success(`已填入识别结果（${p.hardwareItems.length} 项硬件）`)
}

function appendUnmatchedToOther() {
  const lines = parsedPreview.value.unmatchedLines
  if (lines.length === 0) return
  const existing = (form.groups['其他'] || []).filter((r) => r.modelName.trim().length > 0)
  for (const line of lines) {
    existing.push({ modelName: line, quantity: 1 })
  }
  form.groups['其他'] = existing
  toast.success(`已将 ${lines.length} 条未识别内容追加到「其他」`)
}

function savePresets(list: number[]) {
  const sorted = Array.from(new Set(list.filter((n) => Number.isFinite(n) && n > 0))).sort(
    (a, b) => a - b
  )
  amountPresets.value = sorted
  try {
    localStorage.setItem(PRESET_STORAGE_KEY, JSON.stringify(sorted))
  } catch {
    // Ignore storage errors
  }
}

function addAmountPreset() {
  const val = Number(newPresetInput.value)
  if (!Number.isFinite(val) || val <= 0) {
    toast.error('请输入大于 0 的金额档位')
    return
  }
  savePresets([...amountPresets.value, val])
  newPresetInput.value = null
}

function removeAmountPreset(val: number) {
  const next = amountPresets.value.filter((n) => n !== val)
  savePresets(next.length > 0 ? next : [...DEFAULT_PRESETS])
}

const form = reactive({
  id: 0,
  orderDate: todayString(),
  salesperson: '',
  customer: '',
  machineQty: 1,
  unitAmount: 0,
  groups: createEmptyGroups(),
})

function createEmptyGroups(): Record<string, HardwareRowItem[]> {
  const map: Record<string, HardwareRowItem[]> = {}
  for (const cat of HARDWARE_CATEGORIES) {
    map[cat] = [{ modelName: '', quantity: 1 }]
  }
  return map
}

function hydrateFromOrder(order: model.OrderDTO | null, mode: DrawerMode) {
  selectedTemplateId.value = ''
  showSaveTemplateBox.value = false
  newTemplateName.value = ''
  showTextParser.value = false
  rawPasteText.value = ''

  if (!order) {
    form.id = 0
    form.orderDate = todayString()
    form.salesperson = ''
    form.customer = ''
    form.machineQty = 1
    form.unitAmount = 0
    form.groups = createEmptyGroups()
    return
  }

  form.id = mode === 'edit' ? order.id : 0
  form.orderDate = mode === 'duplicate' ? todayString() : order.orderDate || todayString()
  form.salesperson = order.salesperson || ''
  form.customer = order.customer || ''
  form.machineQty = order.machineQty > 0 ? order.machineQty : 1
  form.unitAmount = Number(order.unitAmount || 0)

  const groups = createEmptyGroups()
  const grouped: Record<string, HardwareRowItem[]> = {}
  for (const item of order.hardwareItems || []) {
    if (!grouped[item.category]) {
      grouped[item.category] = []
    }
    grouped[item.category].push({
      modelName: item.modelName,
      quantity: item.quantity > 0 ? item.quantity : 1,
    })
  }
  for (const cat of HARDWARE_CATEGORIES) {
    if (grouped[cat] && grouped[cat].length > 0) {
      groups[cat] = grouped[cat]
    }
  }
  form.groups = groups
}

watch(
  () => [props.visible, props.initialOrder, props.mode] as const,
  ([vis]) => {
    if (vis) {
      hydrateFromOrder(props.initialOrder, props.mode)
    }
  },
  { immediate: true }
)

const drawerTitle = computed(() => {
  if (props.mode === 'edit') return `编辑装机单 #${form.id}`
  if (props.mode === 'duplicate') return '复制为新装机单'
  return '新建装机单'
})

const liveTotalAmount = computed(() => {
  const qty = Math.max(0, Number(form.machineQty) || 0)
  const unit = Math.max(0, Number(form.unitAmount) || 0)
  return Math.round(qty * unit * 100) / 100
})

function applyTemplate() {
  const tid = Number(selectedTemplateId.value)
  if (!tid) return
  const tpl = props.templates.find((t) => t.id === tid)
  if (!tpl) return

  const groups = createEmptyGroups()
  const grouped: Record<string, HardwareRowItem[]> = {}
  for (const item of tpl.items || []) {
    if (!grouped[item.category]) {
      grouped[item.category] = []
    }
    grouped[item.category].push({
      modelName: item.modelName,
      quantity: item.quantity > 0 ? item.quantity : 1,
    })
  }
  for (const cat of HARDWARE_CATEGORIES) {
    if (grouped[cat] && grouped[cat].length > 0) {
      groups[cat] = grouped[cat]
    }
  }
  form.groups = groups
  if (tpl.defaultUnitAmount > 0) {
    form.unitAmount = tpl.defaultUnitAmount
  }
  toast.info(`已导入模板「${tpl.name}」`)
}

function collectHardwareItems(): model.HardwareItemInput[] {
  const items: model.HardwareItemInput[] = []
  for (const cat of HARDWARE_CATEGORIES) {
    for (const row of form.groups[cat] || []) {
      const name = row.modelName.trim()
      if (!name) continue
      items.push(
        new model.HardwareItemInput({
          category: cat,
          modelName: name,
          quantity: row.quantity >= 1 ? Math.floor(row.quantity) : 1,
        })
      )
    }
  }
  return items
}

async function handleSave(continueNext = false) {
  if (!form.orderDate) {
    toast.error('请填写装机日期')
    return
  }
  if (!form.salesperson.trim()) {
    toast.error('请填写业务员')
    return
  }
  if (!form.customer.trim()) {
    toast.error('请填写客户名称')
    return
  }
  if (!form.machineQty || form.machineQty < 1) {
    toast.error('台数必须大于或等于 1')
    return
  }
  if (form.unitAmount < 0 || Number.isNaN(Number(form.unitAmount))) {
    toast.error('单台金额不能为负数')
    return
  }

  saving.value = true
  try {
    const req = new model.SaveOrderReq({
      orderDate: form.orderDate,
      salesperson: form.salesperson.trim(),
      customer: form.customer.trim(),
      machineQty: Math.floor(Number(form.machineQty)),
      unitAmount: Number(form.unitAmount) || 0,
      hardwareItems: collectHardwareItems(),
    })

    const saved =
      props.mode === 'edit' && form.id > 0
        ? await UpdateOrder(form.id, req)
        : await CreateOrder(req)

    await dictStore.refreshDict()
    toast.success(props.mode === 'edit' ? '装机单已更新' : '装机单已保存')
    if (continueNext && props.mode !== 'edit') {
      emit('savedAndContinue', saved)
      form.id = 0
      form.machineQty = 1
      form.groups = createEmptyGroups()
      selectedTemplateId.value = ''
      showSaveTemplateBox.value = false
      if (!keepBasicOnContinue.value) {
        form.orderDate = todayString()
        form.salesperson = ''
        form.customer = ''
        form.unitAmount = 0
      }
    } else {
      emit('saved', saved)
    }
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    saving.value = false
  }
}

async function handleSaveAsTemplate() {
  const name = newTemplateName.value.trim()
  if (!name) {
    toast.error('请输入模板名称')
    return
  }
  const items = collectHardwareItems()
  if (items.length === 0) {
    toast.error('请至少填写一项硬件配置后再存为模板')
    return
  }

  savingTemplate.value = true
  try {
    await SaveTemplate(
      new model.SaveTemplateReq({
        id: 0,
        name,
        items,
        defaultUnitAmount: Number(form.unitAmount) || 0,
      })
    )
    toast.success(`模板「${name}」已保存`)
    showSaveTemplateBox.value = false
    newTemplateName.value = ''
    emit('templateSaved')
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    savingTemplate.value = false
  }
}

function onFormKeydown(e: KeyboardEvent) {
  if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
    e.preventDefault()
    handleSave()
  }
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="visible"
      class="fixed inset-0 z-50 flex justify-end bg-slate-900/35 backdrop-blur-[1px]"
      @keydown="onFormKeydown"
    >
      <div class="flex h-full w-full max-w-[680px] flex-col bg-white shadow-2xl dark:bg-slate-900">
        <!-- Header -->
        <div class="flex items-center justify-between border-b border-slate-200 px-5 py-3.5 dark:border-slate-800">
          <div class="flex items-center gap-3">
            <h2 class="text-base font-semibold text-slate-900 dark:text-slate-100">{{ drawerTitle }}</h2>
            <span
              v-if="mode === 'duplicate'"
              class="rounded-full bg-blue-50 px-2.5 py-0.5 text-xs font-medium text-blue-700 dark:bg-blue-950/70 dark:text-blue-300"
            >
              已带入原单配置
            </span>
          </div>
          <div class="flex items-center gap-2">
            <button
              type="button"
              class="inline-flex h-8 items-center gap-1.5 rounded-md border px-2.5 text-xs font-medium transition"
              :class="
                showTextParser
                  ? 'border-indigo-400 bg-indigo-50 text-indigo-700 dark:border-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300'
                  : 'border-slate-300 bg-white text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700'
              "
              @click="showTextParser = !showTextParser"
            >
              <Sparkles class="h-3.5 w-3.5 text-indigo-500" />
              粘贴文本识别
            </button>
            <select
              v-model="selectedTemplateId"
              class="h-8 max-w-[180px] rounded-md border border-slate-300 bg-white px-2 text-xs text-slate-700 focus:border-blue-500 focus:outline-none dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
              @change="applyTemplate"
            >
              <option value="">从配置模板导入...</option>
              <option v-for="tpl in templates" :key="tpl.id" :value="String(tpl.id)">
                {{ tpl.name }}
              </option>
            </select>
            <button
              type="button"
              class="rounded-md p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-600 dark:hover:bg-slate-800 dark:hover:text-slate-300"
              @click="emit('close')"
            >
              <X class="h-5 w-5" />
            </button>
          </div>
        </div>

        <!-- Scrollable Body -->
        <div class="flex-1 overflow-y-auto px-5 py-4">
          <!-- Collapsible Smart Text Parser Panel -->
          <div
            v-if="showTextParser"
            class="mb-4 rounded-xl border border-indigo-200 bg-indigo-50/50 p-3.5 dark:border-indigo-900/60 dark:bg-indigo-950/30"
          >
            <div class="mb-2 flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-1.5 text-xs font-semibold text-indigo-900 dark:text-indigo-200">
                <Sparkles class="h-3.5 w-3.5 text-indigo-600 dark:text-indigo-400" />
                粘贴微信/钉钉配置单自动识别填表
              </div>
              <div class="flex items-center gap-1.5">
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded border border-indigo-300 bg-white px-2 py-1 text-[11px] font-medium text-indigo-700 hover:bg-indigo-50 dark:border-indigo-800 dark:bg-slate-800 dark:text-indigo-300"
                  @click="pasteFromClipboard"
                >
                  <ClipboardPaste class="h-3 w-3" />
                  从剪贴板粘贴
                </button>
                <button
                  v-if="rawPasteText"
                  type="button"
                  class="rounded px-2 py-1 text-[11px] text-slate-500 hover:bg-slate-200/70 dark:text-slate-400 dark:hover:bg-slate-800"
                  @click="rawPasteText = ''"
                >
                  清空
                </button>
              </div>
            </div>

            <textarea
              v-model="rawPasteText"
              rows="4"
              placeholder="示例：&#10;业务：张三 ｜ 客户：某科技&#10;1. CPU：8480+ *2&#10;2. 内存：三星 64G DDR5 *8&#10;3. 硬盘：960G M.2 *1 + 16T HDD *4&#10;GPU：RTX 4090 *4&#10;台数：2台 ｜ 单台：80元"
              class="w-full rounded-lg border border-indigo-200 bg-white p-2.5 text-xs leading-relaxed text-slate-900 placeholder-slate-400 focus:border-indigo-500 focus:outline-none focus:ring-2 focus:ring-indigo-500/20 dark:border-indigo-900 dark:bg-slate-900 dark:text-slate-100"
            />

            <div class="mt-2 flex flex-wrap items-center justify-between gap-2">
              <div class="flex flex-wrap items-center gap-3 text-[11px] text-slate-600 dark:text-slate-300">
                <label class="inline-flex cursor-pointer items-center gap-1">
                  <input
                    v-model="matchDictOnParse"
                    type="checkbox"
                    class="h-3.5 w-3.5 rounded border-slate-300 text-indigo-600 focus:ring-indigo-500 dark:border-slate-600 dark:bg-slate-800"
                  />
                  <span>匹配词库标准名称</span>
                </label>
                <label class="inline-flex cursor-pointer items-center gap-1">
                  <input
                    v-model="replaceHardwareOnParse"
                    type="checkbox"
                    class="h-3.5 w-3.5 rounded border-slate-300 text-indigo-600 focus:ring-indigo-500 dark:border-slate-600 dark:bg-slate-800"
                  />
                  <span>清空原有硬件后填入</span>
                </label>
              </div>
              <button
                type="button"
                :disabled="!hasParsedContent"
                class="rounded-md bg-indigo-600 px-3 py-1.5 text-xs font-medium text-white shadow-sm hover:bg-indigo-700 disabled:cursor-not-allowed disabled:opacity-50"
                @click="applyParsedConfig"
              >
                一键填入表单
              </button>
            </div>

            <!-- Live Parse Preview -->
            <div v-if="rawPasteText.trim()" class="mt-2.5 space-y-1.5 border-t border-indigo-200/70 pt-2 text-[11px] dark:border-indigo-900/60">
              <div class="flex flex-wrap gap-1.5">
                <span v-if="parsedPreview.orderDate" class="rounded bg-white px-2 py-0.5 text-slate-700 ring-1 ring-slate-200 dark:bg-slate-800 dark:text-slate-200 dark:ring-slate-700">
                  日期：{{ parsedPreview.orderDate }}
                </span>
                <span v-if="parsedPreview.salesperson" class="rounded bg-white px-2 py-0.5 text-slate-700 ring-1 ring-slate-200 dark:bg-slate-800 dark:text-slate-200 dark:ring-slate-700">
                  业务：{{ parsedPreview.salesperson }}
                </span>
                <span v-if="parsedPreview.customer" class="rounded bg-white px-2 py-0.5 text-slate-700 ring-1 ring-slate-200 dark:bg-slate-800 dark:text-slate-200 dark:ring-slate-700">
                  客户：{{ parsedPreview.customer }}
                </span>
                <span v-if="parsedPreview.machineQty !== undefined" class="rounded bg-white px-2 py-0.5 text-slate-700 ring-1 ring-slate-200 dark:bg-slate-800 dark:text-slate-200 dark:ring-slate-700">
                  台数：{{ parsedPreview.machineQty }}
                </span>
                <span v-if="parsedPreview.unitAmount !== undefined" class="rounded bg-white px-2 py-0.5 text-slate-700 ring-1 ring-slate-200 dark:bg-slate-800 dark:text-slate-200 dark:ring-slate-700">
                  单台：¥{{ parsedPreview.unitAmount }}
                </span>
              </div>

              <div v-if="parsedPreview.hardwareItems.length > 0" class="flex flex-wrap gap-1.5">
                <span
                  v-for="(item, idx) in parsedPreview.hardwareItems"
                  :key="idx"
                  class="inline-flex items-center gap-1 rounded px-2 py-0.5 ring-1"
                  :class="
                    item.matchedDict
                      ? 'bg-emerald-50 text-emerald-800 ring-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 dark:ring-emerald-900'
                      : 'bg-white text-slate-700 ring-slate-200 dark:bg-slate-800 dark:text-slate-200 dark:ring-slate-700'
                  "
                >
                  <span class="font-semibold">{{ item.category }}:</span>
                  <span v-if="item.matchedDict && item.originalName !== item.modelName" class="text-slate-400 line-through">
                    {{ item.originalName }}
                  </span>
                  <span>{{ item.modelName }}</span>
                  <span v-if="item.quantity > 1" class="font-semibold">×{{ item.quantity }}</span>
                </span>
              </div>

              <div
                v-if="parsedPreview.unmatchedLines.length > 0"
                class="flex flex-wrap items-center justify-between gap-2 rounded-md bg-amber-50 px-2.5 py-1.5 text-amber-800 dark:bg-amber-950/50 dark:text-amber-300"
              >
                <span class="truncate">
                  未自动归类（{{ parsedPreview.unmatchedLines.length }} 行）：{{ parsedPreview.unmatchedLines.join('；') }}
                </span>
                <button
                  type="button"
                  class="shrink-0 font-medium underline hover:text-amber-900 dark:hover:text-amber-200"
                  @click="appendUnmatchedToOther"
                >
                  追加到「其他」
                </button>
              </div>
            </div>
          </div>
          <!-- Basic Info -->
          <div class="mb-4 grid grid-cols-3 gap-3 rounded-lg border border-slate-200 bg-slate-50/70 p-3 dark:border-slate-800 dark:bg-slate-800/60">
            <div>
              <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">
                日期 <span class="text-rose-500">*</span>
              </label>
              <input
                v-model="form.orderDate"
                type="date"
                class="w-full rounded-md border border-slate-300 bg-white px-2.5 py-1.5 text-sm text-slate-900 focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100"
              />
            </div>
            <div>
              <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">
                业务 <span class="text-rose-500">*</span>
              </label>
              <SmartCombobox
                v-model="form.salesperson"
                :options="dictStore.getOptions('salesperson')"
                placeholder="输入业务员（支持拼音）"
              />
            </div>
            <div>
              <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">
                客户 <span class="text-rose-500">*</span>
              </label>
              <SmartCombobox
                v-model="form.customer"
                :options="dictStore.getOptions('customer')"
                placeholder="输入客户名称（支持拼音）"
              />
            </div>
          </div>

          <!-- 10 Hardware Categories -->
          <div class="rounded-lg border border-slate-200 bg-white px-3 py-2 dark:border-slate-800 dark:bg-slate-900">
            <div class="mb-1 flex items-center justify-between border-b border-slate-100 pb-1.5 dark:border-slate-800">
              <span class="text-xs font-semibold text-slate-700 dark:text-slate-200">硬件配置明细</span>
              <span class="text-[11px] text-slate-400 dark:text-slate-500">
                同类多型号点击右侧 + 增行，列表自动用 " / " 拼接
              </span>
            </div>
            <div class="divide-y divide-slate-100 dark:divide-slate-800">
              <HardwareGroupInput
                v-for="cat in HARDWARE_CATEGORIES"
                :key="cat"
                :category="cat"
                :rows="form.groups[cat]"
                :options="dictStore.getOptions(hardwareDictType(cat))"
                @update:rows="form.groups[cat] = $event"
              />
            </div>
          </div>

          <!-- Inline Save as Template Box -->
          <div
            v-if="showSaveTemplateBox"
            class="mt-3 flex items-center gap-2 rounded-lg border border-blue-200 bg-blue-50/70 p-2.5 dark:border-blue-900/60 dark:bg-blue-950/40"
          >
            <input
              v-model="newTemplateName"
              type="text"
              placeholder="输入新模板名称（如：双路 8480+ 4U 存储型）"
              class="flex-1 rounded-md border border-blue-300 bg-white px-2.5 py-1.5 text-sm focus:border-blue-500 focus:outline-none dark:border-blue-800 dark:bg-slate-800 dark:text-slate-100"
              @keydown.enter.prevent="handleSaveAsTemplate"
            />
            <button
              type="button"
              :disabled="savingTemplate"
              class="rounded-md bg-blue-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-blue-700 disabled:opacity-50"
              @click="handleSaveAsTemplate"
            >
              确认保存模板
            </button>
            <button
              type="button"
              class="rounded-md px-2 py-1.5 text-xs text-slate-600 hover:bg-slate-200/70 dark:text-slate-300 dark:hover:bg-slate-800"
              @click="showSaveTemplateBox = false"
            >
              取消
            </button>
          </div>
        </div>

        <!-- Sticky Footer -->
        <div class="border-t border-slate-200 bg-slate-50 px-5 py-3.5 dark:border-slate-800 dark:bg-slate-800/70">
          <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
            <div class="flex items-center gap-3">
              <div>
                <label class="mb-0.5 block text-[11px] font-semibold text-slate-500 dark:text-slate-400">台数</label>
                <input
                  v-model.number="form.machineQty"
                  type="number"
                  min="1"
                  step="1"
                  class="w-24 rounded-md border border-slate-300 bg-white px-2.5 py-1.5 text-sm font-medium text-slate-900 tabular-nums focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100"
                />
              </div>
              <span class="pt-4 text-sm font-semibold text-slate-400">×</span>
              <div>
                <label class="mb-0.5 block text-[11px] font-semibold text-slate-500 dark:text-slate-400">单台金额 (元)</label>
                <div class="flex flex-wrap items-center gap-1.5">
                  <input
                    v-model.number="form.unitAmount"
                    type="number"
                    min="0"
                    step="any"
                    class="w-24 rounded-md border border-slate-300 bg-white px-2.5 py-1.5 text-sm font-medium text-slate-900 tabular-nums focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100"
                  />
                  <div class="flex flex-wrap items-center gap-1">
                    <button
                      v-for="preset in amountPresets"
                      :key="preset"
                      type="button"
                      class="inline-flex items-center gap-0.5 rounded-md border px-2 py-1 text-xs font-medium tabular-nums transition"
                      :class="
                        Number(form.unitAmount) === preset
                          ? 'border-blue-500 bg-blue-50 text-blue-700 dark:bg-blue-950/70 dark:text-blue-300'
                          : 'border-slate-200 bg-white text-slate-600 hover:border-blue-300 hover:text-blue-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300 dark:hover:border-blue-500 dark:hover:text-blue-400'
                      "
                      @click="editingPresets ? removeAmountPreset(preset) : (form.unitAmount = preset)"
                    >
                      ¥{{ preset }}
                      <span v-if="editingPresets" class="ml-0.5 text-rose-500">×</span>
                    </button>
                    <button
                      type="button"
                      class="rounded px-1.5 py-1 text-[11px] text-slate-400 hover:bg-slate-200/70 hover:text-slate-700 dark:hover:bg-slate-700 dark:hover:text-slate-200"
                      @click="editingPresets = !editingPresets"
                    >
                      {{ editingPresets ? '完成' : '自定义' }}
                    </button>
                  </div>
                </div>
                <div v-if="editingPresets" class="mt-1.5 flex items-center gap-1.5">
                  <input
                    v-model.number="newPresetInput"
                    type="number"
                    min="1"
                    step="any"
                    placeholder="新增金额档位"
                    class="w-28 rounded border border-slate-300 bg-white px-2 py-0.5 text-xs focus:border-blue-500 focus:outline-none dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100"
                    @keydown.enter.prevent="addAmountPreset"
                  />
                  <button
                    type="button"
                    class="rounded bg-slate-800 px-2 py-0.5 text-[11px] text-white hover:bg-slate-700 dark:bg-blue-600 dark:hover:bg-blue-500"
                    @click="addAmountPreset"
                  >
                    添加
                  </button>
                  <span class="text-[11px] text-slate-400">点击已有档位可移除</span>
                </div>
              </div>
            </div>

            <div class="text-right">
              <div class="text-[11px] font-medium text-slate-500 dark:text-slate-400">本单金额</div>
              <div class="text-xl font-bold text-blue-600 tabular-nums dark:text-blue-400">
                ¥ {{ formatMoney(liveTotalAmount) }}
              </div>
            </div>
          </div>

          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex items-center gap-3">
              <button
                type="button"
                class="inline-flex items-center gap-1.5 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                @click="showSaveTemplateBox = !showSaveTemplateBox"
              >
                <BookmarkPlus class="h-3.5 w-3.5" />
                存为模板
              </button>
              <label
                v-if="mode !== 'edit'"
                class="inline-flex cursor-pointer items-center gap-1.5 text-xs text-slate-600 dark:text-slate-300"
              >
                <input
                  v-model="keepBasicOnContinue"
                  type="checkbox"
                  class="h-3.5 w-3.5 rounded border-slate-300 text-blue-600 focus:ring-blue-500 dark:border-slate-600 dark:bg-slate-800"
                />
                <span>再录保留日期/业务/客户</span>
              </label>
            </div>

            <div class="flex items-center gap-2">
              <button
                type="button"
                class="rounded-md border border-slate-300 bg-white px-3.5 py-1.5 text-sm font-medium text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
                @click="emit('close')"
              >
                取消
              </button>
              <button
                v-if="mode !== 'edit'"
                type="button"
                :disabled="saving"
                class="rounded-md border border-blue-200 bg-blue-50 px-3.5 py-1.5 text-sm font-medium text-blue-700 hover:bg-blue-100 disabled:opacity-50 dark:border-blue-800 dark:bg-blue-950/60 dark:text-blue-300 dark:hover:bg-blue-900/60"
                @click="handleSave(true)"
              >
                保存并再录一单
              </button>
              <button
                type="button"
                :disabled="saving"
                class="rounded-md bg-blue-600 px-4 py-1.5 text-sm font-medium text-white shadow-sm hover:bg-blue-700 disabled:opacity-50"
                @click="handleSave(false)"
              >
                {{ saving ? '保存中...' : '保存装机单 (⌘/Ctrl+Enter)' }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>
