import { reactive } from 'vue'
import { ListAllDictMap } from '../../wailsjs/go/main/App'
import type { model } from '../../wailsjs/go/models'

const state = reactive<{
  dictMap: Record<string, model.DictItemDTO[]>
  loading: boolean
  loaded: boolean
}>({
  dictMap: {},
  loading: false,
  loaded: false,
})

export function useDictStore() {
  async function refreshDict() {
    state.loading = true
    try {
      const data = await ListAllDictMap()
      state.dictMap = data || {}
      state.loaded = true
    } finally {
      state.loading = false
    }
  }

  function getOptions(dictType: string): model.DictItemDTO[] {
    return state.dictMap[dictType] || []
  }

  return {
    state,
    refreshDict,
    getOptions,
  }
}
