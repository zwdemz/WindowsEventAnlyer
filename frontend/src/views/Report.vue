<template>
  <div class="report-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>分析报告</span>
          <div>
            <el-button type="primary" @click="generateSummary" :loading="generating">生成摘要</el-button>
            <el-button type="success" @click="handleExport" :loading="exporting">导出 Excel</el-button>
          </div>
        </div>
      </template>

      <!-- 摘要内容 -->
      <div v-if="summary" class="summary-content">
        <pre>{{ summary }}</pre>
      </div>
      <el-empty v-else description="点击「生成摘要」按钮生成报告" />
    </el-card>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { generateSummary as apiGenerateSummary, exportReport, saveFileAs } from '../api/report'

const generating = ref(false)
const exporting = ref(false)
const summary = ref('')

// 生成摘要
const generateSummary = async () => {
  generating.value = true
  try {
    const result = await apiGenerateSummary()
    summary.value = result.summary || '无摘要内容'
    ElMessage.success('摘要生成成功')
  } catch (error) {
    console.error('生成摘要失败:', error)
  } finally {
    generating.value = false
  }
}

// 导出 Excel:生成报告文件 -> 原生另存为对话框 -> 复制到用户选择路径
const handleExport = async () => {
  exporting.value = true
  try {
    // 生成 Excel 报告文件,返回 {filename, filePath}
    const result = await exportReport({})

    // 弹出原生保存对话框,将报告复制到用户选择的目标路径
    const dest = await saveFileAs(result.filePath, result.filename)
    if (dest) {
      ElMessage.success('导出成功: ' + dest)
    }
  } catch (error) {
    console.error('导出失败:', error)
  } finally {
    exporting.value = false
  }
}
</script>

<style scoped>
.report-container {
  max-width: 1200px;
  margin: 0 auto;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.summary-content {
  background: #f5f7fa;
  padding: 20px;
  border-radius: 8px;
  max-height: 600px;
  overflow-y: auto;
}

.summary-content pre {
  margin: 0;
  white-space: pre-wrap;
  word-wrap: break-word;
  font-family: 'Courier New', monospace;
  font-size: 14px;
  line-height: 1.6;
}
</style>
