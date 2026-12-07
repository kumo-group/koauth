<template>
  <div>
    <div class="kma-search-box">
      <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
        <el-tabs v-model="activeTab" class="min-w-0 flex-1" @tab-change="handleTabChange">
          <el-tab-pane v-for="tab in tabs" :key="tab.key" :name="tab.key">
            <template #label>
              <span class="inline-flex items-center gap-2">
                {{ tab.label }}
                <el-badge
                  v-if="tab.countKey && counts[tab.countKey]"
                  :value="counts[tab.countKey]"
                  :max="99"
                />
              </span>
            </template>
          </el-tab-pane>
        </el-tabs>

      </div>

      <el-form :inline="true" :model="current.filters" @keyup.enter="search">
        <el-form-item label="关键字">
          <el-input v-model="current.filters.keyword" clearable placeholder="流程、编号或标题" />
        </el-form-item>
        <el-form-item label="发起人 ID">
          <el-input-number v-model="current.filters.starterID" :min="0" controls-position="right" />
        </el-form-item>
        <el-form-item label="紧急程度">
          <el-select v-model="current.filters.urgency" class="w-32" clearable>
            <el-option label="普通" value="normal" />
            <el-option label="紧急" value="high" />
            <el-option label="特急" value="urgent" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="current.filters.status" class="w-32" clearable>
            <el-option
              v-for="option in statusOptions"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="发起时间">
          <el-date-picker
            v-model="current.filters.timeRange"
            type="datetimerange"
            value-format="YYYY-MM-DDTHH:mm:ssZ"
            start-placeholder="开始时间"
            end-placeholder="结束时间"
          />
        </el-form-item>
        <el-form-item v-if="activeTab === 'todo'">
          <el-checkbox v-model="current.filters.onlyOverdue">仅看超时</el-checkbox>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="current.loading" @click="search">
            <svg-icon icon="lucide:search" class="mr-1 h-4 w-4" />
            查询
          </el-button>
          <el-button @click="reset">
            <svg-icon icon="lucide:rotate-ccw" class="mr-1 h-4 w-4" />
            重置
          </el-button>
          <el-button @click="router.push({ name: 'flowDelegation' })">
          <svg-icon icon="lucide:calendar-clock" class="mr-1 h-4 w-4" />
          委托设置
        </el-button>
        </el-form-item>
      </el-form>
    </div>

    <div class="kma-table-box">
      <el-alert
        v-if="current.error"
        class="mb-4"
        type="error"
        :closable="false"
        :title="current.error"
      >
        <template #default>
          <el-button type="danger" link @click="load(activeTab)">重新加载</el-button>
        </template>
      </el-alert>
      <el-skeleton v-if="current.loading && !current.loaded" :rows="8" animated />
      <el-empty v-else-if="!current.list.length" :description="emptyText" />
      <el-table
        v-else
        :data="current.list"
        :row-key="rowKey"
        @row-click="openDetail"
      >
        <el-table-column label="紧急度" width="92">
          <template #default="{ row }">
            <el-tag :type="metaOf(urgencyMeta, workOf(row).urgency).type" effect="plain">
              {{ metaOf(urgencyMeta, workOf(row).urgency).label }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="流程" prop="flowName" min-width="150">
          <template #default="{ row }">{{ row.flowName || workOf(row).workType || '-' }}</template>
        </el-table-column>
        <el-table-column label="编号 / 标题" min-width="220" show-overflow-tooltip>
          <template #default="{ row }">
            <div>{{ workOf(row).title || '-' }}</div>
            <div class="text-xs text-[var(--el-text-color-secondary)]">{{ workOf(row).serialNo || workOf(row).workUUID }}</div>
          </template>
        </el-table-column>
        <el-table-column v-if="activeTab !== 'started'" label="办理节点" min-width="150">
          <template #default="{ row }">{{ row.nodeTitle || '-' }}</template>
        </el-table-column>
        <el-table-column label="状态" width="110">
          <template #default="{ row }">
            <el-tag :type="workMeta(row).type" effect="plain">{{ workMeta(row).label }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="时间" min-width="170">
          <template #default="{ row }">
            {{ formatFlowTime(taskOf(row).finishedAt || taskOf(row).CreatedAt || workOf(row).CreatedAt) }}
          </template>
        </el-table-column>
        <el-table-column v-if="activeTab === 'todo'" label="时限" min-width="150">
          <template #default="{ row }">{{ dueText(taskOf(row).dueAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" fixed="right" min-width="320" @click.stop>
          <template #default="{ row }">
            <template v-if="activeTab === 'todo'">
              <el-button
                v-if="btnAuth.flowTaskComplete && hasRowAction(row, 'claim')"
                type="primary"
                link
                :loading="claimingTaskID === taskOf(row).ID"
                :disabled="claimingTaskID > 0"
                @click.stop="runClaim(row)"
              >抢占</el-button>
              <el-button
                v-if="btnAuth.flowTaskComplete && hasRowAction(row, 'complete')"
                type="primary"
                link
                @click.stop="handleRef.open(row, 'complete')"
              >办理</el-button>
              <el-button
                v-if="btnAuth.flowTaskTransfer && hasRowAction(row, 'transfer')"
                type="primary"
                link
                @click.stop="handleRef.open(row, 'transfer')"
              >转办</el-button>
              <el-button
                v-if="btnAuth.flowTaskAddSign && hasRowAction(row, 'addSign')"
                type="primary"
                link
                @click.stop="handleRef.open(row, 'addSign')"
              >加签</el-button>
            </template>
            <template v-else-if="activeTab === 'cc'">
              <el-button
                v-if="btnAuth.flowTaskCommentCc && hasRowAction(row, 'commentCc')"
                type="primary"
                link
                @click.stop="handleRef.open(row, 'commentCc')"
              >留言</el-button>
            </template>
            <template v-else-if="activeTab === 'started'">
              <el-button
                v-if="btnAuth.flowWorkUrge && hasRowAction(row, 'urge')"
                type="primary"
                link
                :loading="isWorkActioning(row, 'urge')"
                :disabled="Boolean(actioningWork)"
                @click.stop="runWorkAction(row, 'urge')"
              >催办</el-button>
              <el-button
                v-if="btnAuth.flowWorkWithdraw && hasRowAction(row, 'withdraw')"
                type="warning"
                link
                :loading="isWorkActioning(row, 'withdraw')"
                :disabled="Boolean(actioningWork)"
                @click.stop="runWorkAction(row, 'withdraw')"
              >撤回</el-button>
            </template>
            <el-button type="primary" link @click.stop="openDetail(row)">详情</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div v-if="current.list.length" class="kma-pagination">
        <el-pagination
          v-model:current-page="current.page"
          v-model:page-size="current.pageSize"
          layout="total, sizes, prev, pager, next, jumper"
          :page-sizes="[10, 20, 50, 100]"
          :total="current.total"
          @current-change="load(activeTab)"
          @size-change="handleSizeChange"
        />
      </div>
    </div>

    <TaskHandle ref="handleRef" @saved="handleSaved" />
  </div>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRouter } from 'vue-router'
import { useRouterStore } from '@/pinia/modules/router'
import { useBtnAuth } from '@/utils/btnAuth'
import {
  getMyCcList,
  getMyCount,
  getMyDoneList,
  getMyStartedList,
  getMyTodoList,
  claimTask,
  markTaskRead
} from '@/plugin/flow/api/task'
import { urgeWork, withdrawWork } from '@/plugin/flow/api/work'
import TaskHandle from '@/plugin/flow/form/taskHandle.vue'
import {
  formatFlowTime,
  metaOf,
  taskStatusMeta,
  urgencyMeta,
  workStatusMeta
} from '@/plugin/flow/utils/labels'

defineOptions({ name: 'FlowTodo' })

const router = useRouter()
const routerStore = useRouterStore()
const btnAuth = useBtnAuth()
const handleRef = ref()
const claimingTaskID = ref(0)
const actioningWork = ref('')
const activeTab = ref('todo')
const counts = reactive({ todo: 0, done: 0, ccUnread: 0, started: 0 })
const tabs = [
  { key: 'todo', label: '待办', countKey: 'todo' },
  { key: 'done', label: '已办' },
  { key: 'cc', label: '待阅', countKey: 'ccUnread' },
  { key: 'started', label: '我发起', countKey: 'started' }
]
const apiByTab = {
  todo: getMyTodoList,
  done: getMyDoneList,
  cc: getMyCcList,
  started: getMyStartedList
}

const createState = () => ({
  page: 1,
  pageSize: 10,
  total: 0,
  list: [],
  loading: false,
  loaded: false,
  error: '',
  filters: { keyword: '', starterID: 0, urgency: '', status: '', onlyOverdue: false, timeRange: [] }
})
const states = reactive({
  todo: createState(),
  done: createState(),
  cc: createState(),
  started: createState()
})
const current = computed(() => states[activeTab.value])
const emptyText = computed(() => ({
  todo: '当前没有待办任务',
  done: '还没有已办记录',
  cc: '当前没有待阅消息',
  started: '还没有发起流程'
}[activeTab.value]))
const statusOptions = computed(() => (
  activeTab.value === 'started'
    ? Object.entries(workStatusMeta).map(([value, meta]) => ({ value, label: meta.label }))
    : Object.entries(taskStatusMeta).map(([value, meta]) => ({ value, label: meta.label }))
))

const taskOf = (row) => row?.task || {}
const workOf = (row) => row?.work || row || {}
const rowKey = (row) => taskOf(row).ID || workOf(row).workUUID
const workMeta = (row) => metaOf(workStatusMeta, workOf(row).status)
const hasRowAction = (row, action) => (row?.allowedActions || []).some((candidate) => (
  candidate.action === action && (!candidate.taskID || candidate.taskID === taskOf(row).ID)
))
const isWorkActioning = (row, action) => actioningWork.value === `${workOf(row).workUUID}:${action}`

const dueText = (value) => {
  if (!value) return '无时限'
  const distance = new Date(value).getTime() - Date.now()
  const minutes = Math.ceil(Math.abs(distance) / 60000)
  if (distance < 0) return `已超时 ${minutes} 分钟`
  if (minutes < 60) return `剩余 ${minutes} 分钟`
  return `剩余 ${Math.ceil(minutes / 60)} 小时`
}

const findMenu = (items, name) => {
  for (const item of items || []) {
    if (item.name === name) return item
    const nested = findMenu(item.children, name)
    if (nested) return nested
  }
}

const loadCounts = async () => {
  const res = await getMyCount()
  if (res.code !== 0) return
  Object.assign(counts, res.data || {})
  const menu = findMenu(routerStore.rootMenus, 'flowTodo')
  if (menu?.meta) {
    menu.meta.badge = counts.todo > 0 ? String(counts.todo) : ''
    menu.meta.badgeType = 'danger'
  }
}

const load = async (tab = activeTab.value) => {
  const state = states[tab]
  state.loading = true
  state.error = ''
  try {
    const { timeRange, ...filters } = state.filters
    const res = await apiByTab[tab]({
      page: state.page,
      pageSize: state.pageSize,
      ...filters,
      starterID: state.filters.starterID || undefined,
      startAt: timeRange?.[0],
      endAt: timeRange?.[1]
    })
    if (res.code !== 0) {
      state.error = res.msg || '列表加载失败'
      return
    }
    state.list = res.data?.list || []
    state.total = res.data?.total || 0
    state.page = res.data?.page || state.page
    state.pageSize = res.data?.pageSize || state.pageSize
    state.loaded = true
  } catch (error) {
    state.error = error?.message || '列表加载失败'
  } finally {
    state.loading = false
  }
}

const search = () => {
  current.value.page = 1
  load(activeTab.value)
}

const reset = () => {
  current.value.filters = {
    keyword: '',
    starterID: 0,
    urgency: '',
    status: '',
    onlyOverdue: false,
    timeRange: []
  }
  search()
}

const handleSizeChange = () => {
  current.value.page = 1
  load(activeTab.value)
}

const handleTabChange = (tab) => {
  if (!states[tab].loaded) load(tab)
}

const openDetail = async (row) => {
  const task = taskOf(row)
  if (activeTab.value === 'cc' && hasRowAction(row, 'markRead')) {
    const res = await markTaskRead({ taskID: task.ID })
    if (res.code === 0) {
      task.status = 'done'
      await loadCounts()
    }
  }
  router.push({ name: 'flowWorkDetail', params: { workUUID: workOf(row).workUUID } })
}

const runClaim = async (row) => {
  const taskID = taskOf(row).ID
  if (!taskID || claimingTaskID.value) return
  claimingTaskID.value = taskID
  try {
    const res = await claimTask({ taskID })
    if (res.code !== 0) return
    ElMessage.success('任务抢占成功')
    await Promise.all([load('todo'), loadCounts()])
  } finally {
    claimingTaskID.value = 0
  }
}

const runWorkAction = async (row, action) => {
  const work = workOf(row)
  const actionKey = `${work.workUUID}:${action}`
  if (!work.workUUID || actioningWork.value) return
  actioningWork.value = actionKey
  try {
    if (action === 'withdraw') {
      await ElMessageBox.confirm('撤回后该实例将停止流转，确认继续吗？', '撤回流程', { type: 'warning' })
    }
    const api = action === 'withdraw' ? withdrawWork : urgeWork
    const res = await api({ workUUID: work.workUUID })
    if (res.code !== 0) return
    ElMessage.success(action === 'withdraw' ? '流程已撤回' : '催办已发送')
    await Promise.all([load(activeTab.value), loadCounts()])
  } catch (error) {
    if (error !== 'cancel' && error !== 'close') throw error
  } finally {
    actioningWork.value = ''
  }
}

const handleSaved = async () => {
  await Promise.all([load(activeTab.value), loadCounts()])
}

Promise.all([load('todo'), loadCounts()])
</script>
