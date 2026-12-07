<template>
  <div>
    <div class="kma-search-box pb-4">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div class="flex min-w-0 items-start gap-3">
          <el-button title="返回" circle @click="goBack">
            <svg-icon icon="lucide:arrow-left" class="h-4 w-4" />
          </el-button>
          <div class="min-w-0">
            <div class="truncate text-lg font-medium">{{ flow.name || '流程定义详情' }}</div>
            <div class="mt-1 text-sm text-[var(--el-text-color-secondary)]">{{ flow.code || flow.uuid || route.params.uuid }}</div>
          </div>
        </div>
        <div class="flex flex-wrap gap-2">
          <el-button
            v-if="canManageDefinition"
            type="success"
            :loading="publishing"
            :disabled="Boolean(actioningVersion) || saving"
            @click="publish"
          >
            <svg-icon icon="lucide:rocket" class="mr-1 h-4 w-4" />
            发布草稿
          </el-button>
          <el-button v-if="canEditDefinition" @click="openDesigner">
            <svg-icon icon="lucide:workflow" class="mr-1 h-4 w-4" />
            全屏设计
          </el-button>
        </div>
      </div>
    </div>

    <el-alert v-if="error" class="mb-4" type="error" :closable="false" :title="error" />
    <el-skeleton v-if="loading && !loaded" :rows="10" animated />
    <div v-else class="kma-table-box">
      <el-tabs v-model="activeTab">
        <el-tab-pane label="基本信息" name="basic">
          <div class="max-w-3xl pt-4">
            <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
              <div class="grid grid-cols-2 gap-x-4 max-md:grid-cols-1">
                <el-form-item label="流程名称" prop="name">
                  <el-input v-model="form.name" :disabled="!canEditDefinition" maxlength="100" />
                </el-form-item>
                <el-form-item label="流程编码">
                  <el-input v-model="form.code" :disabled="!canEditDefinition" maxlength="100" />
                </el-form-item>
                <el-form-item label="分类">
                  <el-input v-model="form.category" :disabled="!canEditDefinition" maxlength="100" />
                </el-form-item>
                <el-form-item label="流程 UUID">
                  <el-input :model-value="flow.uuid" disabled />
                </el-form-item>
              </div>
              <el-form-item label="说明">
                <el-input v-model="form.desc" :disabled="!canEditDefinition" type="textarea" :rows="4" maxlength="1000" show-word-limit />
              </el-form-item>
              <el-form-item v-if="canEditDefinition">
                <el-button
                  type="primary"
                  :loading="saving"
                  :disabled="Boolean(actioningVersion) || publishing"
                  @click="saveBasic"
                >保存基本信息</el-button>
              </el-form-item>
            </el-form>
          </div>
        </el-tab-pane>

        <el-tab-pane label="流程设计" name="design">
          <div class="pt-4">
            <div class="mb-4">
              <el-alert
                v-if="canEditDefinition"
                type="info"
                :closable="false"
                title="画布保存只更新草稿；已发布版本和在途实例不会随草稿变化"
              />
            </div>
            <div class="h-[calc(100vh-300px)] min-h-[560px]">
              <FlowGraph v-if="canEditDefinition" :flow-u-u-i-d="route.params.uuid" />
              <GraphPreview v-else :graph="draftGraph" />
            </div>
          </div>
        </el-tab-pane>

        <el-tab-pane label="版本管理" name="versions">
          <div class="pt-4">
            <el-empty v-if="!versions.length" description="还没有流程版本" />
            <el-table v-else :data="versions" row-key="version.ID">
              <el-table-column label="版本" width="90">
                <template #default="{ row }">v{{ row.version.versionNumber }}</template>
              </el-table-column>
              <el-table-column label="状态" width="110">
                <template #default="{ row }">
                  <el-tag :type="versionType(row.version.status)" effect="plain">{{ versionLabel(row.version.status) }}</el-tag>
                </template>
              </el-table-column>
              <el-table-column label="校验和" prop="version.checksum" min-width="240" show-overflow-tooltip />
              <el-table-column label="发布人" width="100">
                <template #default="{ row }">{{ row.version.publishedBy ? `#${row.version.publishedBy}` : '-' }}</template>
              </el-table-column>
              <el-table-column label="发布时间" width="180">
                <template #default="{ row }">{{ formatFlowTime(row.version.publishedAt) }}</template>
              </el-table-column>
              <el-table-column label="实例引用" width="100" align="center" prop="workCount" />
              <el-table-column label="操作" fixed="right" width="270" align="right">
                <template #default="{ row }">
                  <el-button type="primary" link @click="viewSnapshot(row.version)">查看快照</el-button>
                  <el-button
                    v-if="canManageDefinition && row.version.status !== 'draft'"
                    type="warning"
                    link
                    :loading="isVersionActioning(row.version, 'rollback')"
                    :disabled="Boolean(actioningVersion) || publishing || saving"
                    @click="rollback(row.version)"
                  >回滚为草稿</el-button>
                  <el-button
                    v-if="canManageDefinition && row.version.ID === flow.currentVersionID"
                    :type="row.version.status === 'published' ? 'danger' : 'success'"
                    link
                    :loading="isVersionActioning(row.version, 'toggle')"
                    :disabled="Boolean(actioningVersion) || publishing || saving"
                    @click="toggleVersion(row.version)"
                  >{{ row.version.status === 'published' ? '停用' : '启用' }}</el-button>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-tab-pane>

        <el-tab-pane v-if="canGrantDefinition" label="对象授权" name="grants">
          <div class="pt-4">
            <div class="mb-4 flex items-center justify-between gap-3">
              <div class="text-sm text-[var(--el-text-color-secondary)]">编辑包含关系：管理自动包含发起、查看和编辑；编辑自动包含查看。</div>
              <el-button
                type="primary"
                :disabled="Boolean(actioningVersion) || publishing || saving"
                @click="grantsRef.open(flow)"
              >
                <svg-icon icon="lucide:shield-check" class="mr-1 h-4 w-4" />
                编辑授权
              </el-button>
            </div>
            <el-empty v-if="!grants.length" description="暂无对象授权" />
            <el-table v-else :data="grants" row-key="authorityID">
              <el-table-column label="角色 ID" prop="authorityID" min-width="140" />
              <el-table-column label="发起" width="90" align="center"><template #default="{ row }">{{ yesNo(row.canStart) }}</template></el-table-column>
              <el-table-column label="查看" width="90" align="center"><template #default="{ row }">{{ yesNo(row.canView) }}</template></el-table-column>
              <el-table-column label="编辑" width="90" align="center"><template #default="{ row }">{{ yesNo(row.canEdit) }}</template></el-table-column>
              <el-table-column label="管理" width="90" align="center"><template #default="{ row }">{{ yesNo(row.canManage) }}</template></el-table-column>
            </el-table>
          </div>
        </el-tab-pane>
      </el-tabs>
    </div>

    <el-dialog v-model="snapshotVisible" title="版本快照" width="min(980px, 94vw)" destroy-on-close>
      <GraphPreview :graph="snapshotGraph" />
    </el-dialog>
    <Grants ref="grantsRef" @saved="loadGrants" />
  </div>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRoute, useRouter } from 'vue-router'
