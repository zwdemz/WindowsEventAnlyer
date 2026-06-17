package model

import "time"

// EventRecord 事件记录实体
type EventRecord struct {
	ID            string                 `json:"id"`                      // 事件唯一标识
	EventID       int                    `json:"eventId"`                 // 事件ID
	TimeCreated   time.Time              `json:"timeCreated"`             // 创建时间
	Channel       string                 `json:"channel"`                 // 日志通道
	Level         string                 `json:"level"`                   // 事件级别
	Provider      string                 `json:"provider"`                // 提供程序
	Computer      string                 `json:"computer"`                // 计算机名
	Message       string                 `json:"message"`                 // 事件消息
	RawXML        string                 `json:"rawXml"`                  // 原始XML
	Data          map[string]interface{} `json:"data"`                    // 事件数据
	Tags          []string               `json:"tags"`                    // 标签列表
	MatchedRules  []string               `json:"matchedRules"`            // 匹配的规则名称
	Severity      string                 `json:"severity"`                // 严重等级
	SourceFile    string                 `json:"sourceFile"`              // 来源文件
}

// EventLevel 事件级别枚举
const (
	LevelInformation = "Information"
	LevelWarning     = "Warning"
	LevelError       = "Error"
	LevelCritical    = "Critical"
	LevelVerbose     = "Verbose"
)

// EventSeverity 事件严重等级枚举
const (
	SeverityLow      = "low"
	SeverityMedium   = "medium"
	SeverityHigh     = "high"
	SeverityCritical = "critical"
)

// EventStatistics 事件统计信息
type EventStatistics struct {
	TotalCount      int            `json:"totalCount"`      // 事件总数
	ByEventID       map[int]int    `json:"byEventId"`       // 按事件ID统计
	ByLevel         map[string]int `json:"byLevel"`         // 按级别统计
	BySeverity      map[string]int `json:"bySeverity"`      // 按严重等级统计
	ByHour          map[int]int    `json:"byHour"`          // 按小时统计
	TimeRange       TimeRange      `json:"timeRange"`       // 时间范围
	HighRiskEvents  []EventRecord  `json:"highRiskEvents"`  // 高危事件列表
}

// TimeRange 时间范围
type TimeRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}
