import type { model } from '../../wailsjs/go/models'
import { HARDWARE_CATEGORIES } from './format'

export interface ReportOrderLike {
  orderDate: string
  salesperson: string
  customer: string
  machineQty: number
  unitAmount: number
  totalAmount: number
  hardwareItems?: Array<{ category: string; modelName: string; quantity: number }>
  hardwareSummary?: Record<string, string>
}

export interface SalespersonReportRow {
  name: string
  totalMachines: number
  gpuMachines: number
  totalAmount: number
}

export function orderHasGpu(order: ReportOrderLike): boolean {
  const gpuSummary = (order.hardwareSummary?.['GPU'] || '').trim()
  if (gpuSummary.length > 0) return true
  if (order.hardwareItems && order.hardwareItems.length > 0) {
    return order.hardwareItems.some(
      (item) => item.category === 'GPU' && (item.modelName || '').trim().length > 0
    )
  }
  return false
}

function plainMoney(amount: number): string {
  const rounded = Math.round((Number(amount) || 0) * 100) / 100
  return Number(rounded.toFixed(2)).toString()
}

export function aggregateFinanceSummary(orders: ReportOrderLike[]): {
  rows: SalespersonReportRow[]
  totalMachines: number
  gpuMachines: number
  totalAmount: number
} {
  const map = new Map<string, SalespersonReportRow>()
  let totalMachines = 0
  let gpuMachines = 0
  let totalAmount = 0

  for (const o of orders) {
    const name = (o.salesperson || '').trim() || '未填写'
    const qty = Number(o.machineQty) || 0
    const amt = Number(o.totalAmount) || 0
    const hasGpu = orderHasGpu(o)
    const gpuQty = hasGpu ? qty : 0

    totalMachines += qty
    gpuMachines += gpuQty
    totalAmount = Math.round((totalAmount + amt) * 100) / 100

    const existing = map.get(name)
    if (existing) {
      existing.totalMachines += qty
      existing.gpuMachines += gpuQty
      existing.totalAmount = Math.round((existing.totalAmount + amt) * 100) / 100
    } else {
      map.set(name, {
        name,
        totalMachines: qty,
        gpuMachines: gpuQty,
        totalAmount: Math.round(amt * 100) / 100,
      })
    }
  }

  return {
    rows: Array.from(map.values()),
    totalMachines,
    gpuMachines,
    totalAmount,
  }
}

export function formatFinanceReportFromStats(
  rows: SalespersonReportRow[],
  totalMachines: number,
  gpuMachines: number,
  totalAmount: number
): string {
  const lines: string[] = ['装机数量：', '']

  for (const r of rows) {
    if (r.gpuMachines <= 0) {
      lines.push(`${r.name}：${r.totalMachines}台`)
    } else if (r.gpuMachines >= r.totalMachines) {
      lines.push(`${r.name}：${r.totalMachines}台（GPU）`)
    } else {
      lines.push(`${r.name}：${r.totalMachines}台（${r.gpuMachines}台GPU）`)
    }
  }

  lines.push('')
  if (gpuMachines > 0) {
    lines.push(`共计：${totalMachines}台（${gpuMachines}台GPU）`)
  } else {
    lines.push(`共计：${totalMachines}台`)
  }
  lines.push(`金额：${plainMoney(totalAmount)}元`)

  return lines.join('\n')
}

export function formatFinanceReport(orders: ReportOrderLike[]): string {
  const { rows, totalMachines, gpuMachines, totalAmount } = aggregateFinanceSummary(orders)
  return formatFinanceReportFromStats(rows, totalMachines, gpuMachines, totalAmount)
}

export function formatSingleOrderText(order: model.OrderDTO | model.ArchivedOrderDTO): string {
  const lines: string[] = [
    `日期：${order.orderDate}`,
    `业务：${order.salesperson} ｜ 客户：${order.customer}`,
  ]
  for (const cat of HARDWARE_CATEGORIES) {
    const val = (order.hardwareSummary?.[cat] || '').trim()
    if (val) {
      lines.push(`${cat}：${val}`)
    }
  }
  lines.push(
    `台数：${order.machineQty}台 ｜ 单台：${plainMoney(order.unitAmount)}元 ｜ 金额：${plainMoney(order.totalAmount)}元`
  )
  return lines.join('\n')
}

export async function copyTextToClipboard(text: string): Promise<void> {
  if (navigator.clipboard && navigator.clipboard.writeText) {
    try {
      await navigator.clipboard.writeText(text)
      return
    } catch {
      // Fall through to legacy execCommand fallback for restricted WebViews.
    }
  }
  const textarea = document.createElement('textarea')
  textarea.value = text
  textarea.style.position = 'fixed'
  textarea.style.opacity = '0'
  document.body.appendChild(textarea)
  textarea.focus()
  textarea.select()
  const ok = document.execCommand('copy')
  document.body.removeChild(textarea)
  if (!ok) {
    throw new Error('复制到剪贴板失败')
  }
}
