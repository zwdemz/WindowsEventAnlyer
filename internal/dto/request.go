package dto

import "time"

// ParseFileRequest 解析文件请求
type ParseFileRequest struct {
	FilePath string `json:"filePath" binding:"required"` // 文件路径
}

// EventQueryRequest 事件查询请求
type EventQueryRequest struct {
	EventIDs    []int     `json:"eventIds"`    // 事件ID列表
	StartTime   time.Time `json:"startTime"`   // 开始时间
	EndTime     time.Time `json:"endTime"`     // 结束时间
	Channels    []string  `json:"channels"`    // 日志通道列表
	Levels      []string  `json:"levels"`      // 级别列表
	Providers   []string  `json:"providers"`   // 提供程序列表
	Keywords    string    `json:"keywords"`    // 关键字(支持正则)
	Tags        []string  `json:"tags"`        // 标签列表
	Severities  []string  `json:"severities"`  // 严重等级列表
	Page        int       `json:"page"`        // 页码
	PageSize    int       `json:"pageSize"`    // 每页大小
	SortField   string    `json:"sortField"`   // 排序字段
	SortOrder   string    `json:"sortOrder"`   // 排序方向(asc/desc)
}

// CreateRuleRequest 创建规则请求
type CreateRuleRequest struct {
	Name        string      `json:"name" binding:"required"`        // 规则名称
	Description string      `json:"description"`                    // 规则描述
	EventIDs    []int       `json:"eventIds" binding:"required"`    // 事件ID列表
	Conditions  []Condition `json:"conditions"`                     // 匹配条件
	Severity    string      `json:"severity" binding:"required"`    // 严重等级
	Tags        []string    `json:"tags"`                           // 标签列表
	Enabled     bool        `json:"enabled"`                        // 是否启用
}

// UpdateRuleRequest 更新规则请求
type UpdateRuleRequest struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	EventIDs    []int       `json:"eventIds"`
	Conditions  []Condition `json:"conditions"`
	Severity    string      `json:"severity"`
	Tags        []string    `json:"tags"`
	Enabled     *bool       `json:"enabled"`
}

// Condition 匹配条件
type Condition struct {
	Field    string `json:"field"`    // 字段名
	Operator string `json:"operator"` // 操作符
	Value    string `json:"value"`    // 匹配值
	Regex    string `json:"regex"`    // 正则表达式
}

// ExportRequest 导出请求
type ExportRequest struct {
	EventIDs   []int     `json:"eventIds"`   // 事件ID列表
	StartTime  time.Time `json:"startTime"`  // 开始时间
	EndTime    time.Time `json:"endTime"`    // 结束时间
	Severities []string  `json:"severities"` // 严重等级列表
	Format     string    `json:"format"`     // 导出格式(xlsx)
}
