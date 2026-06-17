package controller

import (
	"fmt"
	"path/filepath"
	"windows-event-analyzer/internal/dto"
	"windows-event-analyzer/internal/model"
	"windows-event-analyzer/internal/service"
)

// ReportController 报告控制器
type ReportController struct {
	parseService   *service.ParseService
	summaryService *service.SummaryService
	exportService  *service.ExportService
	eventStore     *service.EventStore
}

// NewReportController 创建 ReportController
func NewReportController(
	parseService *service.ParseService,
	summaryService *service.SummaryService,
	exportService *service.ExportService,
	eventStore *service.EventStore,
) *ReportController {
	return &ReportController{
		parseService:   parseService,
		summaryService: summaryService,
		exportService:  exportService,
		eventStore:     eventStore,
	}
}

// getEvents 从事件缓存中获取全部已解析事件(空数据兜底返回空切片)
func (c *ReportController) getEvents() []model.EventRecord {
	events := make([]model.EventRecord, 0)
	if c.eventStore != nil {
		events = c.eventStore.GetAllEvents()
	}
	return events
}

// Summary 生成文本摘要
// 出参:摘要文本
func (c *ReportController) Summary() (dto.SummaryResponse, error) {
	events := c.getEvents()
	stats := c.parseService.GetStatistics(events)
	summary := c.summaryService.GenerateSummary(events, stats)
	return dto.SummaryResponse{Summary: summary}, nil
}

// Export 导出 Excel 报告:将缓存事件与统计写入 xlsx 文件(导出目录)
// 入参 req:导出条件(当前导出全部缓存事件)
// 出参:导出文件名与绝对路径,供前端通过 SaveFileDialog 另存
func (c *ReportController) Export(req dto.ExportRequest) (dto.ExportResult, error) {
	events := c.getEvents()
	stats := c.parseService.GetStatistics(events)

	// 导出到 Excel(空文件名由 service 自动生成带时间戳的名称)
	filePath, err := c.exportService.ExportToExcel(events, stats, "")
	if err != nil {
		return dto.ExportResult{}, fmt.Errorf("导出失败: %v", err)
	}

	return dto.ExportResult{
		Filename: filepath.Base(filePath),
		FilePath: filePath,
	}, nil
}

// Generate 生成完整分析报告
// 出参:报告对象(含统计、事件、摘要)
func (c *ReportController) Generate() (*model.Report, error) {
	events := c.getEvents()
	stats := c.parseService.GetStatistics(events)
	report := c.summaryService.GenerateReport(events, stats, "")
	return report, nil
}
