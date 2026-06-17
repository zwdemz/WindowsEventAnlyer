package model

import "time"

// ProcessNode 进程树节点
type ProcessNode struct {
	ProcessID       int            `json:"processId"`       // 进程ID
	ParentProcessID int            `json:"parentProcessId"` // 父进程ID
	ProcessName     string         `json:"processName"`     // 进程名称
	CommandLine     string         `json:"commandLine"`     // 命令行参数
	TimeCreated     time.Time      `json:"timeCreated"`     // 创建时间
	User            string         `json:"user"`            // 执行用户
	Children        []*ProcessNode `json:"children"`        // 子进程列表
	EventID         int            `json:"eventId"`         // 关联的事件ID
}

// ProcessTree 进程树
type ProcessTree struct {
	Roots      []*ProcessNode `json:"roots"`      // 根进程列表
	TotalCount int            `json:"totalCount"` // 进程总数
}
