<template>
  <div>
    <div class="kma-search-box">
      <el-form :inline="true" :model="filters" @keyup.enter="search">
        <el-form-item label="流程名称">
          <el-input v-model="filters.name" clearable />
        </el-form-item>
        <el-form-item label="流程 UUID">
          <el-input v-model="filters.uuid" clearable />
        </el-form-item>
        <el-form-item label="发布状态">
          <el-select v-model="filters.publishStatus" class="w-32" clearable>
            <el-option label="已发布" value="published" />
            <el-option label="未发布" value="unpublished" />
          </el-select>
        </el-form-item>
        <el-form-item label="启用状态">
          <el-select v-model="filters.enabled" class="w-32" clearable>
            <el-option label="启用" :value="true" />
            <el-option label="停用" :value="false" />
          </el-select>
        </el-form-item>
        <el-form-item label="授权角色">
          <el-select v-model="filters.authorityID" class="w-52" clearable filterable>
            <el-option
              v-for="authority in authorities"
              :key="authority.id"
              :label="`${authority.name} (#${authority.id})`"
              :value="authority.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="更新时间">
          <el-date-picker
            v-model="filters.timeRange"
            type="datetimerange"
            value-format="YYYY-MM-DDTHH:mm:ssZ"
            start-placeholder="开始时间"
            end-placeholder="结束时间"
          />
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
      <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div class="text-base font-medium">流程定义</div>
        <div class="flex gap-2">
          <el-button
            v-if="btnAuth.flowCreate"
            type="primary"
            :disabled="Boolean(actioningDefinition)"
            @click="openCreate"
          >
            <svg-icon icon="lucide:plus" class="mr-1 h-4 w-4" />
            新建流程
          </el-button>
          <el-button :loading="loading" title="刷新" circle @click="load">
            <svg-icon icon="lucide:refresh-cw" class="h-4 w-4" />
          </el-button>
        </div>
      </div>
      <el-alert v-if="error" class="mb-4" type="error" :closable="false" :title="error" />
      <el-skeleton v-if="loading && !loaded" :rows="8" animated />
      <el-empty v-else-if="!list.length" description="还没有可管理的流程定义" />
      <el-table v-else :data="list" row-key="ID">
        <el-table-column label="流程" min-width="220" show-overflow-tooltip>
          <template #default="{ row }">
            <div class="font-medium">{{ row.name }}</div>
            <div class="mt-1 text-xs text-[var(--el-text-color-secondary)]">{{ row.code || row.uuid }}</div>
          </template>
        </el-table-column>
        <el-table-column label="分类" width="140">
          <template #default="{ row }">{{ row.category || '未分类' }}</template>
        </el-table-column>
        <el-table-column label="说明" prop="desc" min-width="220" show-overflow-tooltip />
        <el-table-column label="草稿" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="row.draftVersionID ? 'warning' : 'info'" effect="plain">
              {{ row.draftVersionID ? `#${row.draftVersionID}` : '无草稿' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="发布版本" width="110" align="center">
          <template #default="{ row }">{{ row.currentVersionID ? `#${row.currentVersionID}` : '未发布' }}</template>
        </el-table-column>
        <el-table-column label="状态" width="95" align="center">
          <template #default="{ row }">
            <el-tag :type="row.enabled ? 'success' : 'info'" effect="plain">{{ row.enabled ? '启用' : '停用' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="在途" width="80" align="center">
          <template #default="{ row }">{{ row.activeWorkCount }}</template>
        </el-table-column>
        <el-table-column label="体检" width="110" align="center">
          <template #default="{ row }">
            <el-tag :type="checkupMeta(row).type" effect="plain">
              {{ checkupMeta(row).label }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="更新时间" width="180">
          <template #default="{ row }">{{ formatFlowTime(row.UpdatedAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" fixed="right" min-width="470" align="right">
          <template #default="{ row }">
            <el-button v-if="btnAuth.flowEdit && row.permissions && row.permissions.canEdit" type="primary" link @click.stop="openDetail(row, 'design')">设计</el-button>
            <el-button
              v-if="btnAuth.flowPublish && row.permissions && row.permissions.canManage"
              type="success"
              link
              :loading="isDefinitionActioning(row, 'publish')"
              :disabled="Boolean(actioningDefinition)"
              @click.stop="publish(row)"
            >发布</el-button>
            <el-button type="primary" link @click.stop="openDetail(row, 'versions')">版本</el-button>
            <el-button
              v-if="btnAuth.flowGrant && row.permissions && row.permissions.canManage"
              type="primary"
              link
              :disabled="Boolean(actioningDefinition)"
              @click.stop="grantsRef.open(row)"
            >授权</el-button>
            <el-button v-if="row.permissions && row.permissions.canManage" type="primary" link @click.stop="openCheckup(row)">体检</el-button>
            <el-dropdown class="ml-3 !align-middle" trigger="click" @command="(command) => runMore(command, row)">
              <el-button type="primary" link :disabled="Boolean(actioningDefinition)" @click.stop>
                更多
                <svg-icon icon="lucide:chevron-down" class="ml-1 h-4 w-4" />
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item v-if="btnAuth.flowEdit && row.permissions && row.permissions.canEdit" command="edit">编辑信息</el-dropdown-item>
                  <el-dropdown-item v-if="btnAuth.flowCreate" command="copy">复制流程</el-dropdown-item>
                  <el-dropdown-item v-if="btnAuth.flowPublish && row.permissions && row.permissions.canManage && row.currentVersionID" command="toggle">
                    {{ row.enabled ? '停用' : '启用' }}
                  </el-dropdown-item>
                  <el-dropdown-item v-if="btnAuth.flowDelete && row.permissions && row.permissions.canManage" command="delete" divided>删除空定义</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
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

    <el-drawer v-model="editorVisible" :title="form.ID ? '编辑流程' : '新建流程'" size="min(620px, 100%)" destroy-on-close>
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
        <el-form-item v-if="!form.ID" label="设计模板">
          <el-select v-model="form.templateKey" class="w-full" clearable placeholder="空白流程">
            <el-option v-for="item in FLOW_GRAPH_TEMPLATE_OPTIONS" :key="item.key" :label="item.name" :value="item.key" />
          </el-select>
        </el-form-item>
        <div class="grid grid-cols-2 gap-x-4 max-md:grid-cols-1">
          <el-form-item label="流程名称" prop="name">
            <el-input v-model="form.name" maxlength="100" />
          </el-form-item>
          <el-form-item label="流程编码">
            <el-input v-model="form.code" maxlength="100" placeholder="留空自动生成" />
          </el-form-item>
          <el-form-item label="分类">
            <el-input v-model="form.category" maxlength="100" />
          </el-form-item>
        </div>
        <el-form-item label="流程说明">
          <el-input v-model="form.desc" type="textarea" :rows="4" maxlength="1000" show-word-limit />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button :disabled="saving" @click="editorVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" :disabled="Boolean(actioningDefinition)" @click="save">保存</el-button>
      </template>
    </el-drawer>

    <Grants ref="grantsRef" @saved="load" />
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRouter } from 'vue-router'
import { useBtnAuth } from '@/utils/btnAuth'
import { getAuthorityList } from '@/api/authority'
import { createFlow, deleteFlow, findGraph, getFlowList, saveGraph, updateFlow } from '@/plugin/flow/api/flow'
import { publishVersion, setVersionStatus } from '@/plugin/flow/api/version'
import Grants from '@/plugin/flow/form/grants.vue'
import { FLOW_GRAPH_TEMPLATE_OPTIONS } from '@/plugin/flow/view/components/graph-templates'
import { formatFlowTime } from '@/plugin/flow/utils/labels'

defineOptions({ name: 'FlowDefinition' })

const router = useRouter()
const btnAuth = useBtnAuth()
const grantsRef = ref()
const formRef = ref()
const loading = ref(false)
const loaded = ref(false)
const saving = ref(false)
const actioningDefinition = ref('')
const error = ref('')
const list = ref([])
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const editorVisible = ref(false)
const authorities = ref([])
const filters = reactive({
  name: '',
  uuid: '',
  publishStatus: '',
  enabled: undefined,
  authorityID: undefined,
  timeRange: []
})
const form = reactive({ ID: 0, uuid: '', name: '', code: '', category: '', desc: '', templateKey: '' })
const rules = { name: [{ required: true, whitespace: true, message: '请输入流程名称', trigger: 'blur' }] }
const isDefinitionActioning = (row, action) => actioningDefinition.value === `${row.uuid}:${action}`

const load = async () => {
  loading.value = true
  error.value = ''
  try {
    const res = await getFlowList({
      page: page.value,
      pageSize: pageSize.value,
      name: filters.name,
      uuid: filters.uuid,
      publishStatus: filters.publishStatus,
      enabled: filters.enabled,
      authorityID: filters.authorityID,
      startUpdatedAt: filters.timeRange?.[0],
      endUpdatedAt: filters.timeRange?.[1]
    })
    if (res.code !== 0) {
      error.value = res.msg || '流程定义加载失败'
      return
    }
    list.value = res.data?.list || []
    total.value = res.data?.total || 0
    loaded.value = true
  } catch (loadError) {
    error.value = loadError?.message || '流程定义加载失败'
  } finally {
    loading.value = false
  }
}

const search = () => {
  page.value = 1
  load()
}
const reset = () => {
  Object.assign(filters, {
    name: '',
    uuid: '',
    publishStatus: '',
    enabled: undefined,
    authorityID: undefined,
    timeRange: []
  })
  search()
}
const handleSizeChange = () => {
  page.value = 1
  load()
}

const resetForm = (row = {}) => Object.assign(form, {
  ID: row.ID || 0,
  uuid: row.uuid || '',
  name: row.name || '',
  code: row.code || '',
  category: row.category || '',
  desc: row.desc || '',
  templateKey: ''
})
const openCreate = () => {
  resetForm()
  editorVisible.value = true
}
const openEdit = (row) => {
  resetForm(row)
  editorVisible.value = true
}

const save = async () => {
  if (actioningDefinition.value || saving.value) return
  try {
    await formRef.value?.validate()
  } catch (_) {
    return
  }
  saving.value = true
  try {
    const payload = {
      ID: form.ID,
      name: form.name.trim(),
      code: form.code.trim(),
      category: form.category.trim(),
      desc: form.desc
    }
    // 新建时 uuid 由后端生成，不能传空字符串（uuid.UUID 反序列化会直接报错）。
    if (form.uuid) {
      payload.uuid = form.uuid
    }
    const res = form.ID ? await updateFlow(payload) : await createFlow(payload)
    if (res.code !== 0) return
    ElMessage.success('流程已保存')
    editorVisible.value = false
    await load()
    if (!form.ID) {
      router.push({
        name: 'flowDefinitionDesigner',
        params: { uuid: res.data.uuid },
        query: form.templateKey ? { template: form.templateKey } : {}
      })
    }
  } finally {
    saving.value = false
  }
}

const openDetail = (row, tab = 'basic') => router.push({
  name: 'flowDefinitionDetail',
  params: { uuid: row.uuid },
  state: { flowDefinitionTab: tab }
})
const openDesigner = (row) => router.push({ name: 'flowDefinitionDesigner', params: { uuid: row.uuid } })
const openCheckup = (row) => router.push({ name: 'flowCheckup', query: { flowUUID: row.uuid, scope: 'graph' } })
const checkupMeta = (row) => {
  if (row.checkupErrorCount > 0) return { label: `${row.checkupErrorCount} 错误`, type: 'danger' }
  if (row.checkupWarningCount > 0) return { label: `${row.checkupWarningCount} 警告`, type: 'warning' }
  return { label: '通过', type: 'success' }
}

const flattenAuthorities = (items, target = []) => {
  for (const item of items || []) {
    const id = Number(item.authorityId || item.ID || item.id)
    if (id) target.push({ id, name: item.authorityName || item.name || `角色 #${id}` })
    flattenAuthorities(item.children, target)
  }
  return target
}

const loadAuthorities = async () => {
  const res = await getAuthorityList({})
  if (res.code === 0) authorities.value = flattenAuthorities(res.data)
}

const publish = async (row) => {
  if (actioningDefinition.value || saving.value) return
  actioningDefinition.value = `${row.uuid}:publish`
  try {
    const res = await publishVersion({ flowUUID: row.uuid })
    if (res.code !== 0) {
      const nodeMatch = `${res.msg || ''}`.match(/节点\[([^\]]+)\]/)
      if (nodeMatch) {
        try {
          await ElMessageBox.confirm(`${res.msg}，是否前往设计器定位？`, '发布校验未通过', { type: 'warning' })
          router.push({ name: 'flowDefinitionDesigner', params: { uuid: row.uuid }, query: { focusNode: nodeMatch[1] } })
        } catch (_) {
          return
        }
      }
      return
    }
    ElMessage.success('流程已发布')
    await load()
  } finally {
    actioningDefinition.value = ''
  }
}

const cloneGraph = (graph, flowUUID) => ({
  flowUUID,
  nodes: (graph.nodes || []).map((node) => ({
    ...node,
    PID: 0,
    graphId: 0,
    data: { ...(node.data || {}), PID: 0, nodeId: node.id }
  })),
  edges: (graph.edges || []).map((edge) => ({
    ...edge,
    PID: 0,
    graphId: 0,
    data: { ...(edge.data || {}), PID: 0, edgeId: edge.id },
    source: edge.source ? { ...edge.source, PID: 0, edgeId: edge.id } : undefined,
    target: edge.target ? { ...edge.target, PID: 0, edgeId: edge.id } : undefined
  }))
})

const copy = async (row) => {
  if (actioningDefinition.value || saving.value) return
  actioningDefinition.value = `${row.uuid}:copy`
  try {
    const created = await createFlow({
      name: `${row.name} 副本`,
      code: '',
      category: row.category,
      desc: row.desc
    })
    if (created.code !== 0) return
    const graphRes = await findGraph({ uuid: row.uuid })
    if (graphRes.code === 0 && graphRes.data?.reflow?.nodes?.length) {
      const saveRes = await saveGraph(cloneGraph(graphRes.data.reflow, created.data.uuid))
      if (saveRes.code !== 0) return
    }
    ElMessage.success('流程已复制')
    await load()
    openDesigner(created.data)
  } finally {
    actioningDefinition.value = ''
  }
}

const toggle = async (row) => {
  if (actioningDefinition.value || saving.value) return
  actioningDefinition.value = `${row.uuid}:toggle`
  try {
    const res = await setVersionStatus({
      flowUUID: row.uuid,
      versionID: row.currentVersionID,
      enabled: !row.enabled
    })
    if (res.code !== 0) return
    ElMessage.success(row.enabled ? '流程已停用' : '流程已启用')
    await load()
  } finally {
    actioningDefinition.value = ''
  }
}

const remove = async (row) => {
  if (actioningDefinition.value || saving.value) return
  actioningDefinition.value = `${row.uuid}:delete`
  try {
    await ElMessageBox.confirm('只有没有版本和实例引用的空定义可以删除，确认继续吗？', '删除流程', { type: 'warning' })
    const res = await deleteFlow({ ID: row.ID })
    if (res.code !== 0) return
    ElMessage.success('流程已删除')
    await load()
  } catch (error) {
    if (error !== 'cancel' && error !== 'close') throw error
  } finally {
    actioningDefinition.value = ''
  }
}

const runMore = (command, row) => ({ edit: openEdit, copy, toggle, delete: remove }[command]?.(row))

Promise.all([load(), loadAuthorities()])
</script>
