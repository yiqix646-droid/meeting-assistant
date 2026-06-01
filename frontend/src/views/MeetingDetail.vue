<template>
  <div class="page-container">
    <div class="page-header">
      <div>
        <el-button link @click="$router.push('/meetings')">
          <el-icon><ArrowLeft /></el-icon> 返回列表
        </el-button>
        <h1 class="page-title" style="margin-top: 8px">{{ meeting?.title || '会议详情' }}</h1>
      </div>
      <div class="header-actions">
        <el-button v-if="meeting?.status === 'done'" @click="handleExport('markdown')">
          导出 Markdown
        </el-button>
        <el-button v-if="meeting?.status === 'done'" @click="handleReprocess" :loading="reprocessing">
          重新提取
        </el-button>
        <el-tag v-if="meeting" :type="statusType(meeting.status)" size="large">
          {{ statusLabel(meeting.status) }}
        </el-tag>
      </div>
    </div>

    <el-card v-if="isProcessing || meeting?.status === 'failed'" shadow="never" style="margin-bottom: 20px">
      <div class="progress-section">
        <p v-if="isProcessing" class="progress-label">当前步骤：{{ statusInfo?.current_step || '处理中' }}</p>
        <el-progress
          v-if="isProcessing"
          :percentage="statusInfo?.progress || 0"
          :status="progressStatus"
        />
        <el-alert
          v-if="meeting?.status === 'failed'"
          type="error"
          :title="'处理失败'"
          :description="failureMessage"
          show-icon
          :closable="false"
          style="margin-top: 8px"
        />
      </div>
    </el-card>

    <div v-if="meeting" class="detail-layout">
      <el-card shadow="never">
        <template #header>
          <span>转写全文</span>
        </template>
        <div v-if="segments.length" class="transcript-list">
          <div v-for="seg in segments" :key="seg.id" class="transcript-segment">
            <div class="transcript-time">{{ formatSeconds(seg.start) }} - {{ formatSeconds(seg.end) }}</div>
            <div>{{ seg.text }}</div>
          </div>
        </div>
        <div v-else-if="meeting.transcript?.full_text" class="transcript-plain">
          {{ meeting.transcript.full_text }}
        </div>
        <el-empty v-else description="暂无转写内容" />
      </el-card>

      <div class="right-panel">
        <el-card shadow="never" style="margin-bottom: 20px">
          <template #header>
            <div class="card-header">
              <span>会议纪要</span>
              <el-button v-if="meeting.minutes" size="small" type="primary" @click="saveMinutes" :loading="saving">
                保存修改
              </el-button>
            </div>
          </template>
          <div v-if="meeting.minutes">
            <el-form label-position="top">
              <el-form-item label="摘要">
                <el-input v-model="minutesForm.summary" type="textarea" :rows="4" />
              </el-form-item>
              <el-form-item label="议题">
                <div v-for="(topic, idx) in topics" :key="idx" class="topic-item">
                  <el-input v-model="topic.title" placeholder="议题标题" style="margin-bottom: 8px" />
                  <el-input v-model="topic.content" type="textarea" :rows="2" placeholder="讨论内容" />
                </div>
              </el-form-item>
              <el-form-item label="决议">
                <div v-for="(dec, idx) in decisions" :key="idx" style="display: flex; gap: 8px; margin-bottom: 8px">
                  <el-input v-model="decisions[idx]" />
                  <el-button link type="danger" @click="decisions.splice(idx, 1)">删除</el-button>
                </div>
                <el-button size="small" @click="decisions.push('')">添加决议</el-button>
              </el-form-item>
            </el-form>
          </div>
          <el-empty v-else description="纪要生成中..." />
        </el-card>

        <el-card shadow="never">
          <template #header>
            <span>行动项 ({{ meeting.action_items?.length || 0 }})</span>
          </template>
          <el-table v-if="meeting.action_items?.length" :data="meeting.action_items" size="small">
            <el-table-column prop="title" label="标题" min-width="120" show-overflow-tooltip />
            <el-table-column prop="assignee" label="负责人" width="100" />
            <el-table-column prop="priority" label="优先级" width="80">
              <template #default="{ row }">
                <el-tag :type="priorityType(row.priority)" size="small">{{ row.priority }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="status" label="状态" width="100">
              <template #default="{ row }">
                <el-tag size="small">{{ actionStatusLabel(row.status) }}</el-tag>
              </template>
            </el-table-column>
          </el-table>
          <el-empty v-else description="暂无行动项" />
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { meetingApi } from '@/api'

const route = useRoute()
const meeting = ref(null)
const statusInfo = ref(null)
const saving = ref(false)
const reprocessing = ref(false)
let pollTimer = null

const minutesForm = reactive({ summary: '' })
const topics = ref([])
const decisions = ref([])

const isProcessing = computed(() =>
  meeting.value?.status === 'processing' || meeting.value?.status === 'draft'
)

const progressStatus = computed(() => {
  if (meeting.value?.status === 'failed') return 'exception'
  if (meeting.value?.status === 'done') return 'success'
  return undefined
})

const failureMessage = computed(() => {
  if (statusInfo.value?.error_message) return statusInfo.value.error_message
  const failedJob = statusInfo.value?.jobs?.find((j) => j.status === 'failed')
  return failedJob?.error_message || '未知错误，请查看后端日志'
})

const segments = computed(() => {
  try {
    return JSON.parse(meeting.value?.transcript?.segments_json || '[]')
  } catch {
    return []
  }
})

function statusType(s) {
  const map = { processing: 'warning', done: 'success', failed: 'danger' }
  return map[s] || 'info'
}

function statusLabel(s) {
  const map = { processing: '处理中', done: '已完成', failed: '失败' }
  return map[s] || s
}

function priorityType(p) {
  const map = { high: 'danger', medium: 'warning', low: 'info' }
  return map[p] || 'info'
}

function actionStatusLabel(s) {
  const map = { open: '待办', in_progress: '进行中', done: '已完成', cancelled: '已取消' }
  return map[s] || s
}

function formatSeconds(sec) {
  const m = Math.floor(sec / 60)
  const s = Math.floor(sec % 60)
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
}

function syncMinutesForm() {
  if (!meeting.value?.minutes) return
  minutesForm.summary = meeting.value.minutes.summary || ''
  try {
    topics.value = JSON.parse(meeting.value.minutes.topics_json || '[]')
  } catch {
    topics.value = []
  }
  try {
    decisions.value = JSON.parse(meeting.value.minutes.decisions_json || '[]')
  } catch {
    decisions.value = []
  }
}

async function loadMeeting() {
  const id = route.params.id
  const { data } = await meetingApi.get(id)
  meeting.value = data
  syncMinutesForm()
}

async function loadStatus() {
  const id = route.params.id
  const { data } = await meetingApi.getStatus(id)
  statusInfo.value = data
  if (data.status !== meeting.value?.status) {
    await loadMeeting()
  }
}

function startPolling() {
  pollTimer = setInterval(async () => {
    if (!isProcessing.value) {
      clearInterval(pollTimer)
      return
    }
    try {
      await loadStatus()
      if (!isProcessing.value) {
        clearInterval(pollTimer)
      }
    } catch {
      // ignore poll errors
    }
  }, 3000)
}

async function saveMinutes() {
  saving.value = true
  try {
    await meetingApi.updateMinutes(route.params.id, {
      summary: minutesForm.summary,
      topics_json: JSON.stringify(topics.value),
      decisions_json: JSON.stringify(decisions.value),
      is_final: true
    })
    ElMessage.success('保存成功')
    await loadMeeting()
  } catch (e) {
    ElMessage.error(e.message)
  } finally {
    saving.value = false
  }
}

async function handleExport(format) {
  window.open(`/api/v1/meetings/${route.params.id}/export?format=${format}`, '_blank')
}

async function handleReprocess() {
  reprocessing.value = true
  try {
    await meetingApi.reprocess(route.params.id)
    ElMessage.success('已重新提交提取任务')
    await loadMeeting()
    startPolling()
  } catch (e) {
    ElMessage.error(e.message)
  } finally {
    reprocessing.value = false
  }
}

onMounted(async () => {
  try {
    await loadMeeting()
    await loadStatus()
    if (isProcessing.value) startPolling()
  } catch (e) {
    ElMessage.error(e.message)
  }
})

onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
})
</script>

<style scoped>
.header-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.progress-section {
  padding: 8px 0;
}

.progress-label {
  margin-bottom: 12px;
  color: #606266;
}

.error-msg {
  margin-top: 12px;
  color: #f56c6c;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.topic-item {
  margin-bottom: 12px;
  padding-bottom: 12px;
  border-bottom: 1px solid #ebeef5;
}

.transcript-list {
  max-height: 600px;
  overflow-y: auto;
}

.transcript-plain {
  white-space: pre-wrap;
  line-height: 1.8;
}
</style>
