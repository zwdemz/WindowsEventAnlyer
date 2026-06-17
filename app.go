package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"windows-event-analyzer/pkg/logger"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"go.uber.org/zap"
)

// App Wails 应用绑定结构,承载需要应用上下文的文件对话框等原生能力。
// 普通数据类操作由各 Controller 绑定提供,App 仅负责依赖 Wails ctx 的原生对话框。
type App struct {
	ctx context.Context
}

// NewApp 创建 App
func NewApp() *App {
	return &App{}
}

// startup Wails 启动回调,保存上下文供后续对话框调用使用
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// SelectEvtxFile 弹出打开文件对话框,供用户选择 .evtx 事件日志文件
// 返回所选文件的绝对路径;用户取消返回空字符串(非错误)
func (a *App) SelectEvtxFile() (string, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择 Windows 事件日志文件",
		Filters: []runtime.FileFilter{
			{DisplayName: "EVTX 事件日志 (*.evtx)", Pattern: "*.evtx"},
			{DisplayName: "所有文件 (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil {
		logger.Error("打开文件对话框失败", zap.Error(err))
		return "", err
	}
	return path, nil
}

// SaveFileAs 弹出另存为对话框,将源文件复制到用户选择的目标路径
// 入参 srcPath:源文件绝对路径;defaultName:对话框默认文件名
// 返回保存后的目标路径;用户取消返回空字符串(非错误)
func (a *App) SaveFileAs(srcPath, defaultName string) (string, error) {
	// 参数非空校验:无源文件直接返回(视作取消)
	if srcPath == "" {
		return "", nil
	}

	dest, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "保存导出文件",
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{
			{DisplayName: "Excel 文件 (*.xlsx)", Pattern: "*.xlsx"},
		},
	})
	if err != nil {
		logger.Error("保存文件对话框失败", zap.Error(err))
		return "", err
	}
	// 用户取消保存
	if dest == "" {
		return "", nil
	}

	// 确保目标扩展名为 .xlsx,避免用户误删后缀导致格式异常
	if filepath.Ext(dest) != ".xlsx" {
		dest += ".xlsx"
	}

	// 复制源文件到目标路径
	if err := copyFile(srcPath, dest); err != nil {
		logger.Error("复制导出文件失败", zap.String("src", srcPath), zap.String("dest", dest), zap.Error(err))
		return "", err
	}
	return dest, nil
}

// copyFile 复制文件内容(流式拷贝,适用于大文件)
func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}
