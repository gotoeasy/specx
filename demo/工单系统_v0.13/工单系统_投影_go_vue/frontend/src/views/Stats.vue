<template>
  <div>
    <el-card>
      <template #header>
        <div style="display:flex;justify-content:space-between;align-items:center">
          <span>图表统计</span>
          <el-button size="small" @click="load">刷新</el-button>
        </div>
      </template>
      <el-row :gutter="16">
        <el-col :span="12"><div ref="stateEl" class="chart"></div></el-col>
        <el-col :span="12"><div ref="priorityEl" class="chart"></div></el-col>
        <el-col :span="12"><div ref="handlerEl" class="chart"></div></el-col>
        <el-col :span="12"><div ref="typeEl" class="chart"></div></el-col>
        <el-col :span="24"><div ref="trendEl" class="chart"></div></el-col>
      </el-row>
      <el-alert v-if="stats" :title="`超时工单：${stats.overdue} 条`" :type="stats.overdue > 0 ? 'warning' : 'success'" style="margin-top:16px" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick } from 'vue'
import * as echarts from 'echarts'
import { type Stats, getStats } from '../api'

const stats = ref<Stats | null>(null)
const stateEl = ref<HTMLElement>()
const priorityEl = ref<HTMLElement>()
const handlerEl = ref<HTMLElement>()
const typeEl = ref<HTMLElement>()
const trendEl = ref<HTMLElement>()

function pie(el: HTMLElement | undefined, title: string, data: Record<string, number>) {
  if (!el) return
  const chart = echarts.init(el)
  chart.setOption({
    title: { text: title, left: 'center' },
    tooltip: { trigger: 'item' },
    series: [{
      type: 'pie', radius: '60%',
      data: Object.entries(data).map(([name, value]) => ({ name, value }))
    }]
  })
}

function bar(el: HTMLElement | undefined, title: string, data: Record<string, number>) {
  if (!el) return
  const chart = echarts.init(el)
  const keys = Object.keys(data)
  chart.setOption({
    title: { text: title, left: 'center' },
    tooltip: { trigger: 'axis' },
    xAxis: { type: 'category', data: keys },
    yAxis: { type: 'value' },
    series: [{ type: 'bar', data: keys.map(k => data[k]) }]
  })
}

async function load() {
  stats.value = await getStats()
  await nextTick()
  const s = stats.value
  if (!s) return
  pie(stateEl.value, '状态分布', s.byState)
  pie(priorityEl.value, '优先级分布', s.byPriority)
  bar(handlerEl.value, '按处理人', s.byHandler)
  bar(typeEl.value, '按类型', s.byType)
  bar(trendEl.value, '单量趋势（月）', s.byTrend)
}
onMounted(load)
</script>

<style scoped>
.chart { height:300px; }
</style>
