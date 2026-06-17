import { wailsCall } from '../utils/wails'
import { Query, GetProcessTree } from '../../wailsjs/go/controller/EventController'

// 查询事件(支持筛选、分页、排序),返回 {events,total,statistics}
export function queryEvents(params) {
  return wailsCall(Query(params))
}

// 获取进程树,返回 {tree,totalCount}
export function getProcessTree() {
  return wailsCall(GetProcessTree())
}
