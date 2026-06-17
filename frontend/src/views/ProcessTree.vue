<template>
  <div class="process-tree-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>进程树</span>
          <el-button @click="loadProcessTree" :loading="loading">刷新</el-button>
        </div>
      </template>

      <el-empty v-if="!processTree.roots || processTree.roots.length === 0" description="暂无进程数据" />

      <el-tree
        v-else
        :data="processTree.roots"
        :props="treeProps"
        node-key="processId"
        default-expand-all
        class="process-tree"
      >
        <template #default="{ data }">
          <div class="tree-node">
            <span class="process-name">{{ data.processName }}</span>
            <span class="process-id">(PID: {{ data.processId }})</span>
            <el-tag v-if="data.user" size="small" style="margin-left: 10px;">{{ data.user }}</el-tag>
          </div>
        </template>
      </el-tree>

      <div v-if="processTree.roots && processTree.roots.length > 0" style="margin-top: 20px;">
        <el-descriptions title="进程统计" :column="3" border>
          <el-descriptions-item label="进程总数">{{ processTree.totalCount }}</el-descriptions-item>
          <el-descriptions-item label="根进程数">{{ processTree.roots.length }}</el-descriptions-item>
        </el-descriptions>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getProcessTree } from '../api/event'

const loading = ref(false)
const processTree = ref({ roots: [], totalCount: 0 })
const treeProps = {
  children: 'children',
  label: 'processName'
}

// 加载进程树
const loadProcessTree = async () => {
  loading.value = true
  try {
    const result = await getProcessTree()
    processTree.value = result || { roots: [], totalCount: 0 }
  } catch (error) {
    console.error('加载进程树失败:', error)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadProcessTree()
})
</script>

<style scoped>
.process-tree-container {
  max-width: 1200px;
  margin: 0 auto;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.tree-node {
  display: flex;
  align-items: center;
  padding: 5px 0;
}

.process-name {
  font-weight: 500;
  color: #303133;
}

.process-id {
  margin-left: 10px;
  color: #909399;
  font-size: 12px;
}

.process-tree {
  margin-top: 20px;
}
</style>
