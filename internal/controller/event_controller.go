package controller

import (
	"windows-event-analyzer/internal/dto"
	"windows-event-analyzer/internal/model"
	"windows-event-analyzer/internal/service"
)

// EventController 事件控制器
type EventController struct {
	parseService  *service.ParseService
	filterService *service.FilterService
	treeService   *service.TreeService
	eventStore    *service.EventStore
}

// NewEventController 创建 EventController
func NewEventController(
	parseService *service.ParseService,
	filterService *service.FilterService,
	treeService *service.TreeService,
	eventStore *service.EventStore,
) *EventController {
	return &EventController{
		parseService:  parseService,
		filterService: filterService,
		treeService:   treeService,
		eventStore:    eventStore,
	}
}

// Query 查询事件:从事件缓存中按条件筛选、分页、排序,并返回统计信息
// 入参 req:查询条件(事件ID、时间范围、级别、关键字、严重等级、分页、排序等)
// 出参:事件列表、总数、统计信息
func (c *EventController) Query(req dto.EventQueryRequest) (dto.EventListResponse, error) {
	// 从缓存中获取全部已解析事件
	events := make([]model.EventRecord, 0)
	if c.eventStore != nil {
		events = c.eventStore.GetAllEvents()
	}

	// 筛选
	filteredEvents := c.filterService.FilterEvents(events, req)
	// 分页
	pageEvents, total := c.filterService.PaginateEvents(filteredEvents, req.Page, req.PageSize)
	// 排序
	sortedEvents := c.filterService.SortEvents(pageEvents, req.SortField, req.SortOrder)
	// 统计(基于全量事件,而非分页结果)
	stats := c.parseService.GetStatistics(events)

	return dto.EventListResponse{
		Events:     sortedEvents,
		Total:      total,
		Statistics: *stats,
	}, nil
}

// GetProcessTree 获取进程树:基于 4688 进程创建事件构建父子进程关系
// 出参:进程树、进程总数
func (c *EventController) GetProcessTree() (dto.ProcessTreeResponse, error) {
	// 从缓存中获取全部已解析事件
	events := make([]model.EventRecord, 0)
	if c.eventStore != nil {
		events = c.eventStore.GetAllEvents()
	}

	tree := c.treeService.BuildProcessTree(events)

	return dto.ProcessTreeResponse{
		Tree:       *tree,
		TotalCount: tree.TotalCount,
	}, nil
}
