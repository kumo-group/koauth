<template>
  <div>
    <div class="kma-search-box pb-4">
      <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
        <el-radio-group v-model="filters.view" @change="changeView">
          <el-radio-button value="related">与我相关</el-radio-button>
          <el-radio-button value="management">管理视角</el-radio-button>
        </el-radio-group>
        <el-button :loading="loading" title="刷新" circle @click="load">
          <svg-icon icon="lucide:refresh-cw" class="h-4 w-4" />
        </el-button>
      </div>
      <el-form :inline="true" :model="filters" @keyup.enter="search">
        <el-form-item label="关键字">
          <el-input v-model="filters.keyword" clearable placeholder="编号或标题" />
        </el-form-item>
        <el-form-item label="流程">
          <el-select v-model="filters.flowUUID" class="w-48" clearable filterable>
            <el-option v-for="flow in flows" :key="flow.uuid" :label="flow.name" :value="flow.uuid" />
          </el-select>
        </el-form-item>
        <el-form-item label="发起人 ID">
          <el-input-number v-model="filters.starterID" :min="0" controls-position="right" />
        </el-form-item>
        <el-form-item label="部门 ID">
          <el-input-number v-model="filters.deptID" :min="0" controls-position="right" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="filters.status" class="w-32" clearable>
            <el-option v-for="option in workStatusOptions" :key="option.value" :label="option.label" :value="option.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="紧急程度">
          <el-select v-model="filters.urgency" class="w-32" clearable>
            <el-option label="普通" value="normal" />
            <el-option label="紧急" value="high" />
            <el-option label="特急" value="urgent" />
          </el-select>
        </el-form-item>
        <el-form-item label="当前节点">
          <el-input v-model="filters.currentNodeID" clearable />
        </el-form-item>
        <el-form-item label="发起时间">
          <el-date-picker
            v-model="filters.timeRange"
            type="datetimerange"
            value-format="YYYY-MM-DDTHH:mm:ssZ"
            start-placeholder="开始时间"
            end-placeholder="结束时间"
          />
        </el-form-item>
        <el-form-item>
          <el-checkbox v-model="filters.onlyOverdue">仅看超时</el-checkbox>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="loading" @click="search">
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
      <el-alert
        v-if="filters.view === 'management'"
        class="mb-4"
        type="info"
        :closable="false"
        title="管理视角只返回具有对象查看权限且处于本人数据范围内的实例"
      />
      <el-alert v-if="error" class="mb-4" type="error" :closable="false" :title="error" />
      <el-skeleton v-if="loading && !loaded" :rows="8" animated />
      <el-empty v-else-if="!list.length" description="没有符合条件的流程实例" />
      <el-table v-else :data="list" :row-key="rowKey" @row-click="openDetail">
        <el-table-column label="编号 / 标题" min-width="230" show-overflow-tooltip>
          <template #default="{ row }">
            <div class="font-medium">{{ workOf(row).title || '-' }}</div>
            <div class="mt-1 text-xs text-[var(--el-text-color-secondary)]">{{ workOf(row).serialNo || workOf(row).workUUID || '-' }}</div>
          </template>
        </el-table-column>
        <el-table-column label="流程 / 版本" min-width="180">
          <template #default="{ row }">
            <div>{{ row.flowName || workOf(row).workType || '-' }}</div>
            <div class="mt-1 text-xs text-[var(--el-text-color-secondary)]">版本 #{{ workOf(row).flowVersionID || 0 }}</div>
          </template>
        </el-table-column>
        <el-table-column label="发起人 / 部门" width="150">
          <template #default="{ row }">#{{ workOf(row).starter || '-' }} / #{{ workOf(row).deptId || '-' }}</template>
        </el-table-column>
        <el-table-column label="当前节点" min-width="160" show-overflow-tooltip>
          <template #default="{ row }">{{ currentNodes(workOf(row).currentNodeIDs) }}</template>
        </el-table-column>
        <el-table-column label="状态" width="105">
          <template #default="{ row }">
            <el-tag :type="metaOf(workStatusMeta, workOf(row).status).type" effect="plain">
              {{ metaOf(workStatusMeta, workOf(row).status).label }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="紧急度" width="95">
          <template #default="{ row }">
            <el-tag :type="metaOf(urgencyMeta, workOf(row).urgency).type" effect="plain">
              {{ metaOf(urgencyMeta, workOf(row).urgency).label }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="发起 / 完成时间" min-width="180">
          <template #default="{ row }">
            <div>{{ formatFlowTime(workOf(row).CreatedAt) }}</div>
            <div class="mt-1 text-xs text-[var(--el-text-color-secondary)]">{{ formatFlowTime(workOf(row).finishedAt) }}</div>
          </template>
        </el-table-column>
        <el-table-column label="操作" fixed="right" width="210" align="right">
          <template #default="{ row }">
            <el-button type="primary" link @click.stop="openDetail(row)">详情</el-button>
            <el-button
              v-if="btnAuth.flowWorkUrge && hasRowAction(row, 'urge')"
              type="primary"
              link
              :loading="isWorkActioning(row, 'urge')"
              :disabled="Boolean(actioningWork)"
              @click.stop="runWorkAction(row, 'urge')"
            >催办</el-button>
            <el-button
              v-if="filters.view === 'management' && btnAuth.flowWorkCancel && hasRowAction(row, 'cancel')"
              type="danger"
              link
              :loading="isWorkActioning(row, 'cancel')"
              :disabled="Boolean(actioningWork)"
              @click.stop="runWorkAction(row, 'cancel')"
            >终止</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div v-if="list.length" class="kma-pagination">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          layout="total, sizes, prev, pager, next, jumper"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          @current-change="load"
          @size-change="handleSizeChange"
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRouter } from 'vue-router'
import { useBtnAuth } from '@/utils/btnAuth'
import { cancelWork, getWorkFlowOptions, getWorkList, urgeWork } from '@/plugin/flow/api/work'
import { formatFlowTime, metaOf, urgencyMeta, workStatusMeta } from '@/plugin/flow/utils/labels'

defineOptions({ name: 'FlowWork' })

const router = useRouter()
const btnAuth = useBtnAuth()
const loading = ref(false)
const loaded = ref(false)
const error = ref('')
const actioningWork = ref('')
const list = ref([])
const flows = ref([])
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const filters = reactive({
  view: 'related',
  keyword: '',
  flowUUID: '',
  starterID: 0,
  deptID: 0,
  status: '',
  urgency: '',
  currentNodeID: '',
  onlyOverdue: false,
  timeRange: []
})
const workStatusOptions = computed(() => Object.entries(workStatusMeta).map(
  ([value, meta]) => ({ value, label: meta.label })
))

const workOf = (row) => row?.work || {}
const rowKey = (row) => workOf(row).workUUID || row?.ID
const hasRowAction = (row, action) => (row?.allowedActions || []).some((candidate) => candidate.action === action)
const isWorkActioning = (row, action) => actioningWork.value === `${workOf(row).workUUID}:${action}`

const currentNodes = (value) => {
  if (Array.isArray(value)) return value.join('、') || '-'
  if (!value) return '-'
  if (typeof value !== 'string') return String(value)
  try {
    const parsed = JSON.parse(value)
    return Array.isArray(parsed) ? parsed.join('、') || '-' : value
  } catch (_) {
    return value
  }
}

const loadFlows = async () => {
  const res = await getWorkFlowOptions({ view: filters.view })
  if (res.code === 0) flows.value = res.data || []
}

const load = async () => {
  loading.value = true
  error.value = ''
  try {
    const res = await getWorkList({
      page: page.value,
      pageSize: pageSize.value,
      ...filters,
      flowUUID: filters.flowUUID || undefined,
      starterID: filters.starterID || undefined,
      deptID: filters.deptID || undefined,
      startAt: filters.timeRange?.[0],
      endAt: filters.timeRange?.[1],
      timeRange: undefined
    })
    if (res.code !== 0) {
      error.value = res.msg || '实例列表加载失败'
      return
    }
    list.value = res.data?.list || []
    total.value = res.data?.total || 0
    page.value = res.data?.page || page.value
    pageSize.value = res.data?.pageSize || pageSize.value
    loaded.value = true
  } catch (loadError) {
    error.value = loadError?.message || '实例列表加载失败'
  } finally {
    loading.value = false
  }
}

const search = () => {
  page.value = 1
  return load()
}

const changeView = async () => {
  filters.flowUUID = ''
  await Promise.all([search(), loadFlows()])
}

const reset = () => {
  const view = filters.view
  Object.assign(filters, {
    view,
    keyword: '', flowUUID: '', starterID: 0, deptID: 0, status: '', urgency: '',
    currentNodeID: '', onlyOverdue: false, timeRange: []
  })
  search()
}

const handleSizeChange = () => {
  page.value = 1
  load()
}

const openDetail = (row) => {
  const workUUID = workOf(row).workUUID
  if (!workUUID) return
  router.push({ name: 'flowWorkDetail', params: { workUUID }, query: { from: 'work' } })
}

const runWorkAction = async (row, action) => {
  const work = workOf(row)
  const actionKey = `${work.workUUID}:${action}`
  if (!work.workUUID || actioningWork.value) return
  actioningWork.value = actionKey
  try {
    if (action === 'cancel') {
      await ElMessageBox.confirm('终止后实例不能继续办理，确认继续吗？', '终止流程', { type: 'warning' })
    }
    const api = action === 'cancel' ? cancelWork : urgeWork
    const res = await api({ workUUID: work.workUUID })
    if (res.code !== 0) return
    ElMessage.success(action === 'cancel' ? '流程已终止' : '催办已发送')
    await load()
  } catch (error) {
    if (error !== 'cancel' && error !== 'close') throw error
  } finally {
    actioningWork.value = ''
  }
}

Promise.all([load(), loadFlows()])
</script>
