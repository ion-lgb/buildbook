package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"buildbook/internal/model"
)

type ParseTextOptions struct {
	DictMap   map[string][]model.DictItemDTO
	MatchDict bool
}

type ParsedHardwareItem struct {
	Category     string
	ModelName    string
	OriginalName string
	Quantity     int
	MatchedDict  bool
}

type ParsedOrderConfig struct {
	OrderDate      string
	Salesperson    string
	Customer       string
	MachineQty     int
	HasMachineQty  bool
	UnitAmount     float64
	HasUnitAmount  bool
	HardwareItems  []ParsedHardwareItem
	UnmatchedLines []string
}

func (p ParsedOrderConfig) HasContent() bool {
	return p.OrderDate != "" ||
		p.Salesperson != "" ||
		p.Customer != "" ||
		p.HasMachineQty ||
		p.HasUnitAmount ||
		len(p.HardwareItems) > 0
}

var basicLabelMap = map[string]string{
	"日期":   "orderDate",
	"装机日期": "orderDate",
	"时间":   "orderDate",
	"业务":   "salesperson",
	"业务员":  "salesperson",
	"销售":   "salesperson",
	"客户":   "customer",
	"客户名称": "customer",
	"单位":   "customer",
	"台数":   "machineQty",
	"数量":   "machineQty",
	"机器台数": "machineQty",
	"单台":   "unitAmount",
	"单台金额": "unitAmount",
	"单价":   "unitAmount",
	"单台提成": "unitAmount",
	"金额":   "ignore",
	"总金额":  "ignore",
	"合计":   "ignore",
	"总计":   "ignore",
}

var hwLabelMap = map[string]string{
	"cpu":   "CPU",
	"处理器":   "CPU",
	"主板":    "主板",
	"内存":    "内存",
	"内存条":   "内存",
	"硬盘":    "硬盘",
	"系统盘":   "硬盘",
	"数据盘":   "硬盘",
	"ssd":   "硬盘",
	"hdd":   "硬盘",
	"nvme":  "硬盘",
	"存储":    "硬盘",
	"电源":    "电源",
	"机箱":    "机箱",
	"准系统":   "机箱",
	"服务器机箱": "机箱",
	"gpu":   "GPU",
	"显卡":    "GPU",
	"加速卡":   "GPU",
	"算力卡":   "GPU",
	"网卡":    "网卡",
	"阵列卡":   "阵列卡",
	"raid":  "阵列卡",
	"raid卡": "阵列卡",
	"hba":   "阵列卡",
	"hba卡":  "阵列卡",
	"其他":    "其他",
	"其它":    "其他",
	"备注":    "其他",
	"配件":    "其他",
	"导轨":    "其他",
	"散热":    "其他",
	"散热器":   "其他",
}

type keywordCategoryRule struct {
	category string
	pattern  *regexp.Regexp
}

var keywordCategoryRules = []keywordCategoryRule{
	{"GPU", regexp.MustCompile(`(?i)(rtx|gtx|a100|h100|h200|a800|h800|l40s?|l20|4090|5090|3090|tesla|quadro|显卡|加速卡)`)},
	{"阵列卡", regexp.MustCompile(`(?i)(raid|hba|9361|9460|9560|9670|3008|3108|阵列卡)`)},
	{"网卡", regexp.MustCompile(`(?i)(万兆|25g|40g|100g|200g|400g|mellanox|connectx|cx-?[4567]|x710|x520|e810|i350|网卡)`)},
	{"CPU", regexp.MustCompile(`(?i)(xeon|epyc|至强|霄龙|8480|8468|8358|6430|6338|6248|5318|4314|9654|9554|9354|cpu)`)},
	{"主板", regexp.MustCompile(`(?i)(超微|supermicro|x1[123]|h1[23]|c621|c741|mz33|romep|主板)`)},
	{"内存", regexp.MustCompile(`(?i)(ddr[45]|rdimm|lrdimm|ecc\s*reg|内存)`)},
	{"硬盘", regexp.MustCompile(`(?i)(nvme|m\.2|u\.2|ssd|hdd|pm9a3|pm893|p5520|p5620|s4520|s4620|希捷|西数|镁光|固态|机械盘|企业级盘)`)},
	{"电源", regexp.MustCompile(`(?i)(\b\d{3,4}\s*w\b|冗余|铂金|钛金|电源)`)},
	{"机箱", regexp.MustCompile(`(?i)(\b[124]u\b|机箱|准系统|盘位|塔式|导轨)`)},
}