import { useBtnAuth } from '@/utils/btnAuth'
import { findFlow, findGraph, updateFlow } from '@/plugin/flow/api/flow'
import { getGrants } from '@/plugin/flow/api/grant'
import { getVersionList, publishVersion, rollbackVersion, setVersionStatus } from '@/plugin/flow/api/version'
import FlowGraph from '@/plugin/flow/view/components/graph.vue'
import GraphPreview from '@/plugin/flow/view/components/graph-preview.vue'
import Grants from '@/plugin/flow/form/grants.vue'
import { formatFlowTime } from '@/plugin/flow/utils/labels'

defineOptions({ name: 'FlowDefinitionDetail' })

const route = useRoute()
const router = useRouter()
const btnAuth = useBtnAuth()
const formRef = ref()
const grantsRef = ref()
const loading = ref(false)
const loaded = ref(false)
const saving = ref(false)
const publishing = ref(false)
const actioningVersion = ref('')
const error = ref('')
const initialTab = globalThis.history.state?.flowDefinitionTab
const activeTab = ref(['basic', 'design', 'versions', 'grants'].includes(initialTab) ? initialTab : 'basic')
const flow = ref({})
const permissions = reactive({ canStart: false, canView: false, canEdit: false, canManage: false })
const versions = ref([])
const grants = ref([])
const draftGraph = ref({})
const snapshotVisible = ref(false)
const snapshotGraph = ref({})
const form = reactive({ ID: 0, uuid: '', name: '', code: '', category: '', desc: '' })
const rules = { name: [{ required: true, whitespace: true, message: '请输入流程名称', trigger: 'blur' }] }
const canEditDefinition = computed(() => Boolean(btnAuth.flowEdit && permissions.canEdit))
const canManageDefinition = computed(() => Boolean(btnAuth.flowPublish && permissions.canManage))
const canGrantDefinition = computed(() => Boolean(btnAuth.flowGrant && permissions.canManage))
const isVersionActioning = (version, action) => actioningVersion.value === `${version.ID}:${action}`

