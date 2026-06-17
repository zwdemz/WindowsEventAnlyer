package service

import (
	"fmt"
	"regexp"
	"strings"
	"windows-event-analyzer/internal/dao"
	"windows-event-analyzer/internal/model"
	"windows-event-analyzer/pkg/logger"

	"go.uber.org/zap"
)

// AnalyzeService 分析服务
type AnalyzeService struct {
	ruleDao *dao.RuleDao
}

// NewAnalyzeService 创建 AnalyzeService
func NewAnalyzeService(ruleDao *dao.RuleDao) *AnalyzeService {
	return &AnalyzeService{
		ruleDao: ruleDao,
	}
}

// AnalyzeEvents 分析事件列表
func (s *AnalyzeService) AnalyzeEvents(events []model.EventRecord) []model.EventRecord {
	rules := s.ruleDao.GetEnabledRules()

	if len(rules) == 0 {
		logger.Warn("没有启用的规则")
		return events
	}

	logger.Info("开始规则分析", zap.Int("ruleCount", len(rules)), zap.Int("eventCount", len(events)))

	result := make([]model.EventRecord, len(events))
	for i, event := range events {
		result[i] = s.analyzeEvent(event, rules)
	}

	return result
}

// analyzeEvent 分析单个事件
func (s *AnalyzeService) analyzeEvent(event model.EventRecord, rules []model.Rule) model.EventRecord {
	matchedRules := make([]string, 0)
	tags := make([]string, 0)
	maxSeverity := event.Severity

	for _, rule := range rules {
		if s.matchRule(event, rule) {
			matchedRules = append(matchedRules, rule.Name)
			tags = append(tags, rule.Tags...)

			// 更新最高严重等级
			if s.getSeverityLevel(rule.Severity) > s.getSeverityLevel(maxSeverity) {
				maxSeverity = rule.Severity
			}
		}
	}

	// 去重标签
	tags = s.uniqueStrings(tags)

	event.MatchedRules = matchedRules
	event.Tags = append(event.Tags, tags...)
	event.Severity = maxSeverity

	return event
}

// matchRule 匹配规则
func (s *AnalyzeService) matchRule(event model.EventRecord, rule model.Rule) bool {
	// 检查事件ID
	eventIDMatched := false
	for _, id := range rule.EventIDs {
		if event.EventID == id {
			eventIDMatched = true
			break
		}
	}

	if !eventIDMatched {
		return false
	}

	// 如果没有条件,仅匹配事件ID
	if len(rule.Conditions) == 0 {
		return true
	}

	// 检查所有条件
	for _, condition := range rule.Conditions {
		if !s.matchCondition(event, condition) {
			return false
		}
	}

	return true
}

// matchCondition 匹配条件
func (s *AnalyzeService) matchCondition(event model.EventRecord, condition model.Condition) bool {
	// 获取字段值
	fieldValue := s.getFieldValue(event, condition.Field)
	if fieldValue == "" {
		return false
	}

	switch condition.Operator {
	case model.OpEquals:
		return fieldValue == condition.Value

	case model.OpContains:
		return strings.Contains(fieldValue, condition.Value)

	case model.OpRegex:
		if condition.Regex == "" {
			condition.Regex = condition.Value
		}
		matched, err := regexp.MatchString(condition.Regex, fieldValue)
		if err != nil {
			logger.Warn("正则表达式匹配失败", zap.Error(err))
			return false
		}
		return matched

	case model.OpGreaterThan:
		return fieldValue > condition.Value

	case model.OpLessThan:
		return fieldValue < condition.Value

	default:
		return false
	}
}

// getFieldValue 获取字段值
func (s *AnalyzeService) getFieldValue(event model.EventRecord, field string) string {
	// 内置字段
	switch field {
	case "EventID":
		return fmt.Sprintf("%d", event.EventID)
	case "Channel":
		return event.Channel
	case "Level":
		return event.Level
	case "Provider":
		return event.Provider
	case "Computer":
		return event.Computer
	case "Message":
		return event.Message
	}

	// 从 Data 中获取
	if value, ok := event.Data[field]; ok {
		return s.toString(value)
	}

	return ""
}

// toString 转换为字符串
func (s *AnalyzeService) toString(value interface{}) string {
	if value == nil {
		return ""
	}

	switch v := value.(type) {
	case string:
		return v
	case float64:
		return fmt.Sprintf("%v", v)
	case int:
		return fmt.Sprintf("%d", v)
	case bool:
		return fmt.Sprintf("%v", v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

// getSeverityLevel 获取严重等级数值
func (s *AnalyzeService) getSeverityLevel(severity string) int {
	switch severity {
	case model.SeverityLow:
		return 1
	case model.SeverityMedium:
		return 2
	case model.SeverityHigh:
		return 3
	case model.SeverityCritical:
		return 4
	default:
		return 0
	}
}

// uniqueStrings 字符串数组去重
func (s *AnalyzeService) uniqueStrings(strs []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0)

	for _, str := range strs {
		if !seen[str] {
			seen[str] = true
			result = append(result, str)
		}
	}

	return result
}

// ReloadRules 重新加载规则
func (s *AnalyzeService) ReloadRules() error {
	return s.ruleDao.LoadRules()
}