var (
	reListPrefix     = regexp.MustCompile(`^(?:\d+[.、)）]\s*|[-•·*]\s+)`)
	reNormLabelJunk  = regexp.MustCompile(`[\s【】\[\]()（）]+`)
	reDateYMD        = regexp.MustCompile(`^(\d{4})-(\d{1,2})-(\d{1,2})$`)
	reFirstDigits    = regexp.MustCompile(`(\d+)`)
	reTrailSymQty    = regexp.MustCompile(`^(.*?)\s*[×*]\s*(\d+)\s*(?:个|条|块|张|颗|片|根)?$`)
	reTrailXQty      = regexp.MustCompile(`^(.*?)\s+[xX]\s*(\d+)\s*(?:个|条|块|张|颗|片|根)?$`)
	reTrailUnitQty   = regexp.MustCompile(`^(.*?)\s+(\d+)\s*(?:个|条|块|张|颗|片|根)$`)
	reLeadQty        = regexp.MustCompile(`^(\d+)\s*[×*xX]\s*(.+)$`)
	reStripPunct     = regexp.MustCompile(`[\s\-_/.,;:：()（）【】]+`)
	reSplitHWSegs    = regexp.MustCompile(`\s+/\s+|\s+\+\s+|[;；、]+`)
	reSplitPipe      = regexp.MustCompile(`\s*[｜|]\s*`)
	rePipeKVCheck    = regexp.MustCompile(`^[^:：=]{1,16}\s*[:：=]`)
	rePipeKVExtract  = regexp.MustCompile(`^([^:：=]+?)\s*[:：=]\s*(.*)$`)
	reStandardKV     = regexp.MustCompile(`^([^:：=]{1,16}?)\s*[:：=]\s*(.+)$`)
	reSpaceKV        = regexp.MustCompile(`^([^\s:：=]{1,10})\s+(.+)$`)
	reMoneyCleanJunk = regexp.MustCompile(`[¥￥,\s元台]`)
)

func stripListPrefix(line string) string {
	return strings.TrimSpace(reListPrefix.ReplaceAllString(strings.TrimSpace(line), ""))
}

func normalizeParserLabel(label string) string {
	return reNormLabelJunk.ReplaceAllString(strings.ToLower(strings.TrimSpace(label)), "")
}

func parseDateValue(raw string) (string, bool) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.NewReplacer("年", "-", "月", "-", "日", "", ".", "-", "/", "-").Replace(cleaned)
	m := reDateYMD.FindStringSubmatch(cleaned)
	if len(m) != 4 {
		return "", false
	}
	y, _ := strconv.Atoi(m[1])
	mo, _ := strconv.Atoi(m[2])
	d, _ := strconv.Atoi(m[3])
	if mo < 1 || mo > 12 || d < 1 || d > 31 {
		return "", false
	}
	return fmt.Sprintf("%04d-%02d-%02d", y, mo, d), true
}

func parsePositiveIntVal(raw string) (int, bool) {
	m := reFirstDigits.FindStringSubmatch(strings.TrimSpace(raw))
	if len(m) != 2 {
		return 0, false
	}
	val, err := strconv.Atoi(m[1])
	if err != nil || val < 1 {
		return 0, false
	}
	return val, true
}

func parseNonNegativeMoneyVal(raw string) (float64, bool) {
	cleaned := strings.TrimSpace(reMoneyCleanJunk.ReplaceAllString(raw, ""))
	if cleaned == "" {
		return 0, false
	}
	val, err := strconv.ParseFloat(cleaned, 64)
	if err != nil || math.IsNaN(val) || math.IsInf(val, 0) || val < 0 {
		return 0, false
	}
	return model.RoundMoney(val), true
}

