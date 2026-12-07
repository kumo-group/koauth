<template>
  <div>
    <div class="kma-search-box">
      <el-tabs v-model="activeScope" @tab-change="handleScopeChange">
        <el-tab-pane label="定义问题" name="graph" />
        <el-tab-pane label="运行问题" name="runtime" />
      </el-tabs>
      <el-form class="pt-4" :inline="true" :model="current.filters" @keyup.enter="search">
        <el-form-item label="流程 UUID">
          <el-input v-model="current.filters.flowUUID" clearable placeholder="全部流程" />
        </el-form-item>
        <el-form-item label="级别">
          <el-select v-model="current.filters.level" class="w-32" clearable>
            <el-option label="错误" value="error" />
            <el-option label="警告" value="warning" />
          </el-select>
        </el-form-item>
        <el-form-item label="问题类型">
          <el-select v-model="current.filters.type" class="w-52" clearable filterable>
            <el-option
              v-for="option in issueTypes[activeScope]"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="关键字">
          <el-input v-model="current.filters.keyword" clearable placeholder="流程或问题描述" />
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
        </el-form-item>
      </el-form>
    </div>

    <div class="kma-table-box">
      <div class="mb-4 flex items-center justify-between gap-3">
        <div class="text-base font-medium">{{ activeScope === 'graph' ? '流程定义体检' : '流程运行体检' }}</div>
        <el-button circle title="刷新" :loading="current.loading" @click="load(activeScope)">
          <svg-icon icon="lucide:refresh-cw" class="h-4 w-4" />
        </el-button>
      </div>
      <el-alert
        v-if="current.error"
        class="mb-4"
        type="error"
        :closable="false"
        :title="current.error"
      />
      <el-skeleton v-if="current.loading && !current.loaded" :rows="7" animated />
      <el-empty v-else-if="!current.list.length" description="当前范围没有发现问题" />
      <el-table v-else :data="current.list" row-key="id">
        <el-table-column label="级别" width="90">
          <template #default="{ row }">
            <el-tag :type="row.level === 'error' ? 'danger' : 'warning'" effect="plain">
              {{ row.level === 'error' ? '错误' : '警告' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="流程" prop="flowName" min-width="170" show-overflow-tooltip />
        <el-table-column label="类型" width="180">
          <template #default="{ row }">{{ issueTypeLabel(row.type) }}</template>
        </el-table-column>
        <el-table-column label="问题" prop="message" min-width="300" show-overflow-tooltip />
        <el-table-column label="定位信息" min-width="190" show-overflow-tooltip>
          <template #default="{ row }">
            {{ row.nodeID ? `节点 ${row.nodeID}` : row.workUUID ? `实例 ${row.workUUID}` : '-' }}
          </template>
        </el-table-column>
        <el-table-column label="操作" fixed="right" width="190">
          <template #default="{ row }">
            <el-button type="primary" link @click="locate(row)">定位</el-button>
            <el-button
              v-if="row.retryable && btnAuth.flowNotifyRetry"
              type="warning"
              link
              :loading="retryingNotificationKey === notificationKey(row)"
              :disabled="Boolean(retryingNotificationKey)"
              @click="retry(row)"
            >重新补偿</el-button>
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
          @current-change="load(activeScope)"
          @size-change="handleSizeChange"
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useRoute, useRouter } from 'vue-router'
import { useBtnAuth } from '@/utils/btnAuth'
import { getGraphIssues, getRuntimeIssues, retryNotification } from '@/plugin/flow/api/checkup'

defineOptions({ name: 'FlowCheckup' })

const route = useRoute()
const router = useRouter()
const btnAuth = useBtnAuth()
const activeScope = ref(route.query.scope === 'runtime' ? 'runtime' : 'graph')
const retryingNotificationKey = ref('')
const issueTypes = {
  graph: [
    { value: 'missing_draft', label: '缺少草稿' },
    { value: 'invalid_snapshot', label: '快照无效' },
    { value: 'invalid_form_reference', label: '表单引用无效' },
    { value: 'no_assignee', label: '办理人缺失' },
    { value: 'default_admin_assignee', label: '默认管理角色占位' },
    { value: 'dangling_edge', label: '悬空连线' },
    { value: 'no_outgoing', label: '节点没有出口' },
    { value: 'unreachable_node', label: '节点不可达' }
  ],
  runtime: [
    { value: 'notification_failed', label: '通知最终失败' },
    { value: 'notification_lease_expired', label: '通知租约过期' },
    { value: 'work_notification_failed', label: '结果通知最终失败' },
    { value: 'work_notification_lease_expired', label: '结果通知租约过期' },
    { value: 'timeout_action_failed', label: '超时动作失败' },
    { value: 'timeout_lease_expired', label: '超时租约过期' },
    { value: 'overdue_task', label: '任务超时' },
    { value: 'stalled_work', label: '实例停滞' }
  ]
}

const createState = () => ({
  page: 1,
  pageSize: 10,
  total: 0,
  list: [],
  loading: false,
  loaded: false,
  error: '',
  filters: { flowUUID: route.query.flowUUID || '', level: '', type: '', keyword: '' }
})
const states = reactive({ graph: createState(), runtime: createState() })
const current = computed(() => states[activeScope.value])

const load = async (scope = activeScope.value) => {
  const state = states[scope]
  state.loading = true
  state.error = ''
  try {
    const api = scope === 'graph' ? getGraphIssues : getRuntimeIssues
    const res = await api({
      page: state.page,
      pageSize: state.pageSize,
      ...state.filters,
      flowUUID: state.filters.flowUUID || undefined
    })
    if (res.code !== 0) {
      state.error = res.msg || '体检结果加载失败'
      return
    }
    state.list = res.data?.list || []
    state.total = res.data?.total || 0
    state.page = res.data?.page || state.page
    state.pageSize = res.data?.pageSize || state.pageSize
    state.loaded = true
  } catch (loadError) {
    state.error = loadError?.message || '体检结果加载失败'
  } finally {
    state.loading = false
  }
}

const search = () => {
  current.value.page = 1
  load(activeScope.value)
}
const reset = () => {
  current.value.filters = { flowUUID: '', level: '', type: '', keyword: '' }
  search()
}
const handleScopeChange = (scope) => {
  router.replace({ query: { ...route.query, scope } })
  if (!states[scope].loaded) load(scope)
}
const handleSizeChange = () => {
  current.value.page = 1
  load(activeScope.value)
}
const issueTypeLabel = (value) => {
  const options = [...issueTypes.graph, ...issueTypes.runtime]
  return options.find((option) => option.value === value)?.label || value
}

const locate = (row) => {
  if (row.scope === 'graph') {
    router.push({
      name: 'flowDefinitionDesigner',
      params: { uuid: row.flowUUID },
      query: row.nodeID ? { focusNode: row.nodeID } : {}
    })
    return
  }
  router.push({ name: 'flowWorkDetail', params: { workUUID: row.workUUID } })
}

const notificationKey = (row) => row.taskID ? `task:${row.taskID}` : `work:${row.workUUID}`
const retry = async (row) => {
  if (retryingNotificationKey.value) return
  retryingNotificationKey.value = notificationKey(row)
  try {
    const res = await retryNotification({
      taskID: row.taskID || undefined,
      workUUID: row.taskID ? undefined : row.workUUID
    })
    if (res.code !== 0) return
    ElMessage.success('通知已重置为待补偿')
    await load('runtime')
  } finally {
    retryingNotificationKey.value = ''
  }
}

load(activeScope.value)
</script>
