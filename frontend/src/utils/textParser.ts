export const PARSER_HARDWARE_CATEGORIES = [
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

export type ParserHardwareCategory = (typeof PARSER_HARDWARE_CATEGORIES)[number]

export interface DictEntryLike {
  value: string
  useCount?: number
}

export interface ParseTextOptions {
  dictMap?: Record<string, DictEntryLike[]>
  matchDict?: boolean
}

export interface ParsedHardwareItem {
  category: ParserHardwareCategory
  modelName: string
  originalName: string
  quantity: number
  matchedDict: boolean
}

export interface ParsedOrderConfig {
  orderDate?: string
  salesperson?: string
  customer?: string
  machineQty?: number
  unitAmount?: number
  hardwareItems: ParsedHardwareItem[]
  unmatchedLines: string[]
}

const BASIC_LABEL_MAP: Record<string, 'orderDate' | 'salesperson' | 'customer' | 'machineQty' | 'unitAmount' | 'ignore'> = {
  日期: 'orderDate',
  装机日期: 'orderDate',
  时间: 'orderDate',
  业务: 'salesperson',
  业务员: 'salesperson',
  销售: 'salesperson',
  客户: 'customer',
  客户名称: 'customer',
  单位: 'customer',
  台数: 'machineQty',
  数量: 'machineQty',
  机器台数: 'machineQty',
  单台: 'unitAmount',
  单台金额: 'unitAmount',
  单价: 'unitAmount',
  单台提成: 'unitAmount',
  金额: 'ignore',
  总金额: 'ignore',
  合计: 'ignore',
  总计: 'ignore',
}

const HW_LABEL_MAP: Record<string, ParserHardwareCategory> = {
  cpu: 'CPU',
  处理器: 'CPU',
  主板: '主板',
  内存: '内存',
  内存条: '内存',
  硬盘: '硬盘',
  系统盘: '硬盘',
  数据盘: '硬盘',
  ssd: '硬盘',
  hdd: '硬盘',
  nvme: '硬盘',
  存储: '硬盘',
  电源: '电源',
  机箱: '机箱',
  准系统: '机箱',
  服务器机箱: '机箱',
  gpu: 'GPU',
  显卡: 'GPU',
  加速卡: 'GPU',
  算力卡: 'GPU',
  网卡: '网卡',
  阵列卡: '阵列卡',
  raid: '阵列卡',
  raid卡: '阵列卡',
  hba: '阵列卡',
  hba卡: '阵列卡',
  其他: '其他',
  其它: '其他',
  备注: '其他',
  配件: '其他',
  导轨: '其他',
  散热: '其他',
  散热器: '其他',
}

const KEYWORD_CATEGORY_RULES: Array<{ category: ParserHardwareCategory; pattern: RegExp }> = [
  { category: 'GPU', pattern: /(rtx|gtx|a100|h100|h200|a800|h800|l40s?|l20|4090|5090|3090|tesla|quadro|显卡|加速卡)/i },
  { category: '阵列卡', pattern: /(raid|hba|9361|9460|9560|9670|3008|3108|阵列卡)/i },
  { category: '网卡', pattern: /(万兆|25g|40g|100g|200g|400g|mellanox|connectx|cx-?[4567]|x710|x520|e810|i350|网卡)/i },
  { category: 'CPU', pattern: /(xeon|epyc|至强|霄龙|8480|8468|8358|6430|6338|6248|5318|4314|9654|9554|9354|cpu)/i },
  { category: '主板', pattern: /(超微|supermicro|x1[123]|h1[23]|c621|c741|mz33|romep|主板)/i },
  { category: '内存', pattern: /(ddr[45]|rdimm|lrdimm|ecc\s*reg|内存)/i },
  { category: '硬盘', pattern: /(nvme|m\.2|u\.2|ssd|hdd|pm9a3|pm893|p5520|p5620|s4520|s4620|希捷|西数|镁光|固态|机械盘|企业级盘)/i },
  { category: '电源', pattern: /(\b\d{3,4}\s*w\b|冗余|铂金|钛金|电源)/i },
  { category: '机箱', pattern: /(\b[124]u\b|机箱|准系统|盘位|塔式|导轨)/i },
]

function stripListPrefix(line: string): string {
  return line
    .trim()
    .replace(/^(?:\d+[.、)）]\s*|[-•·*]\s+)/, '')
    .trim()
}

function normalizeLabel(label: string): string {
  return label
    .trim()
    .toLowerCase()
    .replace(/\s+/g, '')
    .replace(/[【】\[\]()（）]/g, '')
}

