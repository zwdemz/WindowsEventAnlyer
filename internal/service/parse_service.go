package service

import (
	"time"
	"windows-event-analyzer/internal/dao"
	"windows-event-analyzer/internal/model"
	"windows-event-analyzer/pkg/logger"

	"go.uber.org/zap"
)

// ParseService 解析服务
type ParseService struct {
	evtxDao       *dao.EvtxDao
	analyzeService *AnalyzeService
}

// NewParseService 创建 ParseService
func NewParseService(evtxDao *dao.EvtxDao, analyzeService *AnalyzeService) *ParseService {
	return &ParseService{
		evtxDao:       evtxDao,
		analyzeService: analyzeService,
	}
}

// ParseFile 解析 evtx 文件
func (s *ParseService) ParseFile(filePath string) (*ParseResult, error) {
	startTime := time.Now()

	logger.Info("开始解析文件", zap.String("path", filePath))

	// 解析 evtx 文件
	events, err := s.evtxDao.ParseEvtxFile(filePath)
	if err != nil {
		logger.Error("解析文件失败", zap.Error(err))
		return nil, err
	}

	// 应用规则分析
	if s.analyzeService != nil {
		events = s.analyzeService.AnalyzeEvents(events)
	}

	duration := time.Since(startTime).Milliseconds()

	logger.Info("文件解析完成",
		zap.String("path", filePath),
		zap.Int("eventCount", len(events)),
		zap.Int64("duration", duration))

	return &ParseResult{
		Events:     events,
		EventCount: len(events),
		Duration:   duration,
	}, nil
}

// ParseResult 解析结果
type ParseResult struct {
	Events     []model.EventRecord `json:"events"`
	EventCount int                 `json:"eventCount"`
	Duration   int64               `json:"duration"`
}

// GetStatistics 获取统计信息
func (s *ParseService) GetStatistics(events []model.EventRecord) *model.EventStatistics {
	stats := &model.EventStatistics{
		TotalCount:     len(events),
		ByEventID:      make(map[int]int),
		ByLevel:        make(map[string]int),
		BySeverity:     make(map[string]int),
		ByHour:         make(map[int]int),
		HighRiskEvents: make([]model.EventRecord, 0),
	}

	if len(events) == 0 {
		return stats
	}

	// 初始化时间范围
	stats.TimeRange.Start = events[0].TimeCreated
	stats.TimeRange.End = events[0].TimeCreated

	for _, event := range events {
		// 按事件ID统计
		stats.ByEventID[event.EventID]++

		// 按级别统计
		stats.ByLevel[event.Level]++

		// 按严重等级统计
		stats.BySeverity[event.Severity]++

		// 按小时统计
		stats.ByHour[event.TimeCreated.Hour()]++

		// 更新时间范围
		if event.TimeCreated.Before(stats.TimeRange.Start) {
			stats.TimeRange.Start = event.TimeCreated
		}
		if event.TimeCreated.After(stats.TimeRange.End) {
			stats.TimeRange.End = event.TimeCreated
		}

		// 收集高危事件
		if event.Severity == model.SeverityHigh || event.Severity == model.SeverityCritical {
			stats.HighRiskEvents = append(stats.HighRiskEvents, event)
		}
	}

	return stats
}
