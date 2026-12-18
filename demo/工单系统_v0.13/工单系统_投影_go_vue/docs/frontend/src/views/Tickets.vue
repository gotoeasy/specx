<template>
  <div>
    <el-card>
      <template #header>
        <div style="display:flex;justify-content:space-between;align-items:center">
          <span>工单列表</span>
          <el-button type="primary" @click="openCreate">新建工单</el-button>
        </div>
      </template>
      <el-table :data="tickets" v-loading="loading" stripe>
        <el-table-column prop="no" label="编号" width="160" />
        <el-table-column prop="title" label="标题" />
        <el-table-column prop="state" label="状态" width="100">
          <template #default="{ row }"><el-tag :type="stateTag[row.state]">{{ stateLabel[row.state] }}</el-tag></template>
        </el-table-column>
        <el-table-column prop="priority" label="优先级" width="110">
          <template #default="{ row }"><el-tag size="small" :type="priorityTag[row.priority]">{{ priorityLabel[row.priority] }}</el-tag></template>
        </el-table-column>
        <el-table-column prop="type" label="类型" width="100" />
        <el-table-column prop="createdAt" label="创建时间" width="170" />
        <el-table-column label="操作" width="100">
          <template #default="{ row }"><el-button text type="primary" @click="openDetail(row.id)">详情</el-button></template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="createVisible" title="新建工单" width="500px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="标题"><el-input v-model="form.title" /></el-form-item>
        <el-form-item label="描述"><el-input v-model="form.description" type="textarea" :rows="3" /></el-form-item>
        <el-form-item label="优先级">
          <el-select v-model="form.priority" style="width:100%">
            <el-option v-for="(v,k) in priorityLabel" :key="k" :label="v" :value="k" />
          </el-select>
        </el-form-item>
        <el-form-item label="类型"><el-input v-model="form.type" placeholder="如：报修/咨询/审批" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createVisible=false">取消</el-button>
        <el-button type="primary" @click="doCreate">提交</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="detailVisible" title="工单详情" width="650px">
      <template v-if="detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="编号">{{ detail.ticket.no }}</el-descriptions-item>
          <el-descriptions-item label="状态">{{ stateLabel[detail.ticket.state] }}</el-descriptions-item>
          <el-descriptions-item label="标题" :span="2">{{ detail.ticket.title }}</el-descriptions-item>
          <el-descriptions-item label="描述" :span="2">{{ detail.ticket.description }}</el-descriptions-item>
          <el-descriptions-item label="优先级">{{ priorityLabel[detail.ticket.priority] }}</el-descriptions-item>
          <el-descriptions-item label="类型">{{ detail.ticket.type }}</el-descriptions-item>
          <el-descriptions-item label="SLA 到期">{{ detail.ticket.dueAt || '-' }}</el-descriptions-item>
        </el-descriptions>
        <div style="margin:16px 0">
          <span style="font-size:13px">状态流转：</span>
          <el-button v-for="(label,key) in stateLabel" :key="key" size="small"
            :type="key===detail.ticket.state ? 'primary' : ''" @click="doTransition(key)">{{ label }}</el-button>
        </div>
        <div style="margin:16px 0">
          <span style="font-size:13px">指派处理人 ID：</span>
          <el-input-number v-model="assignId" :min="1" size="small" />
          <el-button size="small" style="margin-left:8px" @click="doAssign">指派</el-button>
        </div>
        <el-divider>评论</el-divider>
        <div v-for="cm in detail.comments" :key="cm.id" class="comment">
          <b>用户 {{ cm.authorId }}</b>：{{ cm.content }} <span class="muted">{{ cm.createdAt }}</span>
        </div>
        <el-input v-model="commentText" placeholder="输入评论" @keyup.enter="doComment" />
        <el-button size="small" style="margin-top:8px" @click="doComment">发表评论</el-button>
        <div style="margin-top:16px">
          <input type="file" @change="onFile" />
          <el-button size="small" @click="uploadFile" :disabled="!file">上传附件</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import api, {
  type Ticket, stateLabel, priorityLabel,
  listTickets, createTicket, getTicket, transition, assign, addComment
} from '../api'

const tickets = ref<Ticket[]>([])
const loading = ref(false)
const stateTag: Record<string,string> = { pending:'info', working:'warning', verifying:'', closed:'success' }
const priorityTag: Record<string,string> = { P0:'danger', P1:'warning', P2:'', P3:'info' }

const createVisible = ref(false)
const form = ref({ title:'', description:'', priority:'P2', type:'general' })

const detailVisible = ref(false)
const detail = ref<any>(null)
const commentText = ref('')
const assignId = ref(1)
const file = ref<File | null>(null)

async function load() {
  loading.value = true
  try { tickets.value = await listTickets() } finally { loading.value = false }
}
onMounted(load)

function openCreate() {
  form.value = { title:'', description:'', priority:'P2', type:'general' }
  createVisible.value = true
}
async function doCreate() {
  try {
    await createTicket(form.value)
    ElMessage.success('工单已提交')
    createVisible.value = false
    load()
  } catch (e:any) { ElMessage.error(e.response?.data?.error || '提交失败') }
}

async function openDetail(id: number) {
  detail.value = await getTicket(id)
  detailVisible.value = true
}
async function doTransition(to: string) {
  if (!detail.value) return
  let reason = ''
  if (to === detail.value.ticket.state) return
  try {
    await transition(detail.value.ticket.id, { to, reason })
    ElMessage.success('状态已更新')
    detail.value = await getTicket(detail.value.ticket.id)
    load()
  } catch (e:any) { ElMessage.error(e.response?.data?.error || '流转失败') }
}
async function doAssign() {
  if (!detail.value) return
  try {
    await assign(detail.value.ticket.id, assignId.value)
    ElMessage.success('已指派')
    detail.value = await getTicket(detail.value.ticket.id)
  } catch (e:any) { ElMessage.error(e.response?.data?.error || '指派失败') }
}
async function doComment() {
  if (!detail.value || !commentText.value) return
  try {
    await addComment(detail.value.ticket.id, commentText.value)
    commentText.value = ''
    detail.value = await getTicket(detail.value.ticket.id)
  } catch (e:any) { ElMessage.error(e.response?.data?.error || '评论失败') }
}
function onFile(e: Event) {
  const input = e.target as HTMLInputElement
  file.value = input.files?.[0] || null
}
async function uploadFile() {
  if (!detail.value || !file.value) return
  const fd = new FormData()
  fd.append('file', file.value)
  try {
    await api.post(`/tickets/${detail.value.ticket.id}/attachments`, fd)
    ElMessage.success('附件已上传')
    file.value = null
  } catch (e:any) { ElMessage.error(e.response?.data?.error || '上传失败') }
}
</script>

<style scoped>
.comment { font-size:13px; padding:6px 0; border-bottom:1px solid #eee; }
.muted { color:#999; font-size:12px; }
</style>
