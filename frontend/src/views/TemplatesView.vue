<script setup lang="ts">
import { reactive, ref } from 'vue'
import { Layers, Pencil, Plus, Trash2, X } from 'lucide-vue-next'
import { DeleteTemplate, SaveTemplate } from '../../wailsjs/go/main/App'
import { model } from '../../wailsjs/go/models'
import HardwareGroupInput, { type HardwareRowItem } from '../components/HardwareGroupInput.vue'
import { useDictStore } from '../composables/useDictStore'
import { useToast } from '../composables/useToast'
import {
  HARDWARE_CATEGORIES,
  formatHardwareItems,
  formatMoney,
  hardwareDictType,
} from '../utils/format'

const props = defineProps<{
  templates: model.TemplateDTO[]
}>()

const emit = defineEmits<{
  changed: []
}>()

const dictStore = useDictStore()
const toast = useToast()

const modalVisible = ref(false)
const saving = ref(false)
const pendingDelete = ref<model.TemplateDTO | null>(null)
const deleting = ref(false)

const form = reactive({
  id: 0,
  name: '',
  defaultUnitAmount: 0,
  groups: createEmptyGroups(),
})

function createEmptyGroups(): Record<string, HardwareRowItem[]> {
  const map: Record<string, HardwareRowItem[]> = {}
  for (const cat of HARDWARE_CATEGORIES) {
    map[cat] = [{ modelName: '', quantity: 1 }]
  }
  return map
}

function openCreate() {
  form.id = 0
  form.name = ''
  form.defaultUnitAmount = 0
  form.groups = createEmptyGroups()
  modalVisible.value = true
}

