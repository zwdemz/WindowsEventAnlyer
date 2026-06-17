<template>
  <el-container class="app-container">
    <el-header class="app-header">
      <div class="header-content">
        <h1>Windows Event 日志分析器</h1>
        <el-menu mode="horizontal" :router="true" :default-active="$route.path">
          <el-menu-item index="/">首页</el-menu-item>
          <el-menu-item index="/events">事件列表</el-menu-item>
          <el-menu-item index="/process-tree">进程树</el-menu-item>
          <el-menu-item index="/rules">规则管理</el-menu-item>
          <el-menu-item index="/report">报告</el-menu-item>
        </el-menu>
      </div>
    </el-header>
    <el-main class="app-main">
      <router-view />
    </el-main>
  </el-container>
</template>

<script setup>
// App 组件
</script>

<style scoped>
.app-container {
  height: 100vh;
}

.app-header {
  background: #fff;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  padding: 0 20px;
}

.header-content {
  display: flex;
  align-items: center;
  height: 60px;
}

.header-content h1 {
  margin: 0 20px 0 0;
  font-size: 20px;
  color: #303133;
}

.app-main {
  background: #f5f7fa;
  padding: 20px;
}
</style>