const loadFlow = async () => {
  const res = await findFlow({ uuid: route.params.uuid })
  if (res.code !== 0) throw new Error(res.msg || '流程定义加载失败')
  flow.value = res.data?.reflow || {}
  Object.assign(permissions, res.data?.permissions || {})
  Object.assign(form, flow.value)
}
const loadGraph = async () => {
  const res = await findGraph({ uuid: route.params.uuid })
  draftGraph.value = res.code === 0 ? res.data?.reflow || {} : {}
}
const loadVersions = async () => {
  const res = await getVersionList({ flowUUID: route.params.uuid })
  if (res.code === 0) versions.value = res.data || []
}
const loadGrants = async () => {
  const res = await getGrants({ flowUUID: route.params.uuid })
  grants.value = res.code === 0 ? res.data || [] : []
}
const load = async () => {
  loading.value = true
  error.value = ''
  try {
    await loadFlow()
    if (activeTab.value === 'grants' && !canGrantDefinition.value) {
      activeTab.value = 'basic'
    }
    const loaders = [loadVersions(), loadGraph()]
    if (canGrantDefinition.value) loaders.push(loadGrants())
    await Promise.all(loaders)
    loaded.value = true
  } catch (loadError) {
    error.value = loadError?.message || '定义详情加载失败'
  } finally {
    loading.value = false
  }
}

const openDesigner = () => router.push({ name: 'flowDefinitionDesigner', params: { uuid: route.params.uuid } })
const goBack = () => {
  if (globalThis.history.length > 1) router.back()
  else router.push({ name: 'flowDefinition' })
}
const yesNo = (value) => value ? '是' : '否'
const versionLabel = (status) => ({ draft: '草稿', published: '已发布', disabled: '已停用' }[status] || status)
const versionType = (status) => ({ draft: 'warning', published: 'success', disabled: 'info' }[status] || 'info')

const saveBasic = async () => {
  if (actioningVersion.value || saving.value || publishing.value) return
  try {
    await formRef.value?.validate()
  } catch (_) {
    return
  }
  saving.value = true
  try {
    const res = await updateFlow({ ...form })
    if (res.code !== 0) return
    ElMessage.success('基本信息已保存')
    await loadFlow()
  } finally {
    saving.value = false
  }
}

const publish = async () => {
  if (actioningVersion.value || saving.value || publishing.value) return
  publishing.value = true
  try {
    const res = await publishVersion({ flowUUID: route.params.uuid })
    if (res.code !== 0) return
    ElMessage.success('流程已发布')
    await Promise.all([loadFlow(), loadVersions()])
  } finally {
    publishing.value = false
  }
}

const rollback = async (version) => {
  if (actioningVersion.value || saving.value || publishing.value) return
  actioningVersion.value = `${version.ID}:rollback`
  try {
    await ElMessageBox.confirm(`将 v${version.versionNumber} 复制为新的草稿吗？`, '回滚版本', { type: 'warning' })
    const res = await rollbackVersion({ flowUUID: route.params.uuid, versionID: version.ID })
    if (res.code !== 0) return
    ElMessage.success('已创建回滚草稿')
    await Promise.all([loadFlow(), loadVersions()])
  } catch (error) {
    if (error !== 'cancel' && error !== 'close') throw error
  } finally {
    actioningVersion.value = ''
  }
}

const toggleVersion = async (version) => {
  if (actioningVersion.value || saving.value || publishing.value) return
  actioningVersion.value = `${version.ID}:toggle`
  try {
    const enabled = version.status !== 'published'
    const res = await setVersionStatus({ flowUUID: route.params.uuid, versionID: version.ID, enabled })
    if (res.code !== 0) return
    ElMessage.success(enabled ? '流程已启用' : '流程已停用')
    await Promise.all([loadFlow(), loadVersions()])
  } finally {
    actioningVersion.value = ''
  }
}

const viewSnapshot = (version) => {
  snapshotGraph.value = typeof version.graphSnapshot === 'string'
    ? JSON.parse(version.graphSnapshot)
    : version.graphSnapshot || {}
  snapshotVisible.value = true
}

load()
</script>
