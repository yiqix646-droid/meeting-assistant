<template>
  <div class="page-container">
    <div class="page-header">
      <h1 class="page-title">行动项看板</h1>
    </div>

    <el-card shadow="never">
      <div class="filter-bar">
        <el-select v-model="status" placeholder="状态筛选" clearable style="width: 160px" @change="loadData">
          <el-option label="待办" value="open" />
          <el-option label="进行中" value="in_progress" />
          <el-option label="已完成" value="done" />
          <el-option label="已取消" value="cancelled" />
        </el-select>
        <el-button @click="loadData">刷新</el-button>
      </div>

      <el-table v-loading="loading" :data="items" stripe style="width: 100%; margin-top: 16px">
        <el-table-column prop="title" label="行动项" min-width="180" show-overflow-tooltip />
        <el-table-column label="所属会议" min-width="150">
          <template #default="{ row }">
            <el-button link type="primary" @click="$router.push(`/meetings/${row.meeting_id}`)">
              {{ row.meeting?.title || `会议 #${row.meeting_id}` }}
            </el-button>
          </template>
        </el-table-column>
        <el-table-column label="负责人" width="160">
          <template #default="{ row }">
            <el-input
              v-model="row.assignee"
              size="small"
              @blur="updateItem(row, { assignee: row.assignee })"
            />
          </template>
        </el-table-column>
        <el-table-column label="截止日期" width="180">
          <template #default="{ row }">
            <el-date-picker
              v-model="row.due_date"
              type="date"
              size="small"
              value-format="YYYY-MM-DD"
              placeholder="选择日期"
              style="width: 140px"
              @change="(val) => updateItem(row, { due_date: val })"
            />
          </template>
        </el-table-column>
        <el-table-column label="优先级" width="120">
          <template #default="{ row }">
            <el-select
              v-model="row.priority"
              size="small"
              @change="(val) => updateItem(row, { priority: val })"
            >
              <el-option label="高" value="high" />
              <el-option label="中" value="medium" />
              <el-option label="低" value="low" />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="140">
          <template #default="{ row }">
            <el-select
              v-model="row.status"
              size="small"
              @change="(val) => updateItem(row, { status: val })"
            >
              <el-option label="待办" value="open" />
              <el-option label="进行中" value="in_progress" />
              <el-option label="已完成" value="done" />
              <el-option label="已取消" value="cancelled" />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column prop="description" label="说明" min-width="200" show-overflow-tooltip />
      </el-table>

      <div class="pagination">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[10, 20, 50]"
          layout="total, sizes, prev, pager, next"
          @change="loadData"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { actionItemApi } from '@/api'

const loading = ref(false)
const items = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const status = ref('')

async function loadData() {
  loading.value = true
  try {
    const { data } = await actionItemApi.list({
      page: page.value,
      page_size: pageSize.value,
      status: status.value || undefined
    })
    items.value = (data.data || []).map((item) => ({
      ...item,
      due_date: item.due_date ? item.due_date.split('T')[0] : null
    }))
    total.value = data.total || 0
  } catch (e) {
    ElMessage.error(e.message)
  } finally {
    loading.value = false
  }
}

async function updateItem(row, fields) {
  try {
    await actionItemApi.update(row.id, fields)
    ElMessage.success('已更新')
  } catch (e) {
    ElMessage.error(e.message)
    loadData()
  }
}

onMounted(loadData)
</script>

<style scoped>
.filter-bar {
  display: flex;
  gap: 12px;
  align-items: center;
}

.pagination {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
</style>
