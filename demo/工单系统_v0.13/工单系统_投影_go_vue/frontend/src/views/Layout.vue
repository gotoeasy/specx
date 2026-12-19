<template>
  <el-container class="layout">
    <el-aside width="200px" class="aside">
      <div class="logo">工单系统</div>
      <el-menu :default-active="route.path" router background-color="#304156" text-color="#bfcbd9" active-text-color="#409eff">
        <el-menu-item index="/tickets"><el-icon><Tickets /></el-icon><span>工单</span></el-menu-item>
        <el-menu-item index="/notifications"><el-icon><Bell /></el-icon><span>通知中心</span></el-menu-item>
        <el-menu-item index="/stats"><el-icon><DataAnalysis /></el-icon><span>图表统计</span></el-menu-item>
        <el-menu-item index="/password"><el-icon><Lock /></el-icon><span>修改密码</span></el-menu-item>
        <el-menu-item v-if="isAdmin()" index="/admin"><el-icon><Setting /></el-icon><span>管理</span></el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="header">
        <span>工单系统</span>
        <el-button text @click="doLogout">退出登录</el-button>
      </el-header>
      <el-main class="main"><router-view /></el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'
import { isAdmin, logout } from '../api'
const route = useRoute()
const router = useRouter()
function doLogout() { logout(); router.push('/login') }
</script>

<style scoped>
.layout { height:100vh; }
.aside { background:#304156; }
.logo { height:60px; line-height:60px; text-align:center; color:#fff; font-size:18px; font-weight:600; }
.header { display:flex; align-items:center; justify-content:space-between; background:#fff; border-bottom:1px solid #e6e6e6; }
.main { background:#f5f7fa; }
</style>
