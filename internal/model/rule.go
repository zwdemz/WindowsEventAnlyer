package model

// Rule 规则实体
type Rule struct {
	ID          string      `yaml:"id" json:"id"`                   // 规则ID
	Name        string      `yaml:"name" json:"name"`               // 规则名称
	Description string      `yaml:"description" json:"description"` // 规则描述
	EventIDs    []int       `yaml:"event_ids" json:"eventIds"`      // 匹配的事件ID列表
	Conditions  []Condition `yaml:"conditions" json:"conditions"`   // 匹配条件
	Severity    string      `yaml:"severity" json:"severity"`       // 严重等级
	Tags        []string    `yaml:"tags" json:"tags"`               // 标签列表
	Enabled     bool        `yaml:"enabled" json:"enabled"`         // 是否启用
	IsBuiltin   bool        `yaml:"-" json:"isBuiltin"`             // 是否内置规则
}

// Condition 匹配条件
type Condition struct {
	Field    string `yaml:"field" json:"field"`         // 字段名
	Operator string `yaml:"operator" json:"operator"`   // 操作符
	Value    string `yaml:"value" json:"value"`         // 匹配值
	Regex    string `yaml:"regex,omitempty" json:"regex,omitempty"` // 正则表达式
}

// 操作符枚举
const (
	OpEquals    = "equals"
	OpContains  = "contains"
	OpRegex     = "regex"
	OpGreaterThan = "greater_than"
	OpLessThan    = "less_than"
)

// 严重等级枚举
const (
	RuleSeverityLow      = "low"
	RuleSeverityMedium   = "medium"
	RuleSeverityHigh     = "high"
	RuleSeverityCritical = "critical"
)

// RuleCollection 规则集合
type RuleCollection struct {
	Rules []Rule `yaml:"rules" json:"rules"`
}
