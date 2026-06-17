package controller

import (
	"fmt"
	"windows-event-analyzer/internal/dao"
	"windows-event-analyzer/internal/dto"
	"windows-event-analyzer/internal/model"
	"windows-event-analyzer/internal/service"
)

// RuleController 规则控制器
type RuleController struct {
	ruleDao        *dao.RuleDao
	analyzeService *service.AnalyzeService
}

// NewRuleController 创建 RuleController
func NewRuleController(ruleDao *dao.RuleDao, analyzeService *service.AnalyzeService) *RuleController {
	return &RuleController{
		ruleDao:        ruleDao,
		analyzeService: analyzeService,
	}
}

// List 列出全部规则(内置 + 自定义)
func (c *RuleController) List() (dto.RuleListResponse, error) {
	rules := c.ruleDao.GetAllRules()
	return dto.RuleListResponse{Rules: rules}, nil
}

// Create 创建自定义规则
// 入参 req:规则内容(名称、描述、事件ID、条件、严重等级、标签、启用状态)
// 出参:创建后的规则
func (c *RuleController) Create(req dto.CreateRuleRequest) (model.Rule, error) {
	// 边界校验:名称、事件ID、严重等级必填
	if req.Name == "" {
		return model.Rule{}, fmt.Errorf("规则名称不能为空")
	}
	if len(req.EventIDs) == 0 {
		return model.Rule{}, fmt.Errorf("事件ID不能为空")
	}
	if req.Severity == "" {
		return model.Rule{}, fmt.Errorf("严重等级不能为空")
	}

	// 组装规则(简化:使用名称作为ID,标记为非内置)
	rule := model.Rule{
		ID:          req.Name,
		Name:        req.Name,
		Description: req.Description,
		EventIDs:    req.EventIDs,
		Conditions:  c.convertConditions(req.Conditions),
		Severity:    req.Severity,
		Tags:        req.Tags,
		Enabled:     req.Enabled,
		IsBuiltin:   false,
	}

	if err := c.ruleDao.AddRule(rule); err != nil {
		return model.Rule{}, fmt.Errorf("创建规则失败: %v", err)
	}
	return rule, nil
}

// Update 更新规则(仅自定义规则可更新,内置规则由 dao 层拒绝)
// 入参 id:规则ID;req:待更新字段
// 出参:更新后的规则
func (c *RuleController) Update(id string, req dto.UpdateRuleRequest) (model.Rule, error) {
	// 参数非空校验
	if id == "" {
		return model.Rule{}, fmt.Errorf("规则ID不能为空")
	}

	rule, err := c.ruleDao.GetRuleByID(id)
	if err != nil || rule == nil {
		return model.Rule{}, fmt.Errorf("规则不存在")
	}

	// 部分更新:仅更新非零值字段
	if req.Name != "" {
		rule.Name = req.Name
	}
	if req.Description != "" {
		rule.Description = req.Description
	}
	if len(req.EventIDs) > 0 {
		rule.EventIDs = req.EventIDs
	}
	if len(req.Conditions) > 0 {
		rule.Conditions = c.convertConditions(req.Conditions)
	}
	if req.Severity != "" {
		rule.Severity = req.Severity
	}
	if len(req.Tags) > 0 {
		rule.Tags = req.Tags
	}
	if req.Enabled != nil {
		rule.Enabled = *req.Enabled
	}

	if err := c.ruleDao.UpdateRule(*rule); err != nil {
		return model.Rule{}, fmt.Errorf("更新规则失败: %v", err)
	}
	return *rule, nil
}

// Delete 删除规则(仅自定义规则可删除)
// 入参 id:规则ID
func (c *RuleController) Delete(id string) error {
	// 参数非空校验
	if id == "" {
		return fmt.Errorf("规则ID不能为空")
	}

	if err := c.ruleDao.DeleteRule(id); err != nil {
		return fmt.Errorf("删除规则失败: %v", err)
	}
	return nil
}

// Reload 重新加载规则文件(内置 + 自定义目录)
func (c *RuleController) Reload() error {
	if err := c.analyzeService.ReloadRules(); err != nil {
		return fmt.Errorf("重新加载规则失败: %v", err)
	}
	return nil
}

// convertConditions 将 DTO 条件转换为模型条件
func (c *RuleController) convertConditions(dtoConditions []dto.Condition) []model.Condition {
	conditions := make([]model.Condition, len(dtoConditions))
	for i, dc := range dtoConditions {
		conditions[i] = model.Condition{
			Field:    dc.Field,
			Operator: dc.Operator,
			Value:    dc.Value,
			Regex:    dc.Regex,
		}
	}
	return conditions
}
