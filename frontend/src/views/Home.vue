<template>
  <div class="home-container">
    <el-card class="upload-card">
      <template #header>
        <div class="card-header">
          <span>文件导入</span>
        </div>
      </template>
      <div class="upload-area">
        <el-icon class="upload-icon"><upload-filled /></el-icon>
        <div class="upload-text">点击下方按钮选择 .evtx 事件日志文件</div>
        <div class="upload-tip">仅支持 .evtx 格式文件,导入后自动解析</div>
        <el-button type="primary" @click="handleUpload" :loading="uploading" style="margin-top: 16px;">
          选择并解析文件
        </el-button>
      </div>
    </el-card>

    <el-card class="files-card" style="margin-top: 20px;">
      <template #header>
        <div class="card-header">
          <span>已导入文件</span>
          <el-button @click="loadFileList" :loading="loadingFiles">刷新</el-button>
        </div>
      </template>
      <el-table :data="fileList" style="width: 100%">
        <el-table-column prop="name" label="文件名" />
        <el-table-column prop="size" label="大小" width="120">
          <template #default="{ row }">
            {{ formatFileSize(row.size) }}
          </template>
        </el-table-column>
        <el-table-column prop="uploadedAt" label="导入时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.uploadedAt) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <el-button size="small" @click="handleParse(row.path)">解析</el-button>
            <el-button size="small" type="danger" @click="handleDelete(row.path)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-row :gutter="20" style="margin-top: 20px;">
      <el-col :span="8">
        <el-card class="stat-card">
          <div class="stat-item">
            <div class="stat-label">事件总数</div>
            <div class="stat-value">{{ stats.totalCount || 0 }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card class="stat-card">
          <div class="stat-item">
            <div class="stat-label">高危事件</div>
            <div class="stat-value" style="color: #f56c6c;">{{ stats.highRiskCount || 0 }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card class="stat-card">
          <div class="stat-item">
            <div class="stat-label">文件数量</div>
            <div class="stat-value">{{ fileList.length }}</div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { selectEvtxFile, uploadFile, getFileList, deleteFile, parseFile } from '../api/file'
import { queryEvents } from '../api/event'

const fileList = ref([])
const uploading = ref(false)
const loadingFiles = ref(false)
const stats = ref({ totalCount: 0, highRiskCount: 0 })

// 加载文件列表
const loadFileList = async () => {
  loadingFiles.value = true
  try {
    fileList.value = await getFileList()
  } catch (error) {
    console.error('加载文件列表失败:', error)
  } finally {
    loadingFiles.value = false
  }
}

// 选择并导入文件:原生打开文件对话框 -> 复制到上传目录 -> 解析
const handleUpload = async () => {
  uploading.value = true
  try {
    // 弹出原生文件选择对话框
    const path = await selectEvtxFile()
    if (!path) {
      // 用户取消
      return
    }

    // 导入文件(复制到上传目录),返回文件信息
    const info = await uploadFile(path)
    ElMessage.success('文件导入成功')

    // 自动解析
    await parseFile(info.path)
    ElMessage.success('解析成功')

    // 刷新列表和统计
    await loadFileList()
    await loadStats()
  } catch (error) {
    // wailsCall 已统一弹出错误提示,此处无需重复提示
    console.error('导入解析失败:', error)
  } finally {
    uploading.value = false
  }
}

// 解析文件
const handleParse = async (filePath) => {
  try {
    await parseFile(filePath)
    ElMessage.success('解析成功')
    await loadStats()
  } catch (error) {
    console.error('解析失败:', error)
  }
}

// 删除文件
const handleDelete = async (filePath) => {
  try {
    await deleteFile(filePath)
    ElMessage.success('删除成功')
    await loadFileList()
  } catch (error) {
    console.error('删除失败:', error)
  }
}

// 加载统计数据
const loadStats = async () => {
  try {
    const result = await queryEvents({ page: 1, pageSize: 1 })
    stats.value = result.statistics || { totalCount: 0, highRiskCount: 0 }
  } catch (error) {
    console.error('加载统计数据失败:', error)
  }
}

// 格式化文件大小
const formatFileSize = (size) => {
  if (!size) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB']
  let index = 0
  let value = size
  while (value >= 1024 && index < units.length - 1) {
    value /= 1024
    index++
  }
  return `${value.toFixed(2)} ${units[index]}`
}

// 格式化日期
const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN')
}

onMounted(() => {
  loadFileList()
  loadStats()
})
</script>

<style scoped>
.home-container {
  max-width: 1200px;
  margin: 0 auto;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.upload-area {
  text-align: center;
  padding: 30px 0;
}

.upload-icon {
  font-size: 48px;
  color: #c0c4cc;
}

.upload-text {
  font-size: 16px;
  color: #606266;
  margin-top: 12px;
}

.upload-tip {
  font-size: 13px;
  color: #909399;
  margin-top: 8px;
}

.stat-card {
  text-align: center;
}

.stat-item {
  padding: 20px 0;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-bottom: 10px;
}

.stat-value {
  font-size: 32px;
  font-weight: bold;
  color: #303133;
}
</style>
