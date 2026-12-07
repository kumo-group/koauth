<template>
  <div>
    <div class="kma-search-box pb-4">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div class="flex min-w-0 items-start gap-3">
          <el-button title="返回" circle @click="goBack">
            <svg-icon icon="lucide:arrow-left" class="h-4 w-4" />
          </el-button>
          <div class="min-w-0">
            <div class="truncate text-lg font-medium text-[var(--el-text-color-primary)]">
              {{ work.title || '实例详情' }}
            </div>
            <div class="mt-1 text-sm text-[var(--el-text-color-secondary)]">
              {{ work.serialNo || work.workUUID || route.params.workUUID }}
            </div>
          </div>
        </div>
        <div v-if="visibleActionGroups.length" class="flex flex-wrap justify-end gap-2">
          <div
            v-for="group in visibleActionGroups"
            :key="group.action"
            class="flex items-center"
          >
            <el-button
              v-if="group.items.length === 1"
              class="!m-0"
              :type="actionType(group.action)"
              :loading="actionGroupLoading(group)"
              @click="runAction(group.items[0])"
            >
              <svg-icon :icon="actionIcon(group.action)" class="mr-1 h-4 w-4" />
              {{ actionLabel(group.action) }}
            </el-button>
            <el-dropdown
              v-else
              trigger="click"
              :disabled="Boolean(actingKey)"
              @command="runAction"
            >
              <el-button
                class="!m-0"
                :type="actionType(group.action)"
                :loading="actionGroupLoading(group)"
              >
                <svg-icon :icon="actionIcon(group.action)" class="mr-1 h-4 w-4" />
                {{ actionLabel(group.action) }}
                <svg-icon icon="lucide:chevron-down" class="ml-1 h-3.5 w-3.5" />
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item
                    v-for="item in group.items"
                    :key="`${item.action}:${item.taskID || 0}`"
                    :command="item"
                  >
                    {{ actionTargetLabel(item) }}
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </div>
      </div>
    </div>

    <el-alert v-if="error" class="mb-4" type="error" :closable="false" :title="error">
      <template #default>
        <el-button type="danger" link @click="load">重新加载</el-button>
      </template>
    </el-alert>
    <el-skeleton v-if="loading && !loaded" :rows="10" animated />
    <template v-else-if="loaded">
      <div class="kma-table-box mb-4">
        <el-descriptions :column="4" border class="max-lg:[&_.el-descriptions__body]:overflow-x-auto">
          <el-descriptions-item label="流程">{{ detail.flow?.name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="版本">#{{ work.flowVersionID || 0 }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="metaOf(workStatusMeta, work.status).type" effect="plain">
              {{ metaOf(workStatusMeta, work.status).label }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="紧急度">
            <el-tag :type="metaOf(urgencyMeta, work.urgency).type" effect="plain">
              {{ metaOf(urgencyMeta, work.urgency).label }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="发起人">#{{ work.starter || '-' }}</el-descriptions-item>
          <el-descriptions-item label="归属部门">#{{ work.deptId || '-' }}</el-descriptions-item>
          <el-descriptions-item label="发起时间">{{ formatFlowTime(work.CreatedAt) }}</el-descriptions-item>
          <el-descriptions-item label="完成时间">{{ formatFlowTime(work.finishedAt) }}</el-descriptions-item>
          <el-descriptions-item label="业务对象" :span="2">
            {{ work.bizType && work.bizID ? `${work.bizType} / ${work.bizID}` : '-' }}
          </el-descriptions-item>
          <el-descriptions-item label="到期时间" :span="2">{{ formatFlowTime(work.dueAt) }}</el-descriptions-item>
        </el-descriptions>
      </div>

      <div class="kma-table-box">
        <el-tabs v-model="activeTab">
          <el-tab-pane label="表单快照" name="form">
            <div class="pt-4">
              <div class="mb-4">
                <div class="mb-2 text-sm font-medium">实例当前数据</div>
                <el-empty v-if="!currentDataEntries.length" description="暂无实例表单数据" :image-size="72" />
                <SnapshotDescriptions v-else :entries="currentDataEntries" />
              </div>
              <el-collapse>
                <el-collapse-item
                  v-for="step in detail.steps || []"
                  :key="step.ID"
                  :name="step.ID"
                >
                  <template #title>
                    <span class="mr-2 font-medium">{{ step.nodeTitle || step.nodeID }}</span>
                    <el-tag size="small" effect="plain">第 {{ step.round || 1 }} 轮</el-tag>
                  </template>
                  <el-empty v-if="!snapshotEntries(step).length" description="该步骤没有提交数据" :image-size="60" />
                  <SnapshotDescriptions v-else :entries="snapshotEntries(step)" />
                </el-collapse-item>
              </el-collapse>
            </div>
          </el-tab-pane>

          <el-tab-pane label="流转时间轴" name="timeline">
            <div class="pt-4">
              <el-empty v-if="!timeline.length" description="暂无流转记录" />
              <el-timeline v-else>
                <el-timeline-item
                  v-for="item in timeline"
                  :key="item.id"
                  :timestamp="formatFlowTime(item.createdAt)"
                  placement="top"
                  :type="timelineType(item.action)"
                >
                  <div class="flex items-start gap-3">
                    <svg-icon :icon="timelineIcon(item.action)" class="mt-0.5 h-4 w-4 shrink-0" />
                    <div class="min-w-0">
                      <div class="font-medium">{{ item.title || actionLabel(item.action) }}</div>
                      <div v-if="item.operatorID" class="mt-1 text-xs text-[var(--el-text-color-secondary)]">操作人 #{{ item.operatorID }}</div>
                      <div v-if="item.comment" class="mt-2 whitespace-pre-wrap text-sm">{{ item.comment }}</div>
                    </div>
                  </div>
                </el-timeline-item>
              </el-timeline>
            </div>
          </el-tab-pane>

          <el-tab-pane label="流程图" name="graph">
            <div class="pt-4">
              <GraphPreview :graph="detail.graph" />
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>
    </template>

    <TaskHandle ref="handleRef" @saved="load" />
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRoute, useRouter } from 'vue-router'
import { useBtnAuth } from '@/utils/btnAuth'
import { claimTask, markTaskRead } from '@/plugin/flow/api/task'
import { cancelWork, getWorkDetail, getWorkTimeline, urgeWork, withdrawWork } from '@/plugin/flow/api/work'
import TaskHandle from '@/plugin/flow/form/taskHandle.vue'
import GraphPreview from '@/plugin/flow/view/components/graph-preview.vue'
import SnapshotDescriptions from '@/plugin/flow/view/components/snapshot-descriptions.vue'
import { formatFlowTime, metaOf, urgencyMeta, workStatusMeta } from '@/plugin/flow/utils/labels'
import {
  buildCurrentDataEntries,
  buildStepSnapshotEntries
} from '@/plugin/flow/utils/snapshot-fields'
import {
  groupWorkActions,
  workActionTargetLabel
} from '@/plugin/flow/utils/work-actions'

defineOptions({ name: 'FlowWorkDetail' })

const route = useRoute()
const router = useRouter()
const btnAuth = useBtnAuth()
const handleRef = ref()
const loading = ref(false)
const loaded = ref(false)
const error = ref('')
const detail = ref({ work: {}, flow: {}, graph: {}, steps: [], tasks: [], runtimeForms: {}, allowedActions: [] })
const timeline = ref([])
const activeTab = ref('form')
const actingKey = ref('')
const work = computed(() => detail.value.work || {})
const allowedActions = computed(() => detail.value.allowedActions || [])
const currentDataEntries = computed(() => buildCurrentDataEntries(
  work.value.attr,
  detail.value.runtimeForms
))
const buttonByAction = {
  complete: 'flowTaskComplete',
  claim: 'flowTaskComplete',
  transfer: 'flowTaskTransfer',
  addSign: 'flowTaskAddSign',
  commentCc: 'flowTaskCommentCc',
  withdraw: 'flowWorkWithdraw',
  urge: 'flowWorkUrge',
  cancel: 'flowWorkCancel'
}
const visibleActions = computed(() => allowedActions.value.filter((item) => {
  const button = buttonByAction[item.action]
  return !button || Boolean(btnAuth[button])
}))
const visibleActionGroups = computed(() => groupWorkActions(visibleActions.value))

const snapshotEntries = (step) => buildStepSnapshotEntries(
  step.snapshotAttr,
  detail.value.runtimeForms?.[step.ID],
  detail.value.runtimeForms
)

const actionLabel = (action) => ({
  complete: '办理', claim: '抢占', transfer: '转办', addSign: '加签', markRead: '标记已阅',
  commentCc: '抄送留言', urge: '催办', withdraw: '撤回', cancel: '终止', submit: '提交',
  approve: '同意', reject: '驳回', rollback: '回退', read: '已阅', delegate: '委托',
  cc_comment: '抄送留言', notification_error: '任务通知异常',
  outcome_notification_error: '结果通知异常', timeout_error: '超时处理异常', system: '系统处理'
}[action] || action || '操作')
const actionIcon = (action) => ({
  complete: 'lucide:check', claim: 'lucide:hand', transfer: 'lucide:forward', addSign: 'lucide:user-plus',
  markRead: 'lucide:mail-open', commentCc: 'lucide:message-square', urge: 'lucide:bell-ring',
  withdraw: 'lucide:undo-2', cancel: 'lucide:circle-stop'
}[action] || 'lucide:activity')
const actionType = (action) => ({ withdraw: 'warning', cancel: 'danger', complete: 'primary' }[action] || '')
const actionKey = (action) => `${action.action}:${action.taskID || 0}`
const actionGroupLoading = (group) => group.items.some((item) => actingKey.value === actionKey(item))
const actionTargetLabel = (action) => workActionTargetLabel(
  action,
  detail.value.tasks,
  detail.value.steps
)
const timelineType = (action) => ({
  approve: 'success', complete: 'success', reject: 'danger', cancel: 'danger', notification_error: 'danger',
  outcome_notification_error: 'danger', timeout_error: 'danger', withdraw: 'warning', rollback: 'warning', urge: 'primary'
}[action] || 'primary')
const timelineIcon = (action) => ({
  approve: 'lucide:check-circle-2', reject: 'lucide:x-circle', rollback: 'lucide:undo-2',
  add_sign: 'lucide:user-plus', transfer: 'lucide:forward', delegate: 'lucide:users', cc: 'lucide:mail',
  cc_comment: 'lucide:message-square-text',
  urge: 'lucide:bell-ring', withdraw: 'lucide:undo-2', cancel: 'lucide:circle-stop',
  notification_error: 'lucide:triangle-alert', outcome_notification_error: 'lucide:triangle-alert',
  timeout_error: 'lucide:clock-alert'
}[action] || 'lucide:circle-dot')

const load = async () => {
  loading.value = true
  error.value = ''
  try {
    const params = { workUUID: route.params.workUUID }
    const [detailRes, timelineRes] = await Promise.all([getWorkDetail(params), getWorkTimeline(params)])
    if (detailRes.code !== 0) {
      error.value = detailRes.msg || '实例详情加载失败'
      return
    }
    detail.value = detailRes.data || detail.value
    timeline.value = timelineRes.code === 0 ? timelineRes.data || [] : []
    loaded.value = true
  } catch (loadError) {
    error.value = loadError?.message || '实例详情加载失败'
  } finally {
    loading.value = false
  }
}

const taskFor = (taskID) => detail.value.tasks?.find((item) => item.ID === taskID)

const runAction = async (action) => {
  const key = actionKey(action)
  if (actingKey.value) return
  if (['complete', 'transfer', 'addSign', 'commentCc'].includes(action.action)) {
    handleRef.value?.open(taskFor(action.taskID), action.action)
    return
  }
  actingKey.value = key
  try {
    let res
    if (action.action === 'claim') {
      res = await claimTask({ taskID: action.taskID })
    } else if (action.action === 'markRead') {
      res = await markTaskRead({ taskID: action.taskID })
    } else {
      if (['withdraw', 'cancel'].includes(action.action)) {
        try {
          await ElMessageBox.confirm(
            action.action === 'withdraw' ? '确认撤回该流程吗？' : '确认终止该流程吗？',
            actionLabel(action.action),
            { type: 'warning' }
          )
        } catch (_) {
          return
        }
      }
      const api = { urge: urgeWork, withdraw: withdrawWork, cancel: cancelWork }[action.action]
      if (!api) return
      res = await api({ workUUID: work.value.workUUID })
    }
    if (res?.code !== 0) return
    ElMessage.success(`${actionLabel(action.action)}成功`)
    await load()
  } finally {
    actingKey.value = ''
  }
}

const goBack = () => {
  if (globalThis.history.length > 1) router.back()
  else router.push({ name: 'flowWork' })
}

load()
</script>
