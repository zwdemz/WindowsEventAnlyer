import { ElMessage } from 'element-plus'

/**
 * 统一包裹 Wails 绑定调用:捕获 Go 侧返回的 error,弹出错误提示并向上抛出。
 * 取代原 axios 响应拦截器的全局错误处理逻辑。
 * @param {Promise} promise Wails 绑定方法返回的 Promise
 * @returns {Promise<any>} Go 侧返回的数据(已解包,无 {code,message,data} 外壳)
 */
export async function wailsCall(promise) {
  try {
    return await promise
  } catch (e) {
    // Wails 在 Go 侧返回 error 时会抛出 JS Error,message 即 Go error 字符串
    const msg = (e && (e.message || e)) || '操作失败'
    ElMessage.error(typeof msg === 'string' ? msg : '操作失败')
    throw e
  }
}
