<template>
  <div>
    <el-tabs v-model="tab">
      <el-tab-pane label="组织管理" name="org">
        <el-card>
          <template #header><div style="display:flex;justify-content:space-between"><span>组织列表</span><el-button size="small" type="primary" @click="orgVisible=true">新增组织</el-button></div></template>
          <el-table :data="orgs" stripe>
            <el-table-column prop="id" label="ID" width="80" />
            <el-table-column prop="name" label="名称" />
            <el-table-column prop="parentId" label="上级 ID" />
          </el-table>
        </el-card>
      </el-tab-pane>
      <el-tab-pane label="用户管理" name="user">
        <el-card>
          <template #header><div style="display:flex;justify-content:space-between"><span>用户列表</span><el-button size="small" type="primary" @click="userVisible=true">新增用户</el-button></div></template>
          <el-table :data="users" stripe>
            <el-table-column prop="id" label="ID" width="80" />
            <el-table-column prop="username" label="账号" />
            <el-table-column prop="displayName" label="显示名" />
            <el-table-column prop="orgId" label="组织 ID" />
            <el-table-column prop="status" label="状态" />
            <el-table-column label="操作" width="120">
              <template #default="{ row }">
                <el-button size="small" type="warning" @click="doReset(row)">重置密码</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-tab-pane>
      <el-tab-pane label="操作审计" name="audit">
        <el-card>
          <el-table :data="audits" stripe>
            <el-table-column prop="createdAt" label="时间" width="180" />
            <el-table-column prop="actorId" label="操作人 ID" width="110" />
            <el-table-column prop="action" label="动作" width="150" />
            <el-table-column prop="target" label="对象" />
            <el-table-column prop="detail" label="详情" />
          </el-table>
        </el-card>
      </el-tab-pane>
    </el-tabs>

    <el-dialog v-model="orgVisible" title="新增组织" width="400px">
      <el-form :model="orgForm" label-width="80px">
        <el-form-item label="名称"><el-input v-model="orgForm.name" /></el-form-item>
        <el-form-item label="上级 ID"><el-input-number v-model="orgForm.parentId" :min="0" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="orgVisible=false">取消</el-button><el-button type="primary" @click="doOrg">保存</el-button></template>
    </el-dialog>

    <el-dialog v-model="userVisible" title="新增用户" width="450px">
      <el-form :model="userForm" label-width="80px">
        <el-form-item label="账号"><el-input v-model="userForm.username" /></el-form-item>
        <el-form-item label="密码"><el-input v-model="userForm.password" type="password" /></el-form-item>
        <el-form-item label="显示名"><el-input v-model="userForm.displayName" /></el-form-item>
        <el-form-item label="组织 ID"><el-input-number v-model="userForm.orgId" :min="1" /></el-form-item>
        <el-form-item label="角色">
          <el-checkbox-group v-model="userForm.roles">
            <el-checkbox label="submitter">提交人</el-checkbox>
            <el-checkbox label="handler">处理人</el-checkbox>
            <el-checkbox label="admin">管理员</el-checkbox>
          </el-checkbox-group>
        </el-form-item>
      </el-form>
      <template #footer><el-button @click="userVisible=false">取消</el-button><el-button type="primary" @click="doUser">保存</el-button></template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listOrgs, createOrg, listUsers, createUser, listAudit, resetPassword } from '../api'

const tab = ref('org')
const orgs = ref<any[]>([])
const users = ref<any[]>([])
const audits = ref<any[]>([])
const orgVisible = ref(false)
const userVisible = ref(false)
const orgForm = ref({ name: '', parentId: 0 })
const userForm = ref({ username: '', password: '', displayName: '', orgId: 1, roles: ['submitter'] as string[] })

async function load() {
  orgs.value = await listOrgs()
  users.value = await listUsers()
  audits.value = await listAudit()
}
onMounted(load)

async function doOrg() {
  try {
    await createOrg({ name: orgForm.value.name, parentId: orgForm.value.parentId || null })
    ElMessage.success('已创建'); orgVisible.value = false; load()
  } catch (e:any) { ElMessage.error(e.response?.data?.error || '失败') }
}
async function doUser() {
  try {
    await createUser(userForm.value)
    ElMessage.success('已创建'); userVisible.value = false; load()
  } catch (e:any) { ElMessage.error(e.response?.data?.error || '失败') }
}
async function doReset(row: any) {
  try {
    await ElMessageBox.confirm(`确认将用户「${row.username}」的密码重置为临时密码？`, '重置密码', { type: 'warning' })
    const { data } = await resetPassword(row.id)
    ElMessage.success(`已重置，临时密码：${data.tempPassword || 'reset123'}，请告知本人登录后及时修改`)
  } catch (e: any) {
    if (e !== 'cancel' && e !== 'close') ElMessage.error(e.response?.data?.error || '重置失败')
  }
}
</script>
