<template>
  <el-card>
    <template #header>
      <div style="display:flex;justify-content:space-between;align-items:center">
        <span>通知中心</span>
        <el-button size="small" @click="load">刷新</el-button>
      </div>
    </template>
    <div v-for="n in notifications" :key="n.id" class="item" :class="{ read: n.isRead }" @click="open(n)">
      <span>{{ n.content }}</span>
      <el-button v-if="!n.isRead" text type="primary" size="small" @click.stop="markRead(n)">标为已读</el-button>
      <span class="muted">{{ n.createdAt }}</span>
    </div>
    <el-empty v-if="!notifications.length" description="暂无通知" />
  </el-card>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { type Notification, listNotifications, readNotification } from '../api'

const router = useRouter()
const notifications = ref<Notification[]>([])
async function load() { notifications.value = await listNotifications() }
onMounted(load)
async function markRead(n: Notification) { await readNotification(n.id); n.isRead = true }
function open(n: Notification) { router.push({ path: '/tickets', query: { ticket: String(n.ticketId) } }) }
</script>

<style scoped>
.item { display:flex; align-items:center; gap:12px; padding:10px 0; border-bottom:1px solid #eee; cursor:pointer; }
.item.read { opacity:.6; }
.muted { color:#999; font-size:12px; margin-left:auto; }
</style>
