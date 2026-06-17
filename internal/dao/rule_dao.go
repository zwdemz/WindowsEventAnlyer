package dao

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"windows-event-analyzer/internal/model"
	"windows-event-analyzer/pkg/logger"

	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

// RuleDao 规则数据访问对象
type RuleDao struct {
	builtinDir string
	customDir  string
	rules      []model.Rule
	mu         sync.RWMutex
}

// NewRuleDao 创建 RuleDao
func NewRuleDao(builtinDir, customDir string) *RuleDao {
	// 确保规则目录存在
	os.MkdirAll(builtinDir, 0755)
	os.MkdirAll(customDir, 0755)

	dao := &RuleDao{
		builtinDir: builtinDir,
		customDir:  customDir,
		rules:      make([]model.Rule, 0),
	}

	// 加载规则
	dao.LoadRules()

	return dao
}

// LoadRules 加载所有规则
func (d *RuleDao) LoadRules() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.rules = make([]model.Rule, 0)

	// 加载内置规则
	builtinRules, err := d.loadRulesFromDir(d.builtinDir, true)
	if err != nil {
		logger.Warn("加载内置规则失败", zap.Error(err))
	} else {
		d.rules = append(d.rules, builtinRules...)
	}

	// 加载自定义规则
	customRules, err := d.loadRulesFromDir(d.customDir, false)
	if err != nil {
		logger.Warn("加载自定义规则失败", zap.Error(err))
	} else {
		d.rules = append(d.rules, customRules...)
	}

	logger.Info("规则加载完成", zap.Int("builtinCount", len(builtinRules)), zap.Int("customCount", len(customRules)))
	return nil
}

// loadRulesFromDir 从目录加载规则
func (d *RuleDao) loadRulesFromDir(dir string, isBuiltin bool) ([]model.Rule, error) {
	rules := make([]model.Rule, 0)

	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".yaml" {
			continue
		}

		filePath := filepath.Join(dir, file.Name())
		fileRules, err := d.loadRulesFromFile(filePath, isBuiltin)
		if err != nil {
			logger.Warn("加载规则文件失败", zap.String("file", filePath), zap.Error(err))
			continue
		}

		rules = append(rules, fileRules...)
	}

	return rules, nil
}

// loadRulesFromFile 从文件加载规则
func (d *RuleDao) loadRulesFromFile(filePath string, isBuiltin bool) ([]model.Rule, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var collection model.RuleCollection
	if err := yaml.Unmarshal(data, &collection); err != nil {
		return nil, err
	}

	// 设置内置标记
	for i := range collection.Rules {
		collection.Rules[i].IsBuiltin = isBuiltin
		if collection.Rules[i].ID == "" {
			collection.Rules[i].ID = fmt.Sprintf("%s_%d", filepath.Base(filePath), i)
		}
	}

	return collection.Rules, nil
}

// GetAllRules 获取所有规则
func (d *RuleDao) GetAllRules() []model.Rule {
	d.mu.RLock()
	defer d.mu.RUnlock()

	result := make([]model.Rule, len(d.rules))
	copy(result, d.rules)
	return result
}

// GetEnabledRules 获取启用的规则
func (d *RuleDao) GetEnabledRules() []model.Rule {
	d.mu.RLock()
	defer d.mu.RUnlock()

	result := make([]model.Rule, 0)
	for _, rule := range d.rules {
		if rule.Enabled {
			result = append(result, rule)
		}
	}
	return result
}

// GetRuleByID 根据ID获取规则
func (d *RuleDao) GetRuleByID(id string) (*model.Rule, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	for _, rule := range d.rules {
		if rule.ID == id {
			return &rule, nil
		}
	}
	return nil, nil
}

// AddRule 添加规则
func (d *RuleDao) AddRule(rule model.Rule) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	// 保存到自定义规则文件
	filePath := filepath.Join(d.customDir, rule.ID+".yaml")
	collection := model.RuleCollection{Rules: []model.Rule{rule}}

	data, err := yaml.Marshal(&collection)
	if err != nil {
		return err
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return err
	}

	// 添加到内存
	rule.IsBuiltin = false
	d.rules = append(d.rules, rule)

	logger.Info("规则已添加", zap.String("id", rule.ID), zap.String("name", rule.Name))
	return nil
}

// UpdateRule 更新规则
func (d *RuleDao) UpdateRule(rule model.Rule) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	// 查找并更新
	for i, r := range d.rules {
		if r.ID == rule.ID {
			if r.IsBuiltin {
				logger.Warn("不能修改内置规则", zap.String("id", rule.ID))
				return fmt.Errorf("不能修改内置规则: %s", rule.ID)
			}

			d.rules[i] = rule

			// 保存到文件
			filePath := filepath.Join(d.customDir, rule.ID+".yaml")
			collection := model.RuleCollection{Rules: []model.Rule{rule}}

			data, err := yaml.Marshal(&collection)
			if err != nil {
				return err
			}

			if err := os.WriteFile(filePath, data, 0644); err != nil {
				return err
			}

			logger.Info("规则已更新", zap.String("id", rule.ID))
			break
		}
	}

	return nil
}

// DeleteRule 删除规则
func (d *RuleDao) DeleteRule(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	// 查找并删除
	for i, rule := range d.rules {
		if rule.ID == id {
			if rule.IsBuiltin {
				logger.Warn("不能删除内置规则", zap.String("id", id))
				return fmt.Errorf("不能删除内置规则: %s", id)
			}

			// 从内存删除
			d.rules = append(d.rules[:i], d.rules[i+1:]...)

			// 删除文件
			filePath := filepath.Join(d.customDir, id+".yaml")
			os.Remove(filePath)

			logger.Info("规则已删除", zap.String("id", id))
			break
		}
	}

	return nil
}
