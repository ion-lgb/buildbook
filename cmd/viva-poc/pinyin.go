package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"buildbook/internal/model"
	"github.com/mozillazg/go-pinyin"
)

type pinyinIndex struct {
	lower    string
	initials string
	full     string
}

var (
	pinyinMu    sync.RWMutex
	pinyinCache = make(map[string]pinyinIndex, 512)
	pinyinArgs  = func() pinyin.Args {
		a := pinyin.NewArgs()
		a.Style = pinyin.Normal
		return a
	}()
)

func hasCJK(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func getPinyinIndex(text string) pinyinIndex {
	pinyinMu.RLock()
	if idx, ok := pinyinCache[text]; ok {
		pinyinMu.RUnlock()
		return idx
	}
	pinyinMu.RUnlock()

	lower := strings.ToLower(text)
	var initials, full string
	if hasCJK(text) {
		var initBuf, fullBuf strings.Builder
		for _, r := range text {
			if unicode.Is(unicode.Han, r) {
				syllables := pinyin.SinglePinyin(r, pinyinArgs)
				if len(syllables) > 0 && syllables[0] != "" {
					s := strings.ToLower(syllables[0])
					initBuf.WriteByte(s[0])
					fullBuf.WriteString(s)
				}
			} else if !unicode.IsSpace(r) {
				lr := unicode.ToLower(r)
				initBuf.WriteRune(lr)
				fullBuf.WriteRune(lr)
			}
		}
		initials = initBuf.String()
		full = fullBuf.String()
	}

	idx := pinyinIndex{lower: lower, initials: initials, full: full}
	pinyinMu.Lock()
	if len(pinyinCache) > 4000 {
		clear(pinyinCache)
	}
	pinyinCache[text] = idx
	pinyinMu.Unlock()
	return idx
}

// matchPinyinQuery mirrors frontend/src/utils/format.ts:matchPinyinQuery so
// users can search Chinese hardware models/names by substring, pinyin initials,
// full pinyin, or multi-token queries (e.g. "sx 1t" or "zs").
func matchPinyinQuery(text, query string) int {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return 1
	}

	idx := getPinyinIndex(text)
	switch {
	case idx.lower == q:
		return 100
	case strings.HasPrefix(idx.lower, q):
		return 90
	case strings.Contains(idx.lower, q):
		return 80
	case idx.initials != "" && strings.HasPrefix(idx.initials, q):
		return 75
	case idx.initials != "" && strings.Contains(idx.initials, q):
		return 65
	case idx.full != "" && strings.HasPrefix(idx.full, q):
		return 60
	case idx.full != "" && strings.Contains(idx.full, q):
		return 50
	}

	tokens := strings.Fields(q)
	if len(tokens) > 1 {
		allMatch := true
		for _, t := range tokens {
			if !strings.Contains(idx.lower, t) &&
				(idx.initials == "" || !strings.Contains(idx.initials, t)) &&
				(idx.full == "" || !strings.Contains(idx.full, t)) {
				allMatch = false
				break
			}
		}
		if allMatch {
			return 45
		}
	}
	return 0
}

func filterDictOptions(options []model.DictItemDTO, query string, maxItems int) []model.DictItemDTO {
	if maxItems <= 0 {
		maxItems = 10
	}
	q := strings.TrimSpace(query)
	if q == "" {
		if len(options) <= maxItems {
			return options
		}
		return options[:maxItems]
	}

	type scored struct {
		item  model.DictItemDTO
		score int
	}
	matches := make([]scored, 0, min(len(options), maxItems))
	for _, item := range options {
		if score := matchPinyinQuery(item.Value, q); score > 0 {
			matches = append(matches, scored{item: item, score: score})
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		if matches[i].item.UseCount != matches[j].item.UseCount {
			return matches[i].item.UseCount > matches[j].item.UseCount
		}
		return matches[i].item.Value < matches[j].item.Value
	})
	if len(matches) > maxItems {
		matches = matches[:maxItems]
	}
	out := make([]model.DictItemDTO, len(matches))
	for i, m := range matches {
		out[i] = m.item
	}
	return out
}

func formatMoney(amount float64) string {
	rounded := math.Round(amount*100) / 100
	neg := rounded < 0
	if neg {
		rounded = -rounded
	}
	whole := int64(math.Floor(rounded + 1e-9))
	frac := int64(math.Round((rounded - float64(whole)) * 100))
	if frac >= 100 {
		whole++
		frac = 0
	}

	s := fmt.Sprintf("%d", whole)
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	rem := len(s) % 3
	if rem > 0 {
		b.WriteString(s[:rem])
		if len(s) > rem {
			b.WriteByte(',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	if frac > 0 {
		fracStr := fmt.Sprintf("%02d", frac)
		fracStr = strings.TrimRight(fracStr, "0")
		b.WriteByte('.')
		b.WriteString(fracStr)
	}
	return b.String()
}

func todayString() string {
	return time.Now().Format("2006-01-02")
}

func formatSingleOrderText(order model.OrderDTO) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s | 业务:%s | 客户:%s | %d台 × ¥%s = ¥%s\n",
		order.OrderDate,
		order.Salesperson,
		order.Customer,
		order.MachineQty,
		formatMoney(order.UnitAmount),
		formatMoney(order.TotalAmount),
	)
	for _, cat := range model.HardwareCategories {
		if v := strings.TrimSpace(order.HardwareSummary[cat]); v != "" {
			fmt.Fprintf(&b, "%s: %s\n", cat, v)
		}
	}
	return strings.TrimSpace(b.String())
}
