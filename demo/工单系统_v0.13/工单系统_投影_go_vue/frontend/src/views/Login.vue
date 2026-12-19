<template>
  <div class="login-wrap">
    <el-card class="login-card">
      <h2>工单系统</h2>
      <p class="sub">账号密码登录</p>
      <el-form :model="form" @keyup.enter="doLogin">
        <el-form-item label="账号">
          <el-input v-model="form.username" placeholder="请输入账号" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="form.password" type="password" placeholder="请输入密码" show-password />
        </el-form-item>
        <el-button type="primary" style="width:100%" :loading="loading" @click="doLogin">登录</el-button>
      </el-form>
      <p v-if="error" class="err">{{ error }}</p>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { login } from '../api'

const router = useRouter()
const form = ref({ username: '', password: '' })
const loading = ref(false)
const error = ref('')

async function doLogin() {
  error.value = ''
  loading.value = true
  try {
    await login(form.value.username, form.value.password)
    router.push('/tickets')
  } catch (e: any) {
    error.value = e.response?.data?.error || '登录失败'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-wrap { display:flex; align-items:center; justify-content:center; height:100vh; background:#f5f7fa; }
.login-card { width:360px; }
.sub { color:#909399; font-size:13px; margin-top:0; }
.err { color:#f56c6c; font-size:13px; }
</style>