function openEdit(tpl: model.TemplateDTO) {
  form.id = tpl.id
  form.name = tpl.name
  form.defaultUnitAmount = tpl.defaultUnitAmount
  const groups = createEmptyGroups()
  const grouped: Record<string, HardwareRowItem[]> = {}
  for (const item of tpl.items || []) {
    if (!grouped[item.category]) grouped[item.category] = []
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
  modalVisible.value = true
}

function summarizeByCategory(tpl: model.TemplateDTO): Array<{ category: string; text: string }> {
  const map: Record<string, model.HardwareItemInput[]> = {}
  for (const item of tpl.items || []) {
    if (!map[item.category]) map[item.category] = []
    map[item.category].push(item)
  }
  const rows: Array<{ category: string; text: string }> = []
  for (const cat of HARDWARE_CATEGORIES) {
    if (map[cat] && map[cat].length > 0) {
      rows.push({ category: cat, text: formatHardwareItems(map[cat]) })
    }
  }
  return rows
}

async function handleSave() {
  if (!form.name.trim()) {
    toast.error('请填写模板名称')
    return
  }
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
  if (items.length === 0) {
    toast.error('请至少填写一项硬件配置')
    return
  }

  saving.value = true
  try {
    await SaveTemplate(
      new model.SaveTemplateReq({
        id: form.id,
        name: form.name.trim(),
        items,
        defaultUnitAmount: Number(form.defaultUnitAmount) || 0,
      })
    )
    toast.success(form.id > 0 ? '配置模板已更新' : '配置模板已创建')
    modalVisible.value = false
    emit('changed')
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    saving.value = false
  }
}

async function confirmDelete() {
  if (!pendingDelete.value) return
  deleting.value = true
  try {
    await DeleteTemplate(pendingDelete.value.id)
    toast.success(`模板「${pendingDelete.value.name}」已删除`)
    pendingDelete.value = null
    emit('changed')
  } catch (err: any) {
    toast.error(err?.message || String(err))
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <div class="flex h-full flex-col gap-4 overflow-hidden p-4">
    <div class="flex items-center justify-between">
      <div>
        <h2 class="text-base font-semibold text-slate-900 dark:text-slate-100">常用配置模板</h2>
        <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
          将高频标准机型保存为模板，在新建装机单时可一键带入全套硬件配置与默认单台金额
        </p>
      </div>
      <button
        type="button"
        class="inline-flex items-center gap-1.5 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-blue-700"
        @click="openCreate"
      >
        <Plus class="h-4 w-4" />
        新建模板
      </button>
    </div>

    <div class="flex-1 overflow-y-auto">
      <div
        v-if="props.templates.length === 0"
        class="flex h-64 flex-col items-center justify-center rounded-xl border border-dashed border-slate-300 bg-white text-slate-400 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-500"
      >
        <Layers class="mb-2 h-8 w-8 text-slate-300 dark:text-slate-600" />
        <p class="text-sm font-medium text-slate-500 dark:text-slate-300">暂无配置模板</p>
        <p class="mt-1 text-xs">点击右上角「新建模板」或直接在装机单抽屉底部点击「存为模板」</p>
      </div>

      <div v-else class="grid grid-cols-1 gap-3 md:grid-cols-2 xl:grid-cols-3">
        <div
          v-for="tpl in props.templates"
          :key="tpl.id"
          class="flex flex-col justify-between rounded-xl border border-slate-200 bg-white p-4 shadow-sm transition hover:border-blue-200 dark:border-slate-800 dark:bg-slate-900 dark:hover:border-blue-800"
        >
          <div>
            <div class="flex items-start justify-between gap-2">
              <h3 class="text-sm font-semibold text-slate-900 dark:text-slate-100">{{ tpl.name }}</h3>
              <span class="shrink-0 rounded-full bg-blue-50 px-2.5 py-0.5 text-xs font-semibold text-blue-700 tabular-nums dark:bg-blue-950/60 dark:text-blue-300">
                默认 ¥{{ formatMoney(tpl.defaultUnitAmount) }}/台
              </span>
            </div>

            <div class="mt-3 space-y-1.5 text-xs">
              <div
                v-for="row in summarizeByCategory(tpl)"
                :key="row.category"
                class="flex gap-2"
              >
                <span class="w-12 shrink-0 font-medium text-slate-400 dark:text-slate-500">{{ row.category }}</span>
                <span class="text-slate-700 dark:text-slate-300">{{ row.text }}</span>
              </div>
            </div>
          </div>

          <div class="mt-4 flex items-center justify-end gap-1.5 border-t border-slate-100 pt-2.5 dark:border-slate-800">
            <button
              type="button"
              class="inline-flex items-center gap-1 rounded-md px-2.5 py-1 text-xs font-medium text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800"
              @click="openEdit(tpl)"
            >
              <Pencil class="h-3.5 w-3.5" />
              编辑
            </button>
            <button
              type="button"
              class="inline-flex items-center gap-1 rounded-md px-2.5 py-1 text-xs font-medium text-rose-600 hover:bg-rose-50 dark:text-rose-400 dark:hover:bg-rose-950/50"
              @click="pendingDelete = tpl"
            >
              <Trash2 class="h-3.5 w-3.5" />
              删除
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Template Create/Edit Modal -->
    <Teleport to="body">
      <div
        v-if="modalVisible"
        class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4 backdrop-blur-[1px]"
      >
        <div class="flex max-h-[88vh] w-full max-w-2xl flex-col rounded-xl bg-white shadow-2xl ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-800">
          <div class="flex items-center justify-between border-b border-slate-200 px-5 py-3.5 dark:border-slate-800">
            <h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">
              {{ form.id > 0 ? '编辑配置模板' : '新建配置模板' }}
            </h3>
            <button
              type="button"
              class="rounded-md p-1 text-slate-400 hover:bg-slate-100 hover:text-slate-600 dark:hover:bg-slate-800 dark:hover:text-slate-300"
              @click="modalVisible = false"
            >
              <X class="h-5 w-5" />
            </button>
          </div>

          <div class="flex-1 overflow-y-auto px-5 py-4 space-y-4">
            <div class="grid grid-cols-[1fr_160px] gap-3">
              <div>
                <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">
                  模板名称 <span class="text-rose-500">*</span>
                </label>
                <input
                  v-model="form.name"
                  type="text"
                  placeholder="例如：双路 8480+ AI 推理 4U 机型"
                  class="w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm text-slate-900 focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100"
                />
              </div>
              <div>
                <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">
                  默认单台金额 (元)
                </label>
                <input
                  v-model.number="form.defaultUnitAmount"
                  type="number"
                  min="0"
                  step="any"
                  class="w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm text-slate-900 tabular-nums focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100"
                />
              </div>
            </div>

            <div class="divide-y divide-slate-100 rounded-lg border border-slate-200 px-3 py-2 dark:divide-slate-800 dark:border-slate-800">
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

          <div class="flex items-center justify-end gap-2 border-t border-slate-200 bg-slate-50 px-5 py-3 dark:border-slate-800 dark:bg-slate-800/60">
            <button
              type="button"
              class="rounded-md border border-slate-300 bg-white px-4 py-1.5 text-sm text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
              @click="modalVisible = false"
            >
              取消
            </button>
            <button
              type="button"
              :disabled="saving"
              class="rounded-md bg-blue-600 px-4 py-1.5 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50"
              @click="handleSave"
            >
              {{ saving ? '保存中...' : '保存模板' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Delete Template Confirmation -->
    <Teleport to="body">
      <div
        v-if="pendingDelete"
        class="fixed inset-0 z-[60] flex items-center justify-center bg-slate-900/40 p-4"
      >
        <div class="w-full max-w-sm rounded-xl bg-white p-5 shadow-xl ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-800">
          <h3 class="text-base font-semibold text-slate-900 dark:text-slate-100">确认删除模板？</h3>
          <p class="mt-2 text-sm text-slate-600 dark:text-slate-300">
            将删除配置模板「{{ pendingDelete.name }}」，不影响已保存的历史装机单。
          </p>
          <div class="mt-4 flex justify-end gap-2">
            <button
              type="button"
              :disabled="deleting"
              class="rounded-md border border-slate-300 px-3.5 py-1.5 text-sm text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800"
              @click="pendingDelete = null"
            >
              取消
            </button>
            <button
              type="button"
              :disabled="deleting"
              class="rounded-md bg-rose-600 px-3.5 py-1.5 text-sm font-medium text-white hover:bg-rose-700 disabled:opacity-50"
              @click="confirmDelete"
            >
              {{ deleting ? '删除中...' : '确认删除' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
