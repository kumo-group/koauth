<template>
  <div>
    <div class="kma-table-box">
      <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div>
          <div class="text-base font-medium">委托设置</div>
          <div class="mt-1 text-sm text-[var(--el-text-color-secondary)]">
            规则仅在人工任务激活时生效，已经生成的任务不会随规则修改而变化
          </div>
        </div>
        <div class="flex gap-2">
          <el-button type="primary" :disabled="Boolean(actioningRule)" @click="editorRef.open()">
            <svg-icon icon="lucide:plus" class="mr-1 h-4 w-4" />
            新增委托
          </el-button>
          <el-button circle title="刷新" :loading="loading" @click="load">
            <svg-icon icon="lucide:refresh-cw" class="h-4 w-4" />
          </el-button>
        </div>
      </div>

      <el-alert
        v-if="error"
        class="mb-4"
        type="error"
        :closable="false"
        :title="error"
      />
      <el-skeleton v-if="loading && !loaded" :rows="6" animated />
      <el-empty v-else-if="!rules.length" description="还没有委托规则" />
      <el-table v-else :data="rules" row-key="ID">
        <el-table-column label="受托人" min-width="150">
          <template #default="{ row }">用户 #{{ row.delegateUserID }}</template>
        </el-table-column>
        <el-table-column label="适用流程" min-width="190" show-overflow-tooltip>
          <template #default="{ row }">{{ flowName(row.flowUUID) }}</template>
        </el-table-column>
        <el-table-column label="生效时间" min-width="330">
          <template #default="{ row }">
            {{ formatFlowTime(row.startAt) }} 至 {{ formatFlowTime(row.endAt) }}
          </template>
        </el-table-column>
        <el-table-column label="状态" width="110">
          <template #default="{ row }">
            <el-tag :type="delegationStatus(row).type" effect="plain">
              {{ delegationStatus(row).label }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" fixed="right" width="220">
          <template #default="{ row }">
            <el-button type="primary" link :disabled="Boolean(actioningRule)" @click="editorRef.open(row)">编辑</el-button>
            <el-button
              type="primary"
              link
              :loading="isRuleActioning(row, 'toggle')"
              :disabled="Boolean(actioningRule)"
              @click="toggle(row)"
            >
              {{ row.enabled ? '停用' : '启用' }}
            </el-button>
            <el-button
              type="danger"
              link
              :loading="isRuleActioning(row, 'delete')"
              :disabled="Boolean(actioningRule)"
              @click="remove(row)"
            >删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <DelegationForm ref="editorRef" :flows="flows" @saved="load" />
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  deleteDelegation,
  getDelegationFlowOptions,
  getDelegations,
  updateDelegation
} from '@/plugin/flow/api/delegation'
import DelegationForm from '@/plugin/flow/form/delegation.vue'
import { formatFlowTime } from '@/plugin/flow/utils/labels'

defineOptions({ name: 'FlowDelegation' })

const loading = ref(false)
const loaded = ref(false)
const error = ref('')
const actioningRule = ref('')
const rules = ref([])
const flows = ref([])
const editorRef = ref()
const isRuleActioning = (row, action) => actioningRule.value === `${row.ID}:${action}`

const load = async () => {
  loading.value = true
  error.value = ''
  try {
    const [ruleRes, flowRes] = await Promise.all([getDelegations(), getDelegationFlowOptions()])
    if (ruleRes.code !== 0) {
      error.value = ruleRes.msg || '委托规则加载失败'
      return
    }
    rules.value = ruleRes.data || []
    if (flowRes.code === 0) flows.value = flowRes.data || []
    loaded.value = true
  } catch (loadError) {
    error.value = loadError?.message || '委托规则加载失败'
  } finally {
    loading.value = false
  }
}

const flowName = (flowUUID) => {
  if (!flowUUID) return '全部流程'
  return flows.value.find((flow) => flow.uuid === flowUUID)?.name || flowUUID
}

const delegationStatus = (rule) => {
  if (!rule.enabled) return { label: '已停用', type: 'info' }
  const now = Date.now()
  if (new Date(rule.startAt).getTime() > now) return { label: '即将生效', type: 'warning' }
  if (new Date(rule.endAt).getTime() <= now) return { label: '已结束', type: 'info' }
  return { label: '进行中', type: 'success' }
}

const toggle = async (row) => {
  if (actioningRule.value) return
  actioningRule.value = `${row.ID}:toggle`
  try {
    const res = await updateDelegation({
      ID: row.ID,
      delegateUserID: row.delegateUserID,
      flowUUID: row.flowUUID || null,
      startAt: row.startAt,
      endAt: row.endAt,
      enabled: !row.enabled
    })
    if (res.code !== 0) return
    ElMessage.success(row.enabled ? '委托规则已停用' : '委托规则已启用')
    await load()
  } finally {
    actioningRule.value = ''
  }
}

const remove = async (row) => {
  if (actioningRule.value) return
  actioningRule.value = `${row.ID}:delete`
  try {
    await ElMessageBox.confirm('删除后不会影响已经生成的委托任务，确认删除吗？', '删除委托规则', {
      type: 'warning'
    })
    const res = await deleteDelegation({ ID: row.ID })
    if (res.code !== 0) return
    ElMessage.success('委托规则已删除')
    await load()
  } catch (error) {
    if (error !== 'cancel' && error !== 'close') throw error
  } finally {
    actioningRule.value = ''
  }
}

load()
</script>
