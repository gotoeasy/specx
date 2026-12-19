<template>
  <el-card style="max-width:520px">
    <template #header><span>修改密码</span></template>
    <el-form :model="form" label-width="100px">
      <el-form-item label="当前密码">
        <el-input v-model="form.oldPassword" type="password" show-password placeholder="请输入当前密码" />
      </el-form-item>
      <el-form-item label="新密码">
        <el-input v-model="form.newPassword" type="password" show-password placeholder="至少 6 位" />
      </el-form-item>
      <el-form-item label="确认新密码">
        <el-input v-model="form.confirmPassword" type="password" show-password placeholder="再次输入新密码" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :loading="saving" @click="submit">保存修改</el-button>
      </el-form-item>
    </el-form>
    <el-alert type="info" :closable="false" title="忘记密码？请联系管理员在「管理 → 用户管理」中重置为临时密码，登录后请及时修改。" />
  </el-card>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { changePassword } from '../api'

const form = ref({ oldPassword: '', newPassword: '', confirmPassword: '' })
const saving = ref(false)

async function submit() {
  saving.value = true
  try {
    await changePassword(form.value)
    ElMessage.success('密码已修改，下次登录请使用新密码')
    form.value = { oldPassword: '', newPassword: '', confirmPassword: '' }
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '修改失败')
  } finally {
    saving.value = false
  }
}
</script>
