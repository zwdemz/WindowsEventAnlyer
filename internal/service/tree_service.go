package service

import (
	"sort"
	"strconv"
	"windows-event-analyzer/internal/model"
)

// TreeService 进程树服务
type TreeService struct{}

// NewTreeService 创建 TreeService
func NewTreeService() *TreeService {
	return &TreeService{}
}

// BuildProcessTree 构建进程树
func (s *TreeService) BuildProcessTree(events []model.EventRecord) *model.ProcessTree {
	// 提取进程创建事件(EventID 4688)
	processEvents := make([]model.EventRecord, 0)
	for _, event := range events {
		if event.EventID == 4688 {
			processEvents = append(processEvents, event)
		}
	}

	// 构建进程节点映射
	nodeMap := make(map[int]*model.ProcessNode)
	for _, event := range processEvents {
		node := s.createProcessNode(event)
		nodeMap[node.ProcessID] = node
	}

	// 构建父子关系
	roots := make([]*model.ProcessNode, 0)
	for _, node := range nodeMap {
		parent, exists := nodeMap[node.ParentProcessID]
		if !exists || node.ParentProcessID == 0 {
			// 根进程
			roots = append(roots, node)
		} else {
			// 添加到父进程的 children
			parent.Children = append(parent.Children, node)
		}
	}

	// 排序根进程
	sort.Slice(roots, func(i, j int) bool {
		return roots[i].TimeCreated.Before(roots[j].TimeCreated)
	})

	// 递归排序子进程
	for _, root := range roots {
		s.sortChildren(root)
	}

	return &model.ProcessTree{
		Roots:      roots,
		TotalCount: len(processEvents),
	}
}

// createProcessNode 创建进程节点
func (s *TreeService) createProcessNode(event model.EventRecord) *model.ProcessNode {
	processID := s.getIntFromData(event.Data, "ProcessId")
	parentProcessID := s.getIntFromData(event.Data, "ParentProcessId")
	processName := s.getStringFromData(event.Data, "ProcessName")
	commandLine := s.getStringFromData(event.Data, "CommandLine")
	user := s.getStringFromData(event.Data, "SubjectUserName")

	return &model.ProcessNode{
		ProcessID:       processID,
		ParentProcessID: parentProcessID,
		ProcessName:     processName,
		CommandLine:     commandLine,
		TimeCreated:     event.TimeCreated,
		User:            user,
		Children:        make([]*model.ProcessNode, 0),
		EventID:         event.EventID,
	}
}

// sortChildren 递归排序子进程
func (s *TreeService) sortChildren(node *model.ProcessNode) {
	if len(node.Children) == 0 {
		return
	}

	sort.Slice(node.Children, func(i, j int) bool {
		return node.Children[i].TimeCreated.Before(node.Children[j].TimeCreated)
	})

	for _, child := range node.Children {
		s.sortChildren(child)
	}
}

// getIntFromData 从 Data 中获取整数值
func (s *TreeService) getIntFromData(data map[string]interface{}, key string) int {
	if value, ok := data[key]; ok {
		switch v := value.(type) {
		case float64:
			return int(v)
		case int:
			return v
		case string:
			// 尝试解析字符串
			if intVal, err := strconv.Atoi(v); err == nil {
				return intVal
			}
			return 0
		}
	}
	return 0
}

// getStringFromData 从 Data 中获取字符串值
func (s *TreeService) getStringFromData(data map[string]interface{}, key string) string {
	if value, ok := data[key]; ok {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return ""
}
