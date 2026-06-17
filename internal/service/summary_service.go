package service

import (
	"fmt"
	"sort"
	"time"
	"windows-event-analyzer/internal/model"
)

// SummaryService 摘要服务
type SummaryService struct{}

// NewSummaryService 创建 SummaryService
func NewSummaryService() *SummaryService {
	return &SummaryService{}
}

// GenerateSummary 生成摘要
func (s *SummaryService) GenerateSummary(events []model.EventRecord, stats *model.EventStatistics) string {
	if len(events) == 0 {
		return "没有事件数据"
	}

	summary := ""
	summary += fmt.Sprintf("=== Windows Event 日志分析报告 ===\n\n")
	summary += fmt.Sprintf("分析时间: %s\n", time.Now().Format(time.RFC3339))
	summary += fmt.Sprintf("时间范围: %s ~ %s\n\n",
		stats.TimeRange.Start.Format(time.RFC3339),
		stats.TimeRange.End.Format(time.RFC3339))

	// 总体统计
	summary += fmt.Sprintf("【总体统计】\n")
	summary += fmt.Sprintf("事件总数: %d\n", stats.TotalCount)
	summary += fmt.Sprintf("高危事件: %d\n", len(stats.HighRiskEvents))
	summary += fmt.Sprintf("严重等级分布: 低危 %d, 中危 %d, 高危 %d, 严重 %d\n\n",
		stats.BySeverity[model.SeverityLow],
		stats.BySeverity[model.SeverityMedium],
		stats.BySeverity[model.SeverityHigh],
		stats.BySeverity[model.SeverityCritical])

	// 按事件ID统计(Top 10)
	summary += fmt.Sprintf("【事件ID分布 Top 10】\n")
	eventIDCounts := make([]struct {
		ID    int
		Count int
	}, 0)
	for id, count := range stats.ByEventID {
		eventIDCounts = append(eventIDCounts, struct {
			ID    int
			Count int
		}{id, count})
	}
	sort.Slice(eventIDCounts, func(i, j int) bool {
		return eventIDCounts[i].Count > eventIDCounts[j].Count
	})
	for i := 0; i < 10 && i < len(eventIDCounts); i++ {
		summary += fmt.Sprintf("  EventID %d: %d 次\n", eventIDCounts[i].ID, eventIDCounts[i].Count)
	}
	summary += "\n"

	// 按级别统计
	summary += fmt.Sprintf("【事件级别分布】\n")
	for level, count := range stats.ByLevel {
		summary += fmt.Sprintf("  %s: %d\n", level, count)
	}
	summary += "\n"

	// 高危事件列表
	if len(stats.HighRiskEvents) > 0 {
		summary += fmt.Sprintf("【高危事件列表】(共 %d 个)\n", len(stats.HighRiskEvents))
		for i := 0; i < 5 && i < len(stats.HighRiskEvents); i++ {
			event := stats.HighRiskEvents[i]
			summary += fmt.Sprintf("  [%s] EventID %d - %s\n",
				event.Severity,
				event.EventID,
				event.Message)
			if len(event.MatchedRules) > 0 {
				summary += fmt.Sprintf("    匹配规则: %v\n", event.MatchedRules)
			}
			if len(event.Tags) > 0 {
				summary += fmt.Sprintf("    标签: %v\n", event.Tags)
			}
		}
		if len(stats.HighRiskEvents) > 5 {
			summary += fmt.Sprintf("  ... 还有 %d 个高危事件\n", len(stats.HighRiskEvents)-5)
		}
	}

	return summary
}

// GenerateReport 生成完整报告
func (s *SummaryService) GenerateReport(events []model.EventRecord, stats *model.EventStatistics, sourceFile string) *model.Report {
	summary := s.GenerateSummary(events, stats)

	return &model.Report{
		ID:          fmt.Sprintf("report_%d", time.Now().UnixNano()),
		Title:       "Windows Event 日志分析报告",
		GeneratedAt: time.Now(),
		Statistics: model.ReportStats{
			TotalEvents:     stats.TotalCount,
			HighRiskCount:   len(stats.HighRiskEvents),
			MediumRiskCount: stats.BySeverity[model.SeverityMedium],
			LowRiskCount:    stats.BySeverity[model.SeverityLow],
			ByEventID:       stats.ByEventID,
			ByLevel:         stats.ByLevel,
			TimeRange:       stats.TimeRange,
		},
		Events:     events,
		Summary:    summary,
		SourceFile: sourceFile,
	}
}
