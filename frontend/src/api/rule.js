import { wailsCall } from '../utils/wails'
import { List, Create, Update, Delete, Reload } from '../../wailsjs/go/controller/RuleController'

// 获取规则列表(内置 + 自定义),返回 {rules:[...]}
export function getRuleList() {
  return wailsCall(List())
}

// 创建自定义规则
export function createRule(data) {
  return wailsCall(Create(data))
}

// 更新规则
export function updateRule(id, data) {
  return wailsCall(Update(id, data))
}

// 删除规则
export function deleteRule(id) {
  return wailsCall(Delete(id))
}

// 重新加载规则
export function reloadRules() {
  return wailsCall(Reload())
}
