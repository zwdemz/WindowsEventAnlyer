<template>
  <div class="event-list-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>事件列表</span>
          <el-button @click="loadEvents" :loading="loading">刷新</el-button>
        </div>
      </template>

      <!-- 筛选面板 -->
      <el-form :inline="true" :model="filters" class="filter-form">
        <el-form-item label="事件ID">
          <el-input v-model="filters.eventIds" placeholder="多个ID用逗号分隔" />
        </el-form-item>
        <el-form-item label="关键字">
          <el-input v-model="filters.keywords" placeholder="支持正则" />
        </el-form-item>
        <el-form-item label="严重等级">
          <el-select v-model="filters.severities" multiple placeholder="选择等级">
            <el-option label="低危" value="low" />
            <el-option label="中危" value="medium" />
            <el-option label="高危" value="high" />
            <el-option label="严重" value="critical" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleFilter">筛选</el-button>
          <el-button @click="resetFilter">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 事件表格 -->
      <el-table :data="events" style="width: 100%" v-loading="loading">
        <el-table-column prop="eventId" label="事件ID" width="100" />
        <el-table-column prop="timeCreated" label="时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.timeCreated) }}
          </template>
        </el-table-column>
        <el-table-column prop="level" label="级别" width="100" />
        <el-table-column prop="provider" label="来源" width="150" />
        <el-table-column prop="message" label="消息" show-overflow-tooltip />
        <el-table-column prop="severity" label="严重等级" width="100">
          <template #default="{ row }">
            <el-tag :type="getSeverityType(row.severity)">
              {{ getSeverityLabel(row.severity) }}
            </el-tag>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :total="pagination.total"
        :page-sizes="[20, 50, 100]"
        layout="total, sizes, prev, pager, next"
        @size-change="loadEvents"
        @current-change="loadEvents"
        style="margin-top: 20px;"
      />
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { queryEvents } from '../api/event'

const loading = ref(false)
const events = ref([])
const filters = ref({
  eventIds: '',
  keywords: '',
  severities: []
})
const pagination = ref({
  page: 1,
  pageSize: 20,
  total: 0
})

// 加载事件
const loadEvents = async () => {
  loading.value = true
  try {
    const params = {
      page: pagination.value.page,
      pageSize: pagination.value.pageSize,
      keywords: filters.value.keywords || undefined,
      severities: filters.value.severities.length > 0 ? filters.value.severities : undefined
    }

    if (filters.value.eventIds) {
      params.eventIds = filters.value.eventIds.split(',').map(id => parseInt(id.trim())).filter(id => !isNaN(id))
    }

    const result = await queryEvents(params)
    events.value = result.events || []
    pagination.value.total = result.total || 0
  } catch (error) {
    console.error('加载事件失败:', error)
  } finally {
    loading.value = false
  }
}

// 筛选
const handleFilter = () => {
  pagination.value.page = 1
  loadEvents()
}

// 重置筛选
const resetFilter = () => {
  filters.value = { eventIds: '', keywords: '', severities: [] }
  pagination.value.page = 1
  loadEvents()
}

// 格式化日期
const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN')
}

// 获取严重等级类型
const getSeverityType = (severity) => {
  const map = { low: 'info', medium: 'warning', high: 'danger', critical: 'danger' }
  return map[severity] || 'info'
}

// 获取严重等级标签
const getSeverityLabel = (severity) => {
  const map = { low: '低危', medium: '中危', high: '高危', critical: '严重' }
  return map[severity] || severity
}

onMounted(() => {
  loadEvents()
})
</script>

<style scoped>
.event-list-container {
  max-width: 1400px;
  margin: 0 auto;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.filter-form {
  margin-bottom: 20px;
}
</style>
