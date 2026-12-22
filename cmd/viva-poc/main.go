package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"buildbook/internal/db"
	"buildbook/internal/service"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
)

func main() {
	demoMode := flag.Bool("demo", false, "使用临时演示数据库并预填测试装机数据（不修改真实 buildbook.db）")
	dbPathFlag := flag.String("db", "", "指定 SQLite 数据库路径（默认使用 BuildBook 真实数据目录）")
	themeFlag := flag.String("theme", "light", "初始外观主题: light | dark | system（不传则使用已保存的偏好）")
	flag.Parse()

	themeExplicit := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "theme" {
			themeExplicit = true
		}
	})

	var (
		dbPath  string
		tempDir string
		err     error
	)

	if *demoMode {
		tempDir, err = os.MkdirTemp("", "buildbook-viva-demo-*")
		if err != nil {
			log.Fatalf("创建临时演示目录失败: %v", err)
		}
		defer os.RemoveAll(tempDir)
		dbPath = filepath.Join(tempDir, "buildbook-demo.db")
	} else if *dbPathFlag != "" {
		dbPath = *dbPathFlag
	} else {
		dataDir, err := db.DefaultDataDir()
		if err != nil {
			log.Fatalf("获取数据目录失败: %v", err)
		}
		dbPath = filepath.Join(dataDir, "buildbook.db")
	}

	store, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("打开数据库 %s 失败: %v", dbPath, err)
	}
	defer store.Close()

	if *demoMode {
		orderSvc := service.NewOrderService(store)
		archiveSvc := service.NewArchiveService(store)
		templateSvc := service.NewTemplateService(store)
		if err := seedDemoData(orderSvc, archiveSvc, templateSvc); err != nil {
			log.Fatalf("初始化演示数据失败: %v", err)
		}
	}

	initialTheme := themeLight
	if themeExplicit {
		switch *themeFlag {
		case "dark":
			initialTheme = themeDark
		case "system":
			initialTheme = themeSystem
		}
	}

	model, err := newBuildBookApp(store, dbPath, *demoMode, initialTheme, themeExplicit)
	if err != nil {
		log.Fatalf("初始化 BuildBook Viva 失败: %v", err)
	}

	stopWatch := app.WatchSystemAppearance(func() {
		model.postUI(func() {
			if model.themeMode == themeSystem {
				model.applyTheme()
			}
		})
	})
	defer stopWatch()

	var canvas gfx.Canvas
	if err := app.RunCanvas(newAppConfig(model), &canvas); err != nil {
		fmt.Fprintf(os.Stderr, "运行失败: %v\n", err)
		os.Exit(1)
	}
}
