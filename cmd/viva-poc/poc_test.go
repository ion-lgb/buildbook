package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"buildbook/internal/db"
	"buildbook/internal/service"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
)

func openDemoApp(t *testing.T, initialTheme themeMode) *buildBookApp {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "buildbook-poc-test.db")
	store, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open temp db: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	if err := seedDemoData(service.NewOrderService(store), service.NewArchiveService(store)); err != nil {
		t.Fatalf("seed demo data: %v", err)
	}

	appModel, err := newBuildBookApp(store, dbPath, true, initialTheme)
	if err != nil {
		t.Fatalf("newBuildBookApp: %v", err)
	}
	return appModel
}

func TestPinyinMatching(t *testing.T) {
	cases := []struct {
		text, query string
		wantMatch   bool
	}{
		{"张三", "zs", true},
		{"张三", "zhangsan", true},
		{"星云智算", "xyzs", true},
		{"三星 64G DDR5 4800", "sx 64g", true},
		{"Intel D7-P5520 7.68T U.2", "u.2", true},
		{"希捷 Exos X20 18T SATA", "xj 18t", true},
		{"张三", "ls", false},
	}
	for _, tc := range cases {
		score := matchPinyinQuery(tc.text, tc.query)
		if (score > 0) != tc.wantMatch {
			t.Errorf("matchPinyinQuery(%q, %q) = %d, wantMatch=%v", tc.text, tc.query, score, tc.wantMatch)
		}
	}
}

func TestVivaPOCHeadlessFlowAndScreenshots(t *testing.T) {
	m := openDemoApp(t, themeLight)

	var canvas gfx.Canvas
	session, err := headless.Open(newAppConfig(m), &canvas, headless.Options{Scale: 1})
	if err != nil {
		t.Fatalf("headless.Open: %v", err)
	}
	defer session.Close()

	shotDir := os.Getenv("VIVA_POC_SCREENSHOT_DIR")
	maybeShot := func(name string) {
		if shotDir == "" {
			return
		}
		if err := os.MkdirAll(shotDir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", shotDir, err)
		}
		out := filepath.Join(shotDir, name)
		if err := session.Screenshot(out); err != nil {
			t.Logf("screenshot %s skipped/failed: %v", name, err)
		}
	}

	// 1. Verify initial Current Orders view renders Chinese data & summary.
	if !session.HasText("当前统计周期") {
		t.Fatalf("expected 当前统计周期 heading, got texts: %v", session.Texts())
	}
	if !session.HasText("星云智算") {
		t.Fatalf("expected seeded customer 星云智算 in table")
	}
	maybeShot("01-orders-light.png")

	// 2. Open Create Order Drawer and test Pinyin SmartCombobox inside Drawer.
	if err := session.ClickLabel("+ 新建装机单"); err != nil {
		t.Fatalf("click + 新建装机单: %v", err)
	}
	if err := session.Advance(350 * time.Millisecond); err != nil {
		t.Fatalf("advance drawer animation: %v", err)
	}
	if !m.drawerOpen {
		t.Fatalf("expected order drawer to be open")
	}
	if err := session.ClickLabel("业务员"); err != nil {
		t.Fatalf("click 业务员 field: %v", err)
	}
	if err := session.Type("zs"); err != nil {
		t.Fatalf("type pinyin zs: %v", err)
	}
	if err := session.Frame(); err != nil {
		t.Fatalf("frame after pinyin type: %v", err)
	}
	if !m.salespersonCombo.open {
		t.Fatalf("expected salesperson pinyin combobox popover to open on typing 'zs'")
	}
	maybeShot("02-drawer-pinyin.png")

	// Close drawer
	if err := session.ClickLabel("取消"); err != nil {
		t.Fatalf("click 取消: %v", err)
	}
	_ = session.Advance(350 * time.Millisecond)

	// 3. Switch to Stats View (native GPU BarChart)
	if err := session.ClickLabel("统计看板"); err != nil {
		t.Fatalf("click 统计看板: %v", err)
	}
	if err := session.Frame(); err != nil {
		t.Fatalf("frame stats: %v", err)
	}
	if !session.HasText("业务与客户统计看板") {
		t.Fatalf("expected stats heading after clicking 统计看板")
	}
	maybeShot("03-stats-light.png")

	// 4. Switch to Dark Theme
	if err := session.ClickLabel("深色"); err != nil {
		t.Fatalf("click 深色: %v", err)
	}
	if err := session.Frame(); err != nil {
		t.Fatalf("frame dark stats: %v", err)
	}
	maybeShot("04-stats-dark.png")

	// 5. Switch back to Orders in Dark Theme
	if err := session.ClickLabel("当前统计"); err != nil {
		t.Fatalf("click 当前统计: %v", err)
	}
	_ = session.Frame()
	maybeShot("05-orders-dark.png")
}
