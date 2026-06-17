package model

import "time"

// Report 分析报告
type Report struct {
	ID          string          `json:"id"`          // 报告ID
	Title       string          `json:"title"`       // 报告标题
	GeneratedAt time.Time       `json:"generatedAt"` // 生成时间
	Statistics  ReportStats     `json:"statistics"`  // 统计信息
	Events      []EventRecord   `json:"events"`      // 事件列表
	Summary     string          `json:"summary"`     // 摘要文本
	SourceFile  string          `json:"sourceFile"`  // 来源文件
}

// ReportStats 报告统计
type ReportStats struct {
	TotalEvents     int            `json:"totalEvents"`     // 总事件数
	HighRiskCount   int            `json:"highRiskCount"`   // 高危事件数
	MediumRiskCount int            `json:"mediumRiskCount"` // 中危事件数
	LowRiskCount    int            `json:"lowRiskCount"`    // 低危事件数
	ByEventID       map[int]int    `json:"byEventId"`       // 按事件ID统计
	ByLevel         map[string]int `json:"byLevel"`         // 按级别统计
	TimeRange       TimeRange      `json:"timeRange"`       // 时间范围
}

// FileInfo 文件信息
type FileInfo struct {
	ID         string    `json:"id"`         // 文件ID
	Name       string    `json:"name"`       // 文件名
	Path       string    `json:"path"`       // 文件路径
	Size       int64     `json:"size"`       // 文件大小(字节)
	UploadedAt time.Time `json:"uploadedAt"` // 上传时间
	EventCount int       `json:"eventCount"` // 事件数量
	IsParsed   bool      `json:"isParsed"`   // 是否已解析
}