func isPCIeLanePrefix(name string) bool {
	tokens := strings.Fields(strings.ToLower(strings.TrimSpace(name)))
	if len(tokens) == 0 {
		return false
	}
	last := strings.TrimRight(tokens[len(tokens)-1], ":-_/")
	switch last {
	case "pcie", "pci-e", "gen3", "gen4", "gen5":
		return true
	}
	return false
}

func extractModelAndQty(segment string) (string, int) {
	s := strings.TrimSpace(segment)

	// 1. Trailing symbol quantity: "xxx ×2" or "xxx * 4个"
	if m := reTrailSymQty.FindStringSubmatch(s); len(m) == 3 {
		if base := strings.TrimSpace(m[1]); base != "" {
			if qty, err := strconv.Atoi(m[2]); err == nil && qty >= 1 {
				return base, qty
			}
		}
	}

	// 2. Trailing 'x' quantity: "xxx x2" (guarded against PCIe x16 / Gen4 x8)
	if m := reTrailXQty.FindStringSubmatch(s); len(m) == 3 {
		if base := strings.TrimSpace(m[1]); base != "" {
			if qty, err := strconv.Atoi(m[2]); err == nil && qty >= 1 && qty <= 256 && !isPCIeLanePrefix(base) {
				return base, qty
			}
		}
	}

	// 3. Trailing count with Chinese unit after whitespace: "三星 64G 8条"
	if m := reTrailUnitQty.FindStringSubmatch(s); len(m) == 3 {
		if base := strings.TrimSpace(m[1]); base != "" {
			if qty, err := strconv.Atoi(m[2]); err == nil && qty >= 1 && qty <= 256 {
				return base, qty
			}
		}
	}

	// 4. Leading quantity: "2*8480+" or "8× 三星 64G"
	if m := reLeadQty.FindStringSubmatch(s); len(m) == 3 {
		if base := strings.TrimSpace(m[2]); base != "" {
			if qty, err := strconv.Atoi(m[1]); err == nil && qty >= 1 && qty <= 256 {
				return base, qty
			}
		}
	}

	return s, 1
}

func stripPunctAndSpace(v string) string {
	return reStripPunct.ReplaceAllString(strings.ToLower(v), "")
}

func matchDictionaryEntry(rawName string, entries []model.DictItemDTO) (string, bool) {
	trimmed := strings.TrimSpace(rawName)
	if len(entries) == 0 {
		return trimmed, false
	}

	lower := strings.ToLower(trimmed)
	for _, e := range entries {
		if strings.ToLower(strings.TrimSpace(e.Value)) == lower {
			return e.Value, true
		}
	}

	stripped := stripPunctAndSpace(trimmed)
	if len([]rune(stripped)) >= 2 {
		for _, e := range entries {
			if stripPunctAndSpace(e.Value) == stripped {
				return e.Value, true
			}
		}
	}

	if len([]rune(stripped)) >= 3 {
		tokens := strings.Fields(lower)
		if len(tokens) > 0 {
			var candidates []model.DictItemDTO
			for _, e := range entries {
				target := strings.ToLower(e.Value)
				targetStripped := stripPunctAndSpace(e.Value)
				allTok := true
				for _, t := range tokens {
					if !strings.Contains(target, t) {
						allTok = false
						break
					}
				}
				if allTok || strings.Contains(targetStripped, stripped) {
					candidates = append(candidates, e)
				}
			}
			if len(candidates) == 1 {
				return candidates[0].Value, true
			}
		}
	}

	return trimmed, false
}

func splitHardwareSegments(rawValue string) []string {
	parts := reSplitHWSegs.Split(rawValue, -1)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" && p != "-" && p != "无" {
			out = append(out, p)
		}
	}
	return out
}

func classifyUnlabeledLine(line string) string {
	for _, rule := range keywordCategoryRules {
		if rule.pattern.MatchString(line) {
			return rule.category
		}
	}
	return ""
}

