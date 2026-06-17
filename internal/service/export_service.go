package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"windows-event-analyzer/internal/model"
	"windows-event-analyzer/pkg/logger"

	"github.com/xuri/excelize/v2"
	"go.uber.org/zap"
)

// ExportService 导出服务
type ExportService struct {
	exportDir string
}

// NewExportService 创建 ExportService
func NewExportService(exportDir string) *ExportService {
	return &ExportService{
		exportDir: exportDir,
	}
}

// GetExportDir 获取导出目录
func (s *ExportService) GetExportDir() string {
	return s.exportDir
}

// ExportToExcel 导出到 Excel
func (s *ExportService) ExportToExcel(events []model.EventRecord, stats *model.EventStatistics, filename string) (string, error) {
	f := excelize.NewFile()
	defer f.Close()

	// 创建事件列表 Sheet
	sheetIndex, _ := f.NewSheet("事件列表")
	f.SetActiveSheet(sheetIndex)

	// 设置表头
	headers := []string{"事件ID", "时间", "级别", "来源", "计算机", "消息", "严重等级", "标签", "匹配规则"}
	for i, header := range headers {
		colName := getExcelColumnName(i)
		cell := fmt.Sprintf("%s1", colName)
		f.SetCellValue("事件列表", cell, header)
	}

	// 填充事件数据
	for i, event := range events {
		row := i + 2
		f.SetCellValue("事件列表", fmt.Sprintf("A%d", row), event.EventID)
		f.SetCellValue("事件列表", fmt.Sprintf("B%d", row), event.TimeCreated.Format(time.RFC3339))
		f.SetCellValue("事件列表", fmt.Sprintf("C%d", row), event.Level)
		f.SetCellValue("事件列表", fmt.Sprintf("D%d", row), event.Provider)
		f.SetCellValue("事件列表", fmt.Sprintf("E%d", row), event.Computer)
		f.SetCellValue("事件列表", fmt.Sprintf("F%d", row), event.Message)
		f.SetCellValue("事件列表", fmt.Sprintf("G%d", row), event.Severity)
		f.SetCellValue("事件列表", fmt.Sprintf("H%d", row), fmt.Sprintf("%v", event.Tags))
		f.SetCellValue("事件列表", fmt.Sprintf("I%d", row), fmt.Sprintf("%v", event.MatchedRules))
	}

	// 创建统计 Sheet
	if stats != nil {
		_, _ = f.NewSheet("统计信息")
		f.SetCellValue("统计信息", "A1", "总事件数")
		f.SetCellValue("统计信息", "B1", stats.TotalCount)

		f.SetCellValue("统计信息", "A3", "按事件ID统计")
		row := 4
		for eventID, count := range stats.ByEventID {
			f.SetCellValue("统计信息", fmt.Sprintf("A%d", row), eventID)
			f.SetCellValue("统计信息", fmt.Sprintf("B%d", row), count)
			row++
		}

		f.SetCellValue("统计信息", fmt.Sprintf("A%d", row+1), "按级别统计")
		row += 2
		for level, count := range stats.ByLevel {
			f.SetCellValue("统计信息", fmt.Sprintf("A%d", row), level)
			f.SetCellValue("统计信息", fmt.Sprintf("B%d", row), count)
			row++
		}
	}

	// 保存文件
	if filename == "" {
		filename = fmt.Sprintf("event_report_%s.xlsx", time.Now().Format("20060102_150405"))
	}
	filePath := filepath.Join(s.exportDir, filename)

	if err := f.SaveAs(filePath); err != nil {
		logger.Error("保存 Excel 文件失败", zap.Error(err))
		return "", err
	}

	logger.Info("Excel 文件已导出", zap.String("path", filePath))
	return filePath, nil
}

// ExportToCSV 导出到 CSV
func (s *ExportService) ExportToCSV(events []model.EventRecord, filename string) (string, error) {
	if filename == "" {
		filename = fmt.Sprintf("event_report_%s.csv", time.Now().Format("20060102_150405"))
	}
	filePath := filepath.Join(s.exportDir, filename)

	file, err := os.Create(filePath)
	if err != nil {
		logger.Error("创建 CSV 文件失败", zap.Error(err))
		return "", err
	}
	defer file.Close()

	// 写入 BOM(UTF-8 标识,Excel 需要)
	file.WriteString("\xEF\xBB\xBF")

	// 写入表头
	headers := []string{"事件ID", "时间", "级别", "来源", "计算机", "消息", "严重等级", "标签", "匹配规则"}
	file.WriteString(strings.Join(headers, ",") + "\n")

	// 写入数据
	for _, event := range events {
		row := []string{
			fmt.Sprintf("%d", event.EventID),
			event.TimeCreated.Format(time.RFC3339),
			event.Level,
			event.Provider,
			event.Computer,
			strings.ReplaceAll(event.Message, ",", ";"), // 替换逗号
			event.Severity,
			strings.Join(event.Tags, ";"),
			strings.Join(event.MatchedRules, ";"),
		}
		file.WriteString(strings.Join(row, ",") + "\n")
	}

	logger.Info("CSV 文件已导出", zap.String("path", filePath))
	return filePath, nil
}

// getExcelColumnName 获取 Excel 列名(0 -> A, 1 -> B, ..., 25 -> Z, 26 -> AA)
func getExcelColumnName(index int) string {
	result := ""
	for index >= 0 {
		result = string(rune('A'+index%26)) + result
		index = index/26 - 1
	}
	return result
}
