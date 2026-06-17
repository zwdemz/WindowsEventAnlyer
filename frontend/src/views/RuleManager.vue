<template>
  <div class="rule-manager-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>规则管理</span>
          <div>
            <el-button type="primary" @click="showCreateDialog">创建规则</el-button>
            <el-button @click="handleReload" :loading="reloading">重新加载</el-button>
          </div>
        </div>
      </template>

      <el-table :data="rules" style="width: 100%" v-loading="loading">
        <el-table-column prop="name" label="规则名称" width="200" />
        <el-table-column prop="description" label="描述" show-overflow-tooltip />
        <el-table-column prop="eventIds" label="事件ID" width="150">
          <template #default="{ row }">
            {{ row.eventIds.join(', ') }}
          </template>
        </el-table-column>
        <el-table-column prop="severity" label="严重等级" width="100">
          <template #default="{ row }">
            <el-tag :type="getSeverityType(row.severity)">
              {{ getSeverityLabel(row.severity) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="enabled" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.enabled ? 'success' : 'info'">
              {{ row.enabled ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="isBuiltin" label="类型" width="100">
          <template #default="{ row }">
            <el-tag :type="row.isBuiltin ? 'warning' : 'primary'">
              {{ row.isBuiltin ? '内置' : '自定义' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <el-button size="small" @click="showEditDialog(row)" :disabled="row.isBuiltin">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDelete(row.id)" :disabled="row.isBuiltin">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 创建/编辑规则对话框 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑规则' : '创建规则'" width="600px">
      <el-form :model="ruleForm" label-width="100px">
        <el-form-item label="规则名称">
          <el-input v-model="ruleForm.name" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="ruleForm.description" type="textarea" />
        </el-form-item>
        <el-form-item label="事件ID">
          <el-input v-model="ruleForm.eventIdsStr" placeholder="多个ID用逗号分隔" />
        </el-form-item>
        <el-form-item label="严重等级">
          <el-select v-model="ruleForm.severity">
            <el-option label="低危" value="low" />
            <el-option label="中危" value="medium" />
            <el-option label="高危" value="high" />
            <el-option label="严重" value="critical" />
          </el-select>
        </el-form-item>
        <el-form-item label="标签">
          <el-input v-model="ruleForm.tagsStr" placeholder="多个标签用逗号分隔" />
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="ruleForm.enabled" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getRuleList, createRule, updateRule, deleteRule, reloadRules } from '../api/rule'

const loading = ref(false)
const reloading = ref(false)
const rules = ref([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const ruleForm = ref({
  id: '',
  name: '',
  description: '',
  eventIdsStr: '',
  severity: 'medium',
  tagsStr: '',
  enabled: true
})

// 加载规则列表
const loadRules = async () => {
  loading.value = true
  try {
    rules.value = await getRuleList()
  } catch (error) {
    console.error('加载规则失败:', error)
  } finally {
    loading.value = false
  }
}

// 显示创建对话框
const showCreateDialog = () => {
  isEdit.value = false
  ruleForm.value = { id: '', name: '', description: '', eventIdsStr: '', severity: 'medium', tagsStr: '', enabled: true }
  dialogVisible.value = true
}

// 显示编辑对话框
const showEditDialog = (rule) => {
  isEdit.value = true
  ruleForm.value = {
    id: rule.id,
    name: rule.name,
    description: rule.description,
    eventIdsStr: rule.eventIds.join(','),
    severity: rule.severity,
    tagsStr: rule.tags.join(','),
    enabled: rule.enabled
  }
  dialogVisible.value = true
}

// 提交规则
const handleSubmit = async () => {
  const data = {
    name: ruleForm.value.name,
    description: ruleForm.value.description,
    eventIds: ruleForm.value.eventIdsStr.split(',').map(id => parseInt(id.trim())).filter(id => !isNaN(id)),
    severity: ruleForm.value.severity,
    tags: ruleForm.value.tagsStr.split(',').map(tag => tag.trim()).filter(tag => tag),
    enabled: ruleForm.value.enabled
  }

  try {
    if (isEdit.value) {
      await updateRule(ruleForm.value.id, data)
      ElMessage.success('更新成功')
    } else {
      await createRule(data)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    await loadRules()
  } catch (error) {
    ElMessage.error(isEdit.value ? '更新失败' : '创建失败')
  }
}

// 删除规则
const handleDelete = async (id) => {
  try {
    await ElMessageBox.confirm('确定要删除此规则吗?', '提示', { type: 'warning' })
    await deleteRule(id)
    ElMessage.success('删除成功')
    await loadRules()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

// 重新加载规则
const handleReload = async () => {
  reloading.value = true
  try {
    await reloadRules()
    ElMessage.success('重新加载成功')
    await loadRules()
  } catch (error) {
    ElMessage.error('重新加载失败')
  } finally {
    reloading.value = false
  }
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
  loadRules()
})
</script>

<style scoped>
.rule-manager-container {
  max-width: 1400px;
  margin: 0 auto;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