// parseOrderConfigText mirrors frontend/src/utils/textParser.ts.
func parseOrderConfigText(raw string, opts ParseTextOptions) ParsedOrderConfig {
	result := ParsedOrderConfig{}
	if strings.TrimSpace(raw) == "" {
		return result
	}

	useDict := opts.MatchDict && opts.DictMap != nil

	addHardwareValue := func(category, valueText string) {
		for _, seg := range splitHardwareSegments(valueText) {
			modelName, qty := extractModelAndQty(seg)
			if modelName == "" {
				continue
			}
			finalName := modelName
			matchedDict := false
			if useDict {
				finalName, matchedDict = matchDictionaryEntry(modelName, opts.DictMap[model.HardwareDictType(category)])
			}
			result.HardwareItems = append(result.HardwareItems, ParsedHardwareItem{
				Category:     category,
				ModelName:    finalName,
				OriginalName: modelName,
				Quantity:     qty,
				MatchedDict:  matchedDict,
			})
		}
	}

	applyLabeledField := func(rawLabel, rawVal string) bool {
		norm := normalizeParserLabel(rawLabel)
		val := strings.TrimSpace(rawVal)
		if norm == "" {
			return false
		}

		if basicField, ok := basicLabelMap[norm]; ok {
			if val == "" {
				return true
			}
			switch basicField {
			case "orderDate":
				if d, ok := parseDateValue(val); ok {
					result.OrderDate = d
				}
				return true
			case "salesperson":
				if useDict {
					result.Salesperson, _ = matchDictionaryEntry(val, opts.DictMap[model.DictTypeSalesperson])
				} else {
					result.Salesperson = val
				}
				return true
			case "customer":
				if useDict {
					result.Customer, _ = matchDictionaryEntry(val, opts.DictMap[model.DictTypeCustomer])
				} else {
					result.Customer = val
				}
				return true
			case "machineQty":
				if qty, ok := parsePositiveIntVal(val); ok {
					result.MachineQty = qty
					result.HasMachineQty = true
				}
				return true
			case "unitAmount":
				if amt, ok := parseNonNegativeMoneyVal(val); ok {
					result.UnitAmount = amt
					result.HasUnitAmount = true
				}
				return true
			case "ignore":
				return true
			}
		}

		if hwCat, ok := hwLabelMap[norm]; ok {
			if val != "" && val != "-" && val != "无" {
				addHardwareValue(hwCat, val)
			}
			return true
		}

		return false
	}

	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	for _, rawLine := range lines {
		cleanedLine := stripListPrefix(rawLine)
		if cleanedLine == "" {
			continue
		}

		// Handle inline pipe-separated fields (e.g. "业务：张三 ｜ 客户：某科技")
		rawSegs := reSplitPipe.Split(cleanedLine, -1)
		var segs []string
		for _, s := range rawSegs {
			if st := strings.TrimSpace(s); st != "" {
				segs = append(segs, st)
			}
		}
		if len(segs) > 1 {
			allKV := true
			for _, seg := range segs {
				if !rePipeKVCheck.MatchString(seg) {
					allKV = false
					break
				}
			}
			if allKV {
				for _, seg := range segs {
					if m := rePipeKVExtract.FindStringSubmatch(seg); len(m) == 3 {
						if !applyLabeledField(m[1], m[2]) {
							result.UnmatchedLines = append(result.UnmatchedLines, seg)
						}
					}
				}
				continue
			}
		}

		// Standard "key: value" / "key：value" / "key=value"
		if m := reStandardKV.FindStringSubmatch(cleanedLine); len(m) == 3 {
			if applyLabeledField(m[1], m[2]) {
				continue
			}
		}

		// Space-separated label fallback (e.g. "CPU 8480+ *2")
		if m := reSpaceKV.FindStringSubmatch(cleanedLine); len(m) == 3 {
			norm := normalizeParserLabel(m[1])
			_, isBasic := basicLabelMap[norm]
			_, isHW := hwLabelMap[norm]
			if isBasic || isHW {
				if applyLabeledField(m[1], m[2]) {
					continue
				}
			}
		}

		// Unlabeled line classification fallback
		if inferredCat := classifyUnlabeledLine(cleanedLine); inferredCat != "" {
			addHardwareValue(inferredCat, cleanedLine)
			continue
		}

		result.UnmatchedLines = append(result.UnmatchedLines, cleanedLine)
	}

	return result
}
