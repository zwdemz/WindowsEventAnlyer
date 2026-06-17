package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"windows-event-analyzer/internal/config"
	"windows-event-analyzer/internal/controller"
	"windows-event-analyzer/internal/dao"
	"windows-event-analyzer/internal/service"
	"windows-event-analyzer/pkg/logger"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed config.yaml
var embeddedConfig []byte

//go:embed all:rules
var embeddedRules embed.FS

func main() {
	// 初始化配置(基于 exe 目录搜索 config.yaml,缺失则用默认值)
	if err := config.InitConfig(""); err != nil {
		fmt.Printf("初始化配置失败: %v\n", err)
		os.Exit(1)
	}

	// 释放内嵌资源(config.yaml + rules/),确保打包后的 exe 在任意目录均可自包含运行
	if err := releaseBundledResources(); err != nil {
		// 资源释放失败不应阻断启动(可回退默认值),仅记录日志
		fmt.Printf("释放内嵌资源警告: %v\n", err)
	}

	cfg := config.GetConfig()

	// 初始化日志
	if err := logger.InitLogger(cfg.Log.Level, cfg.Log.LogDir); err != nil {
		fmt.Printf("初始化日志失败: %v\n", err)
		os.Exit(1)
	}
	logger.Info("程序启动 (Wails 桌面模式)")
	logger.Info("应用基础目录: " + config.AppDir)

	// 初始化 DAO
	evtxDao := dao.NewEvtxDao(cfg.Server.UploadDir)
	ruleDao := dao.NewRuleDao(cfg.Rules.BuiltinDir, cfg.Rules.CustomDir)

	// 初始化 Service
	analyzeService := service.NewAnalyzeService(ruleDao)
	parseService := service.NewParseService(evtxDao, analyzeService)
	filterService := service.NewFilterService()
	treeService := service.NewTreeService()
	summaryService := service.NewSummaryService()
	exportService := service.NewExportService(cfg.Storage.ExportDir)
	eventStore := service.NewEventStore()

	// 初始化 Controller(方法签名已适配 Wails 绑定,无 HTTP 依赖)
	fileController := controller.NewFileController(evtxDao, parseService, eventStore, cfg.Server.MaxFileSize)
	eventController := controller.NewEventController(parseService, filterService, treeService, eventStore)
	ruleController := controller.NewRuleController(ruleDao, analyzeService)
	reportController := controller.NewReportController(parseService, summaryService, exportService, eventStore)

	// Wails 应用实例(承载文件对话框等原生能力)
	app := NewApp()

	// 启动 Wails 应用:前端静态资源嵌入二进制,后端方法通过绑定暴露给前端
	err := wails.Run(&options.App{
		Title:  "Windows Event 日志分析器",
		Width:  1280,
		Height: 860,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 255, G: 255, B: 255, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
			fileController,
			eventController,
			ruleController,
			reportController,
		},
	})

	if err != nil {
		fmt.Printf("应用启动失败: %v\n", err)
		os.Exit(1)
	}
}

// releaseBundledResources 将内嵌的 config.yaml 与 rules/ 目录释放到应用基础目录。
// 仅在目标文件不存在时写入,避免覆盖用户已有配置与自定义规则。
// 保证打包后的 exe 在任意目录双击运行均可自包含,无需手动拷贝资源文件。
func releaseBundledResources() error {
	baseDir := config.AppDir

	// 1. 释放 config.yaml(不存在时写入)
	configPath := filepath.Join(baseDir, "config.yaml")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		if err := os.WriteFile(configPath, embeddedConfig, 0644); err != nil {
			return fmt.Errorf("写入 config.yaml 失败: %w", err)
		}
	}

	// 2. 释放 rules/ 目录(递归写入缺失的文件)
	return fs.WalkDir(embeddedRules, "rules", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		// 目标路径:baseDir + 相对路径(保留 rules/builtin/... 结构)
		targetPath := filepath.Join(baseDir, path)
		// 仅在文件不存在时写入,不覆盖已有文件
		if _, err := os.Stat(targetPath); err == nil {
			return nil
		}
		data, err := embeddedRules.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return err
		}
		return os.WriteFile(targetPath, data, 0644)
	})
}