function parseDateValue(raw: string): string | undefined {
  const cleaned = raw.trim().replace(/[年月]/g, '-').replace(/日/g, '').replace(/[./]/g, '-')
  const m = cleaned.match(/^(\d{4})-(\d{1,2})-(\d{1,2})$/)
  if (!m) return undefined
  const y = Number(m[1])
  const mo = Number(m[2])
  const d = Number(m[3])
  if (mo < 1 || mo > 12 || d < 1 || d > 31) return undefined
  return `${String(y).padStart(4, '0')}-${String(mo).padStart(2, '0')}-${String(d).padStart(2, '0')}`
}

function parsePositiveInt(raw: string): number | undefined {
  const m = raw.trim().match(/(\d+)/)
  if (!m) return undefined
  const val = Number(m[1])
  return Number.isFinite(val) && val >= 1 ? Math.floor(val) : undefined
}

function parseNonNegativeMoney(raw: string): number | undefined {
  const cleaned = raw.replace(/[¥￥,\s元台]/g, '').trim()
  if (!cleaned) return undefined
  const val = Number(cleaned)
  if (!Number.isFinite(val) || val < 0) return undefined
  return Math.round(val * 100) / 100
}

function isPCIeLanePrefix(name: string): boolean {
  const tokens = name.trim().toLowerCase().split(/\s+/)
  if (tokens.length === 0) return false
  const last = tokens[tokens.length - 1].replace(/[:\-_/]+$/, '')
  return last === 'pcie' || last === 'pci-e' || last === 'gen3' || last === 'gen4' || last === 'gen5'
}

function extractModelAndQty(segment: string): { modelName: string; quantity: number } {
  const s = segment.trim()

  // 1. Trailing symbol quantity: "xxx ×2" or "xxx * 4个"
  const trailSym = s.match(/^(.*?)\s*[×*]\s*(\d+)\s*(?:个|条|块|张|颗|片|根)?$/)
  if (trailSym && trailSym[1].trim()) {
    const qty = Number(trailSym[2])
    if (qty >= 1) {
      return { modelName: trailSym[1].trim(), quantity: qty }
    }
  }

  // 2. Trailing 'x' quantity: "xxx x2" (guarded against PCIe x16 / Gen4 x8)
  const trailX = s.match(/^(.*?)\s+[xX]\s*(\d+)\s*(?:个|条|块|张|颗|片|根)?$/)
  if (trailX && trailX[1].trim()) {
    const baseName = trailX[1].trim()
    const qty = Number(trailX[2])
    if (qty >= 1 && qty <= 256 && !isPCIeLanePrefix(baseName)) {
      return { modelName: baseName, quantity: qty }
    }
  }

  // 3. Trailing count with Chinese unit after whitespace: "三星 64G 8条"
  const trailUnit = s.match(/^(.*?)\s+(\d+)\s*(?:个|条|块|张|颗|片|根)$/)
  if (trailUnit && trailUnit[1].trim()) {
    const qty = Number(trailUnit[2])
    if (qty >= 1 && qty <= 256) {
      return { modelName: trailUnit[1].trim(), quantity: qty }
    }
  }

  // 4. Leading quantity: "2*8480+" or "8× 三星 64G"
  const lead = s.match(/^(\d+)\s*[×*xX]\s*(.+)$/)
  if (lead && lead[2].trim()) {
    const qty = Number(lead[1])
    if (qty >= 1 && qty <= 256) {
      return { modelName: lead[2].trim(), quantity: qty }
    }
  }

  return { modelName: s, quantity: 1 }
}

function stripPunctAndSpace(v: string): string {
  return v.toLowerCase().replace(/[\s\-_/.,;:：()（）【】]+/g, '')
}

function matchDictionaryEntry(
  rawName: string,
  entries: DictEntryLike[] | undefined
): { value: string; matched: boolean } {
  if (!entries || entries.length === 0) {
    return { value: rawName, matched: false }
  }

  const trimmed = rawName.trim()
  const lower = trimmed.toLowerCase()

  // Exact case-insensitive match
  for (const e of entries) {
    if (e.value.trim().toLowerCase() === lower) {
      return { value: e.value, matched: true }
    }
  }

  // Space & punctuation stripped equality
  const stripped = stripPunctAndSpace(trimmed)
  if (stripped.length >= 2) {
    for (const e of entries) {
      if (stripPunctAndSpace(e.value) === stripped) {
        return { value: e.value, matched: true }
      }
    }
  }

  // Conservative token / stripped-substring match: only when >=3 chars and uniquely matches a single entry
  if (stripped.length >= 3) {
    const tokens = lower.split(/\s+/).filter(Boolean)
    if (tokens.length > 0) {
      const candidates = entries.filter((e) => {
        const target = e.value.toLowerCase()
        const targetStripped = stripPunctAndSpace(e.value)
        return tokens.every((t) => target.includes(t)) || targetStripped.includes(stripped)
      })
      if (candidates.length === 1) {
        return { value: candidates[0].value, matched: true }
      }
    }
  }

  return { value: trimmed, matched: false }
}

