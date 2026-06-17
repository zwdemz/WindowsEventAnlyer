import { wailsCall } from '../utils/wails'
import { SaveFileAs } from '../../wailsjs/go/main/App'
import { Summary, Export, Generate } from '../../wailsjs/go/controller/ReportController'

// 生成文本摘要,返回 {summary}
export function generateSummary() {
  return wailsCall(Summary())
}

// 导出 Excel 报告(生成到导出目录),返回 {filename,filePath}
export function exportReport(params) {
  return wailsCall(Export(params || {}))
}

// 生成完整分析报告
export function generateReport() {
  return wailsCall(Generate())
}

// 另存为:弹出保存对话框,将导出文件复制到用户选择的目标路径,返回目标路径(取消返回空串)
export function saveFileAs(srcPath, defaultName) {
  return wailsCall(SaveFileAs(srcPath, defaultName))
}
