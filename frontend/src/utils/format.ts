import { pinyin } from 'pinyin-pro'

export const HARDWARE_CATEGORIES = [
  'CPU',
  '主板',
  '内存',
  '硬盘',
  '电源',
  '机箱',
  'GPU',
  '网卡',
  '阵列卡',
  '其他',
] as const

export type HardwareCategory = (typeof HARDWARE_CATEGORIES)[number]

export function hardwareDictType(category: string): string {
  return `hw:${category}`
}

export function formatHardwareItems(items: Array<{ modelName: string; quantity: number }>): string {
  if (!items || items.length === 0) return ''
  return items
    .map((item) => {
      const name = (item.modelName || '').trim()
      if (!name) return ''
      return item.quantity > 1 ? `${name} ×${item.quantity}` : name
    })
    .filter(Boolean)
    .join(' / ')
}

export function formatMoney(amount: number | undefined | null): string {
  const val = Number(amount || 0)
  return new Intl.NumberFormat('zh-CN', {
    minimumFractionDigits: 0,
    maximumFractionDigits: 2,
  }).format(val)
}

export function todayString(): string {
  const now = new Date()
  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  const d = String(now.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

interface PinyinIndex {
  lower: string
  initials: string
  full: string
}

const pinyinCache = new Map<string, PinyinIndex>()

function getPinyinIndex(text: string): PinyinIndex {
  const cached = pinyinCache.get(text)
  if (cached) return cached

  const lower = text.toLowerCase()
  let initials = ''
  let full = ''
  if (/[\u4e00-\u9fff]/.test(text)) {
    const syllables = pinyin(text, { toneType: 'none', type: 'array' })
    initials = syllables.map((s) => (s ? s[0] : '')).join('').toLowerCase()
    full = syllables.join('').toLowerCase()
  }
  const entry = { lower, initials, full }
  if (pinyinCache.size > 4000) {
    pinyinCache.clear()
  }
  pinyinCache.set(text, entry)
  return entry
}

/**
 * Computes a relevance score for query against text using substring, pinyin initials,
 * full pinyin, and space-separated multi-token matching. Returns 0 if no match.
 */
export function matchPinyinQuery(text: string, query: string): number {
  const q = query.trim().toLowerCase()
  if (!q) return 1

  const idx = getPinyinIndex(text)

  if (idx.lower === q) return 100
  if (idx.lower.startsWith(q)) return 90
  if (idx.lower.includes(q)) return 80
  if (idx.initials && idx.initials.startsWith(q)) return 75
  if (idx.initials && idx.initials.includes(q)) return 65
  if (idx.full && idx.full.startsWith(q)) return 60
  if (idx.full && idx.full.includes(q)) return 50

  // Multi-token AND match (e.g. "sx 1t" or "ytl u.2")
  const tokens = q.split(/\s+/).filter(Boolean)
  if (tokens.length > 1) {
    const allMatch = tokens.every(
      (t) =>
        idx.lower.includes(t) ||
        (idx.initials && idx.initials.includes(t)) ||
        (idx.full && idx.full.includes(t))
    )
    if (allMatch) return 45
  }

  return 0
}