function splitHardwareSegments(rawValue: string): string[] {
  return rawValue
    .split(/\s+\/\s+|\s+\+\s+|[;；、]+/)
    .map((part) => part.trim())
    .filter((part) => part.length > 0 && part !== '-' && part !== '无')
}

function classifyUnlabeledLine(line: string): ParserHardwareCategory | null {
  for (const rule of KEYWORD_CATEGORY_RULES) {
    if (rule.pattern.test(line)) {
      return rule.category
    }
  }
  return null
}

/**
 * Parses copied WeChat/DingTalk/BuildBook order configuration text into structured fields and hardware items.
 */
export function parseOrderConfigText(raw: string, options: ParseTextOptions = {}): ParsedOrderConfig {
  const result: ParsedOrderConfig = {
    hardwareItems: [],
    unmatchedLines: [],
  }

  if (!raw || !raw.trim()) {
    return result
  }

  const useDict = options.matchDict !== false && Boolean(options.dictMap)
  const dictMap = options.dictMap || {}

  const addHardwareValue = (category: ParserHardwareCategory, valueText: string) => {
    const segments = splitHardwareSegments(valueText)
    for (const seg of segments) {
      const { modelName, quantity } = extractModelAndQty(seg)
      if (!modelName) continue

      let finalName = modelName
      let matchedDict = false
      if (useDict) {
        const hit = matchDictionaryEntry(modelName, dictMap[`hw:${category}`])
        finalName = hit.value
        matchedDict = hit.matched
      }

      result.hardwareItems.push({
        category,
        modelName: finalName,
        originalName: modelName,
        quantity,
        matchedDict,
      })
    }
  }

  const applyLabeledField = (rawLabel: string, rawVal: string): boolean => {
    const norm = normalizeLabel(rawLabel)
    const val = rawVal.trim()
    if (!norm) return false

    const basicField = BASIC_LABEL_MAP[norm]
    if (basicField) {
      if (!val) return true
      switch (basicField) {
        case 'orderDate': {
          const d = parseDateValue(val)
          if (d) result.orderDate = d
          return true
        }
        case 'salesperson': {
          const hit = useDict ? matchDictionaryEntry(val, dictMap['salesperson']) : { value: val }
          result.salesperson = hit.value
          return true
        }
        case 'customer': {
          const hit = useDict ? matchDictionaryEntry(val, dictMap['customer']) : { value: val }
          result.customer = hit.value
          return true
        }
        case 'machineQty': {
          const qty = parsePositiveInt(val)
          if (qty !== undefined) result.machineQty = qty
          return true
        }
        case 'unitAmount': {
          const amt = parseNonNegativeMoney(val)
          if (amt !== undefined) result.unitAmount = amt
          return true
        }
        case 'ignore':
          return true
      }
    }

    const hwCat = HW_LABEL_MAP[norm]
    if (hwCat) {
      if (val && val !== '-' && val !== '无') {
        addHardwareValue(hwCat, val)
      }
      return true
    }

    return false
  }

  const lines = raw.replace(/\r\n/g, '\n').split('\n')

  for (const rawLine of lines) {
    const cleanedLine = stripListPrefix(rawLine)
    if (!cleanedLine) continue

    // Handle inline pipe-separated fields (e.g. "业务：张三 ｜ 客户：某科技")
    const segments = cleanedLine.split(/\s*[｜|]\s*/).filter(Boolean)
    if (segments.length > 1 && segments.every((seg) => /^[^:：=]{1,16}\s*[:：=]/.test(seg.trim()))) {
      for (const seg of segments) {
        const m = seg.trim().match(/^([^:：=]+?)\s*[:：=]\s*(.*)$/)
        if (m) {
          if (!applyLabeledField(m[1], m[2])) {
            result.unmatchedLines.push(seg.trim())
          }
        }
      }
      continue
    }

    // Standard "key: value" / "key：value" / "key=value"
    const kvMatch = cleanedLine.match(/^([^:：=]{1,16}?)\s*[:：=]\s*(.+)$/)
    if (kvMatch) {
      if (applyLabeledField(kvMatch[1], kvMatch[2])) {
        continue
      }
    }

    // Space-separated label fallback (e.g. "CPU 8480+ *2")
    const spaceMatch = cleanedLine.match(/^([^\s:：=]{1,10})\s+(.+)$/)
    if (spaceMatch) {
      const norm = normalizeLabel(spaceMatch[1])
      if (BASIC_LABEL_MAP[norm] || HW_LABEL_MAP[norm]) {
        if (applyLabeledField(spaceMatch[1], spaceMatch[2])) {
          continue
        }
      }
    }

    // Unlabeled line classification fallback
    const inferredCat = classifyUnlabeledLine(cleanedLine)
    if (inferredCat) {
      addHardwareValue(inferredCat, cleanedLine)
      continue
    }

    result.unmatchedLines.push(cleanedLine)
  }

  return result
}
