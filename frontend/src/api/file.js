import { wailsCall } from '../utils/wails'
import { SelectEvtxFile } from '../../wailsjs/go/main/App'
import { Upload, List, Delete, Parse } from '../../wailsjs/go/controller/FileController'

// 选择 evtx 文件(原生打开文件对话框),返回所选文件绝对路径,取消返回空串
export function selectEvtxFile() {
  return wailsCall(SelectEvtxFile())
}

// 导入文件:将所选 evtx 文件复制到上传目录,返回文件信息 {name,path,size,uploadedAt,...}
export function uploadFile(filePath) {
  return wailsCall(Upload(filePath))
}

// 获取已上传文件列表
export function getFileList() {
  return wailsCall(List())
}

// 删除文件(传入文件列表中返回的 path)
export function deleteFile(path) {
  return wailsCall(Delete(path))
}

// 解析文件并缓存事件
export function parseFile(filePath) {
  return wailsCall(Parse(filePath))
}
