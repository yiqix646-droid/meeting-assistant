<template>
  <el-container class="app-layout">
    <el-aside width="220px" class="app-aside">
      <div class="logo">
        <el-icon :size="24"><Document /></el-icon>
        <span>会议助手</span>
      </div>
      <el-menu
        :default-active="activeMenu"
        router
        background-color="#001529"
        text-color="#ffffffa6"
        active-text-color="#fff"
      >
        <el-menu-item index="/meetings">
          <el-icon><List /></el-icon>
          <span>会议列表</span>
        </el-menu-item>
        <el-menu-item index="/meetings/new">
          <el-icon><Upload /></el-icon>
          <span>新建会议</span>
        </el-menu-item>
        <el-menu-item index="/action-items">
          <el-icon><Checked /></el-icon>
          <span>行动项看板</span>
        </el-menu-item>
      </el-menu>
    </el-aside>
    <el-main class="app-main">
      <router-view />
    </el-main>
  </el-container>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const activeMenu = computed(() => {
  if (route.path.startsWith('/meetings/new')) return '/meetings/new'
  if (route.path.startsWith('/action-items')) return '/action-items'
  if (route.path.startsWith('/meetings')) return '/meetings'
  return route.path
})
</script>

<style scoped>
.app-layout {
  min-height: 100vh;
}

.app-aside {
  background: #001529;
  min-height: 100vh;
}

.logo {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 20px 24px;
  color: #fff;
  font-size: 18px;
  font-weight: 600;
  border-bottom: 1px solid #ffffff1a;
}

.app-main {
  background: #f5f7fa;
  padding: 0;
}
</style>
