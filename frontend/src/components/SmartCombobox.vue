<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { ChevronDown } from 'lucide-vue-next'
import type { model } from '../../wailsjs/go/models'
import { matchPinyinQuery } from '../utils/format'

const props = withDefaults(
  defineProps<{
    modelValue: string
    options?: model.DictItemDTO[]
    placeholder?: string
    inputClass?: string
    disabled?: boolean
    maxSuggestions?: number
  }>(),
  {
    options: () => [],
    placeholder: '',
    inputClass: '',
    disabled: false,
    maxSuggestions: 14,
  }
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
  select: [item: model.DictItemDTO]
}>()

const inputRef = ref<HTMLInputElement | null>(null)
const listRef = ref<HTMLUListElement | null>(null)
const isOpen = ref(false)
const highlightedIndex = ref(-1)

const filteredOptions = computed(() => {
  const query = (props.modelValue || '').trim()
  const opts = props.options || []
  if (!query) {
    return opts.slice(0, props.maxSuggestions)
  }

  const scored: Array<{ item: model.DictItemDTO; score: number }> = []
  for (const item of opts) {
    const score = matchPinyinQuery(item.value, query)
    if (score > 0) {
      scored.push({ item, score })
    }
  }
  scored.sort((a, b) => {
    if (b.score !== a.score) return b.score - a.score
    if (b.item.useCount !== a.item.useCount) return b.item.useCount - a.item.useCount
    return a.item.value.localeCompare(b.item.value, 'zh-CN')
  })
  return scored.slice(0, props.maxSuggestions).map((s) => s.item)
})

watch(filteredOptions, (list) => {
  if (!isOpen.value || list.length === 0) {
    highlightedIndex.value = -1
    return
  }
  // Auto-highlight first item only when user has typed something, so Enter selects top match smoothly.
  if ((props.modelValue || '').trim().length > 0) {
    highlightedIndex.value = 0
  } else if (highlightedIndex.value >= list.length) {
    highlightedIndex.value = 0
  }
})

function openDropdown() {
  if (props.disabled) return
  isOpen.value = true
  if ((props.modelValue || '').trim().length > 0 && filteredOptions.value.length > 0) {
    highlightedIndex.value = 0
  } else {
    highlightedIndex.value = -1
  }
}

function closeDropdown() {
  isOpen.value = false
  highlightedIndex.value = -1
}

function handleInput(e: Event) {
  const val = (e.target as HTMLInputElement).value
  emit('update:modelValue', val)
  if (!isOpen.value) {
    isOpen.value = true
  }
}

function selectOption(item: model.DictItemDTO) {
  emit('update:modelValue', item.value)
  emit('select', item)
  closeDropdown()
}

function scrollHighlightedIntoView() {
  nextTick(() => {
    const ul = listRef.value
    if (!ul || highlightedIndex.value < 0) return
    const el = ul.children[highlightedIndex.value] as HTMLElement | undefined
    if (el) {
      el.scrollIntoView({ block: 'nearest' })
    }
  })
}

function handleKeydown(e: KeyboardEvent) {
  if (e.metaKey || e.ctrlKey || e.altKey) return

  if (e.key === 'ArrowDown') {
    if (!isOpen.value) {
      openDropdown()
    }
    if (filteredOptions.value.length > 0) {
      e.preventDefault()
      highlightedIndex.value =
        highlightedIndex.value < filteredOptions.value.length - 1
          ? highlightedIndex.value + 1
          : 0
      scrollHighlightedIntoView()
    }
  } else if (e.key === 'ArrowUp') {
    if (isOpen.value && filteredOptions.value.length > 0) {
      e.preventDefault()
      highlightedIndex.value =
        highlightedIndex.value > 0
          ? highlightedIndex.value - 1
          : filteredOptions.value.length - 1
      scrollHighlightedIntoView()
    }
  } else if (e.key === 'Enter') {
    if (
      isOpen.value &&
      highlightedIndex.value >= 0 &&
      highlightedIndex.value < filteredOptions.value.length
    ) {
      e.preventDefault()
      e.stopPropagation()
      selectOption(filteredOptions.value[highlightedIndex.value])
    } else {
      closeDropdown()
    }
  } else if (e.key === 'Escape') {
    if (isOpen.value) {
      e.preventDefault()
      e.stopPropagation()
      closeDropdown()
    }
  } else if (e.key === 'Tab') {
    closeDropdown()
  }
}

function handleBlur() {
  window.setTimeout(() => {
    closeDropdown()
  }, 120)
}

function toggleDropdown() {
  if (props.disabled) return
  if (isOpen.value) {
    closeDropdown()
  } else {
    inputRef.value?.focus()
    openDropdown()
  }
}

defineExpose({
  focus: () => inputRef.value?.focus(),
})
</script>

<template>
  <div class="relative w-full">
    <input
      ref="inputRef"
      type="text"
      :value="modelValue"
      :placeholder="placeholder"
      :disabled="disabled"
      autocomplete="off"
      spellcheck="false"
      :class="[
        'w-full rounded-md border border-slate-300 bg-white px-2.5 py-1.5 pr-7 text-sm text-slate-900 placeholder-slate-400 transition focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20 disabled:bg-slate-100 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100 dark:placeholder-slate-500 dark:disabled:bg-slate-900',
        inputClass,
      ]"
      @focus="openDropdown"
      @blur="handleBlur"
      @input="handleInput"
      @keydown="handleKeydown"
    />
    <button
      type="button"
      tabindex="-1"
      :disabled="disabled"
      class="absolute inset-y-0 right-0 flex items-center px-1.5 text-slate-400 hover:text-slate-600 dark:text-slate-500 dark:hover:text-slate-300"
      @mousedown.prevent="toggleDropdown"
    >
      <ChevronDown class="h-3.5 w-3.5 transition-transform" :class="isOpen ? 'rotate-180' : ''" />
    </button>

    <ul
      v-if="isOpen && filteredOptions.length > 0"
      ref="listRef"
      class="absolute left-0 right-0 top-full z-40 mt-1 max-h-56 overflow-y-auto rounded-lg border border-slate-200 bg-white py-1 shadow-lg ring-1 ring-black/5 dark:border-slate-700 dark:bg-slate-800 dark:ring-white/10"
    >
      <li
        v-for="(item, idx) in filteredOptions"
        :key="item.id || item.value"
        class="flex cursor-pointer items-center justify-between gap-2 px-2.5 py-1.5 text-sm transition-colors"
        :class="
          idx === highlightedIndex
            ? 'bg-blue-50 text-blue-900 dark:bg-blue-900/60 dark:text-blue-100'
            : 'text-slate-700 hover:bg-slate-50 dark:text-slate-200 dark:hover:bg-slate-700/60'
        "
        @mousedown.prevent="selectOption(item)"
        @mouseenter="highlightedIndex = idx"
      >
        <span class="truncate font-medium">{{ item.value }}</span>
        <span
          class="shrink-0 rounded bg-slate-100 px-1.5 py-0.5 text-[11px] font-normal text-slate-500 tabular-nums dark:bg-slate-700 dark:text-slate-300"
          :class="idx === highlightedIndex ? 'bg-blue-100 text-blue-700 dark:bg-blue-800 dark:text-blue-200' : ''"
        >
          {{ item.useCount }}次
        </span>
      </li>
    </ul>
  </div>
</template>
