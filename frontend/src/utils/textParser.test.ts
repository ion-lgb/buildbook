import test from 'node:test'
import assert from 'node:assert/strict'
import { parseOrderConfigText } from './textParser.ts'

test('parses BuildBook formatSingleOrderText output round-trip', () => {
  const sample = [
    '日期：2026-12-05',
    '业务：张三 ｜ 客户：某科技',
    'CPU：8480+ ×2',
    '主板：超微 X13DEI',
    '硬盘：三星 PM9A3 1T M.2 / 希捷 16T 企业级 HDD ×4',
    'GPU：RTX 4090 ×4',
    '台数：5台 ｜ 单台：80元 ｜ 金额：400元',
  ].join('\n')

  const parsed = parseOrderConfigText(sample)
  assert.equal(parsed.orderDate, '2026-12-05')
  assert.equal(parsed.salesperson, '张三')
  assert.equal(parsed.customer, '某科技')
  assert.equal(parsed.machineQty, 5)
  assert.equal(parsed.unitAmount, 80)
  assert.equal(parsed.unmatchedLines.length, 0)

  assert.deepEqual(
    parsed.hardwareItems.map((i) => [i.category, i.modelName, i.quantity]),
    [
      ['CPU', '8480+', 2],
      ['主板', '超微 X13DEI', 1],
      ['硬盘', '三星 PM9A3 1T M.2', 1],
      ['硬盘', '希捷 16T 企业级 HDD', 4],
      ['GPU', 'RTX 4090', 4],
    ]
  )
})

test('parses WeChat numbered list with mixed separators, 系统盘/数据盘, and PCIe x16 guard', () => {
  const sample = [
    '客户：星辰计算',
    '1. CPU: 8480+ *2',
    '2、内存: 8*三星 64G DDR5',
    '3. 系统盘: 三星 PM9A3 960G M.2 *1',
    '4. 数据盘: 希捷 16T HDD *4 + 英特尔 P5520 U.2 x2',
    '- 显卡: RTX 4090 x 4',
    '• 网卡: Mellanox CX6 100G PCIe x16',
    '数量: 3台',
  ].join('\n')

  const parsed = parseOrderConfigText(sample)
  assert.equal(parsed.customer, '星辰计算')
  assert.equal(parsed.machineQty, 3)
  assert.deepEqual(
    parsed.hardwareItems.map((i) => [i.category, i.modelName, i.quantity]),
    [
      ['CPU', '8480+', 2],
      ['内存', '三星 64G DDR5', 8],
      ['硬盘', '三星 PM9A3 960G M.2', 1],
      ['硬盘', '希捷 16T HDD', 4],
      ['硬盘', '英特尔 P5520 U.2', 2],
      ['GPU', 'RTX 4090', 4],
      ['网卡', 'Mellanox CX6 100G PCIe x16', 1],
    ]
  )
})

test('classifies unlabeled hardware lines and reports unmatched lines', () => {
  const sample = [
    'Intel Xeon 4314 *2',
    '超微 X12DPi-N6',
    '三星 32G DDR4 *8',
    '2000W 冗余电源 *2',
    '这是一句无法分类的聊天说明',
  ].join('\n')

  const parsed = parseOrderConfigText(sample)
  assert.deepEqual(
    parsed.hardwareItems.map((i) => [i.category, i.modelName, i.quantity]),
    [
      ['CPU', 'Intel Xeon 4314', 2],
      ['主板', '超微 X12DPi-N6', 1],
      ['内存', '三星 32G DDR4', 8],
      ['电源', '2000W 冗余电源', 2],
    ]
  )
  assert.deepEqual(parsed.unmatchedLines, ['这是一句无法分类的聊天说明'])
})

test('normalizes against dictionary when matchDict is enabled', () => {
  const dictMap = {
    'hw:CPU': [{ value: 'Intel Xeon Platinum 8480+', useCount: 12 }],
    'hw:GPU': [{ value: 'NVIDIA RTX 4090 24G', useCount: 10 }],
    'hw:内存': [
      { value: '三星 32G DDR5', useCount: 8 },
      { value: '三星 64G DDR5', useCount: 20 },
    ],
  }

  const sample = [
    'CPU: 8480+ *2',
    'GPU: rtx409024g *4',
    '内存: 三星 DDR5 *8',
  ].join('\n')

  const matched = parseOrderConfigText(sample, { dictMap, matchDict: true })
  assert.equal(matched.hardwareItems[0].modelName, 'Intel Xeon Platinum 8480+')
  assert.equal(matched.hardwareItems[0].originalName, '8480+')
  assert.equal(matched.hardwareItems[0].matchedDict, true)

  assert.equal(matched.hardwareItems[1].modelName, 'NVIDIA RTX 4090 24G')
  assert.equal(matched.hardwareItems[1].matchedDict, true)

  // Ambiguous match (both 32G and 64G match "三星 DDR5") should stay as original
  assert.equal(matched.hardwareItems[2].modelName, '三星 DDR5')
  assert.equal(matched.hardwareItems[2].matchedDict, false)

  const unmatched = parseOrderConfigText(sample, { dictMap, matchDict: false })
  assert.equal(unmatched.hardwareItems[0].modelName, '8480+')
  assert.equal(unmatched.hardwareItems[0].matchedDict, false)
})
