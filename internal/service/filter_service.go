package service

import (
	"regexp"
	"sort"
	"strings"
	"windows-event-analyzer/internal/dto"
	"windows-event-analyzer/internal/model"
)

// FilterService 筛选服务
type FilterService struct{}

// NewFilterService 创建 FilterService
func NewFilterService() *FilterService {
	return &FilterService{}
}

// FilterEvents 筛选事件
func (s *FilterService) FilterEvents(events []model.EventRecord, query dto.EventQueryRequest) []model.EventRecord {
	result := make([]model.EventRecord, 0)

	for _, event := range events {
		if s.matchEvent(event, query) {
			result = append(result, event)
		}
	}

	return result
}

// matchEvent 匹配事件
func (s *FilterService) matchEvent(event model.EventRecord, query dto.EventQueryRequest) bool {
	// 事件ID筛选
	if len(query.EventIDs) > 0 {
		matched := false
		for _, id := range query.EventIDs {
			if event.EventID == id {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// 时间范围筛选
	if !query.StartTime.IsZero() && event.TimeCreated.Before(query.StartTime) {
		return false
	}
	if !query.EndTime.IsZero() && event.TimeCreated.After(query.EndTime) {
		return false
	}

	// 通道筛选
	if len(query.Channels) > 0 {
		matched := false
		for _, channel := range query.Channels {
			if event.Channel == channel {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// 级别筛选
	if len(query.Levels) > 0 {
		matched := false
		for _, level := range query.Levels {
			if event.Level == level {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// 提供程序筛选
	if len(query.Providers) > 0 {
		matched := false
		for _, provider := range query.Providers {
			if event.Provider == provider {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// 严重等级筛选
	if len(query.Severities) > 0 {
		matched := false
		for _, severity := range query.Severities {
			if event.Severity == severity {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// 标签筛选
	if len(query.Tags) > 0 {
		matched := false
		for _, tag := range query.Tags {
			for _, eventTag := range event.Tags {
				if eventTag == tag {
					matched = true
					break
				}
			}
			if matched {
				break
			}
		}
		if !matched {
			return false
		}
	}

	// 关键字筛选(支持正则)
	if query.Keywords != "" {
		if !s.matchKeyword(event, query.Keywords) {
			return false
		}
	}

	return true
}

// matchKeyword 匹配关键字
func (s *FilterService) matchKeyword(event model.EventRecord, keyword string) bool {
	// 限制关键字长度,防止恶意正则
	if len(keyword) > 1000 {
		return false
	}

	// 尝试正则匹配(Go 的 RE2 保证线性时间,不会 ReDoS)
	matched, err := regexp.MatchString(keyword, event.Message)
	if err != nil {
		// 正则表达式无效,回退到普通字符串匹配
		return strings.Contains(strings.ToLower(event.Message), strings.ToLower(keyword))
	}

	if matched {
		return true
	}

	// 普通字符串匹配
	return strings.Contains(strings.ToLower(event.Message), strings.ToLower(keyword))
}

// PaginateEvents 分页事件
func (s *FilterService) PaginateEvents(events []model.EventRecord, page, pageSize int) ([]model.EventRecord, int) {
	total := len(events)

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	start := (page - 1) * pageSize
	end := start + pageSize

	if start >= total {
		return []model.EventRecord{}, total
	}
	if end > total {
		end = total
	}

	return events[start:end], total
}

// SortEvents 排序事件
func (s *FilterService) SortEvents(events []model.EventRecord, sortField, sortOrder string) []model.EventRecord {
	if len(events) == 0 {
		return events
	}

	if sortField == "" {
		sortField = "timeCreated"
	}

	// 创建副本以避免修改原数组
	sorted := make([]model.EventRecord, len(events))
	copy(sorted, events)

	// 根据字段排序
	sort.Slice(sorted, func(i, j int) bool {
		var less bool
		switch sortField {
		case "timeCreated":
			less = sorted[i].TimeCreated.Before(sorted[j].TimeCreated)
		case "eventId":
			less = sorted[i].EventID < sorted[j].EventID
		case "level":
			less = sorted[i].Level < sorted[j].Level
		case "severity":
			less = sorted[i].Severity < sorted[j].Severity
		case "provider":
			less = sorted[i].Provider < sorted[j].Provider
		case "computer":
			less = sorted[i].Computer < sorted[j].Computer
		default:
			less = sorted[i].TimeCreated.Before(sorted[j].TimeCreated)
		}

		// 降序则反转
		if sortOrder == "desc" {
			return !less
		}
		return less
	})

	return sorted
}
