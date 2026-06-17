package dto

import (
	"windows-event-analyzer/internal/model"
)

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`    // 状态码
	Message string      `json:"message"` // 消息
	Data    interface{} `json:"data"`    // 数据
}

// PageResponse 分页响应结构
type PageResponse struct {
	List     interface{} `json:"list"`     // 数据列表
	Total    int         `json:"total"`    // 总数
	Page     int         `json:"page"`     // 当前页
	PageSize int         `json:"pageSize"` // 每页大小
}

// ParseFileResponse 解析文件响应
type ParseFileResponse struct {
	FileID     string `json:"fileId"`     // 文件ID
	EventCount int    `json:"eventCount"` // 事件数量
	Duration   int64  `json:"duration"`   // 解析耗时(毫秒)
}

// EventListResponse 事件列表响应
type EventListResponse struct {
	Events     []model.EventRecord `json:"events"`     // 事件列表
	Total      int                 `json:"total"`      // 总数
	Statistics model.EventStatistics `json:"statistics"` // 统计信息
}

// RuleListResponse 规则列表响应
type RuleListResponse struct {
	Rules []model.Rule `json:"rules"` // 规则列表
}

// ProcessTreeResponse 进程树响应
type ProcessTreeResponse struct {
	Tree       model.ProcessTree `json:"tree"`       // 进程树
	TotalCount int               `json:"totalCount"` // 进程总数
}

// ReportResponse 报告响应
type ReportResponse struct {
	Report    model.Report `json:"report"`    // 报告详情
	ExportURL string       `json:"exportUrl"` // 导出URL(如果有)
}

// FileListResponse 文件列表响应
type FileListResponse struct {
	Files []model.FileInfo `json:"files"` // 文件列表
}

// SummaryResponse 摘要响应
type SummaryResponse struct {
	Summary string `json:"summary"` // 摘要文本
}

// ExportResult 导出结果
type ExportResult struct {
	Filename string `json:"filename"` // 文件名
	FilePath string `json:"filePath"` // 文件绝对路径
}

// SuccessResponse 成功响应
func SuccessResponse(data interface{}) Response {
	return Response{
		Code:    200,
		Message: "success",
		Data:    data,
	}
}

// ErrorResponse 错误响应
func ErrorResponse(code int, message string) Response {
	return Response{
		Code:    code,
		Message: message,
		Data:    nil,
	}
}
