<template>
  <div>
    <div class="kma-search-box">
      <el-form :inline="true" :model="search">
        <el-form-item label="名称或编码">
          <el-input v-model="search.keyword" clearable placeholder="搜索权限组" @keyup.enter="query" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="query">查询</el-button>
          <el-button @click="resetSearch">重置</el-button>
        </el-form-item>
      </el-form>
    </div>
    <div class="kma-table-box">
      <div class="kma-btn-list">
        <el-button type="primary" @click="openCreate">
          <svg-icon icon="lucide:plus" class="mr-1" />新增权限组
        </el-button>
      </div>
      <el-table v-loading="loading" :data="rows" row-key="ID">
        <el-table-column label="名称" prop="name" min-width="130" />
        <el-table-column label="编码" prop="code" min-width="140" />
        <el-table-column
          label="说明"
          prop="description"
          min-width="180"
          show-overflow-tooltip
        />
        <el-table-column label="API / 菜单 / 按钮" min-width="150">
          <template #default="{ row }">
            {{ row.counts?.apis || 0 }} / {{ row.counts?.menus || 0 }} / {{ row.counts?.buttons || 0 }}
          </template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.enabled ? 'success' : 'info'">
              {{ row.enabled ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="引用角色" width="110">
          <template #default="{ row }">
            <el-button link type="primary" @click="openReferences(row)">
              {{ row.authorityCount || 0 }}
            </el-button>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button link type="primary" @click="openCopy(row)">复制</el-button>
            <el-button link type="danger" :disabled="Boolean(row.authorityCount)" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="flex justify-end mt-4">
        <el-pagination
          v-model:current-page="search.page"
          v-model:page-size="search.pageSize"
          :total="total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next"
          @size-change="query"
          @current-change="loadList"
        />
      </div>
    </div>
    <el-drawer
      v-model="editorVisible"
      :size="appStore.drawerSize"
      :show-close="false"
      :before-close="closeEditor"
      destroy-on-close
    >
      <template #header>
        <div class="flex items-center justify-between gap-3">
          <span>{{ editorTitle }}</span>
          <div class="flex gap-2">
            <el-button :disabled="saving" @click="closeEditor(() => editorVisible = false)">取消</el-button>
            <el-button :disabled="saving || previewing" @click="reloadEditor">重新读取</el-button>
            <el-button type="primary" :loading="previewing || saving" @click="reviewSave">预览并保存</el-button>
          </div>
        </div>
      </template>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px">
        <el-form-item label="名称" prop="name">
          <el-input v-model="form.name" maxlength="80" />
        </el-form-item>
        <el-form-item label="编码" prop="code">
          <el-input v-model="form.code" maxlength="80" placeholder="例如 customer-view" />
        </el-form-item>
        <el-form-item label="说明">
          <el-input v-model="form.description" type="textarea" maxlength="500" show-word-limit />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="form.enabled" active-text="启用" inactive-text="禁用" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
      </el-form>
      <el-alert class="mb-3" title="启用组被修改后，引用角色的权限将重新计算。禁用保留角色绑定，重新启用后恢复生效。有引用的组不能删除。" type="info" :closable="false" />
      <PermissionResourceSelector
        v-model="form.resources"
        :catalog="catalog"
        cascade-menus
      />
    </el-drawer>
    <el-dialog v-model="impactVisible" title="确认权限组变更" width="75%" :close-on-click-modal="false">
      <el-alert :title="`将影响 ${impact.roles?.length || 0} 个角色，请核对有效权限的新增与移除。`" type="info" :closable="false" />
      <el-alert v-if="invalidHomeRoles.length" class="mt-3" type="warning" :closable="false" :title="`以下角色的默认首页将失效，请先调整角色首页：${invalidHomeRoles.map(role => role.authorityName).join('、')}`" />
      <el-table :data="impact.roles || []" class="mt-3" max-height="330">
        <el-table-column label="角色" prop="authorityName" min-width="140" />
        <el-table-column label="新增 API / 菜单 / 按钮" min-width="180">
          <template #default="{ row }">
            {{ resourceCounts(row.added) }}
          </template>
        </el-table-column>
        <el-table-column label="移除 API / 菜单 / 按钮" min-width="180">
          <template #default="{ row }">
            {{ resourceCounts(row.removed) }}
          </template>
        </el-table-column>
        <el-table-column label="查看" width="100">
          <template #default="{ row }">
            <el-button link type="primary" @click="inspectImpact(row)">变更明细</el-button>
          </template>
        </el-table-column>
      </el-table>
      <template #footer>
        <el-button :disabled="saving" @click="impactVisible = false">返回修改</el-button>
        <el-button type="primary" :loading="saving" :disabled="Boolean(invalidHomeRoles.length)" @click="commitSave">确认保存</el-button>
      </template>
    </el-dialog>
    <el-dialog v-model="detailVisible" :title="`${impactRole.authorityName || ''} · 变更明细`" width="75%" destroy-on-close>
      <el-tabs>
        <el-tab-pane label="新增">
          <div class="pt-4">
            <PermissionPreview :catalog="catalog" :effective="impactRole.added || {}" />
          </div>
        </el-tab-pane>
        <el-tab-pane label="移除">
          <div class="pt-4">
            <PermissionPreview :catalog="catalog" :effective="impactRole.removed || {}" />
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-dialog>
    <el-drawer v-model="referencesVisible" :size="appStore.drawerSize" :title="`引用角色 · ${referenceGroup.name || ''}`" destroy-on-close>
      <el-table v-loading="referencesLoading" :data="references">
        <el-table-column label="角色 ID" prop="authorityId" width="100" />
        <el-table-column label="角色" prop="authorityName" min-width="140" />
      </el-table>
      <el-alert class="mt-3" title="如需解除引用，请在角色管理的设置权限中取消绑定该权限组。" type="info" :closable="false" />
    </el-drawer>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useAppStore } from '@/pinia'
import { getPermissionCatalog } from '@/api/authorityPermissions'
import { createPermissionGroup, deletePermissionGroup, getPermissionGroup, getPermissionGroupList, getPermissionGroupReferences, previewPermissionGroup, updatePermissionGroup } from '@/api/permissionGroup'
import { normalizePermissionResources, withPermissionCatalogRevision } from '@/utils/permissionResources'
import { emitter } from '@/utils/bus'
import PermissionResourceSelector from '@/view/superAdmin/authority/components/permission-resource-selector.vue'
import PermissionPreview from '@/view/superAdmin/authority/components/permission-preview.vue'

defineOptions({ name: 'PermissionGroup' })
const appStore = useAppStore()
const search = ref({ keyword: '', page: 1, pageSize: 20 })
const rows = ref([])
const total = ref(0)
const loading = ref(false)
const editorVisible = ref(false)
const mode = ref('create')
const editorTitle = computed(() => ({ create: '新增权限组', edit: '编辑权限组', copy: '复制权限组' }[mode.value]))
const catalog = ref({ apis: [], menus: [] })
const formRef = ref()
const freshForm = () => ({ ID: 0, name: '', code: '', description: '', enabled: true, sort: 0, revision: 0, bindingRevision: 0, resources: normalizePermissionResources() })
const form = ref(freshForm())
const original = ref('')
const rules = {
  name: [{ required: true, message: '请输入权限组名称', trigger: 'blur' }],
  code: [
    { required: true, message: '请输入唯一编码', trigger: 'blur' },
    { pattern: /^[a-zA-Z][a-zA-Z0-9_-]*$/, message: '编码以字母开头，仅包含字母、数字、下划线或短横线', trigger: 'blur' }
  ]
}
const previewing = ref(false)
const saving = ref(false)
const impactVisible = ref(false)
const impact = ref({ roles: [] })
const reviewedPayload = ref(null)
const reviewedForm = ref('')
const invalidHomeRoles = computed(() => (impact.value.roles || []).filter((role) => role.defaultRouterValid === false))
const detailVisible = ref(false)
const impactRole = ref({})
const referencesVisible = ref(false)
const referencesLoading = ref(false)
const referenceGroup = ref({})
const references = ref([])
const resourceCounts = (value = {}) => `${(value.apiIds || []).length + (value.legacyApis || []).length} / ${(value.menuIds || []).length} / ${(value.buttonIds || []).length}`

const loadList = async () => {
  loading.value = true
  try {
    const result = await getPermissionGroupList(search.value)
    if (result.code === 0) {
      rows.value = result.data.list || []
      total.value = result.data.total || 0
    }
  } finally {
    loading.value = false
  }
}
const query = () => {
  search.value.page = 1
  loadList()
}
const resetSearch = () => {
  search.value.keyword = ''
  query()
}
const loadCatalog = async () => {
  const result = await getPermissionCatalog()
  if (result.code !== 0) return false
  catalog.value = result.data
  return true
}
const openCreate = async () => {
  if (!await loadCatalog()) return
  mode.value = 'create'
  form.value = freshForm()
  original.value = JSON.stringify(form.value)
  editorVisible.value = true
}
const openExisting = async (row, operation) => {
  const [result, catalogLoaded] = await Promise.all([getPermissionGroup({ ID: row.ID }), loadCatalog()])
  if (result.code !== 0 || !catalogLoaded) return
  mode.value = operation
  const data = result.data
  form.value = { ...freshForm(), ...data, resources: normalizePermissionResources(data.resources) }
  if (operation === 'copy') {
    form.value.name = `${data.name}副本`
    form.value.code = `${data.code}-copy`
  }
  original.value = JSON.stringify(form.value)
  editorVisible.value = true
}
const openEdit = (row) => openExisting(row, 'edit')
const openCopy = (row) => openExisting(row, 'copy')

const reloadEditor = async () => {
  if (JSON.stringify(form.value) !== original.value) {
    try {
      await ElMessageBox.confirm('重新读取将放弃尚未保存的修改，并刷新权限组和资源目录。是否继续？', '重新读取权限组', { type: 'warning' })
    } catch {
      return
    }
  }
  impactVisible.value = false
  reviewedPayload.value = null
  if (mode.value === 'create') {
    await openCreate()
  } else {
    await openExisting({ ID: form.value.ID }, mode.value)
  }
}

const closeEditor = async (done) => {
  if (saving.value || previewing.value) return
  if (JSON.stringify(form.value) !== original.value) {
    try {
      await ElMessageBox.confirm('关闭将放弃尚未保存的权限组修改。是否关闭？', '关闭编辑', { type: 'warning' })
    } catch {
      return
    }
  }
  done()
}
const reviewSave = async () => {
  if (previewing.value || saving.value) return
  if (!await formRef.value.validate().catch(() => false)) return
  previewing.value = true
  try {
    const snapshot = JSON.stringify(form.value)
    const payload = withPermissionCatalogRevision(JSON.parse(snapshot), catalog.value)
    const previewPayload = mode.value === 'copy' ? { ...payload, ID: 0, revision: 0, bindingRevision: 0 } : payload
    const result = await previewPermissionGroup(previewPayload)
    if (result.code !== 0) return
    if (JSON.stringify(form.value) !== snapshot) {
      ElMessage.info('预览期间草稿发生变化，请重新预览')
      return
    }
    impact.value = result.data
    reviewedPayload.value = payload
    reviewedForm.value = snapshot
    // 只采用本次影响预览返回的角色版本快照，保存时不得改用后读配置。
    reviewedPayload.value.roleRevisions = (result.data.roles || []).map((role) => ({
      authorityId: role.authorityId,
      revision: role.revision
    }))
    if (mode.value === 'edit') {
      reviewedPayload.value.revision = result.data.revision
      reviewedPayload.value.bindingRevision = result.data.bindingRevision
    }
    impactVisible.value = true
  } finally {
    previewing.value = false
  }
}
const commitSave = async () => {
  if (saving.value || !reviewedPayload.value) return
  if (JSON.stringify(form.value) !== reviewedForm.value) {
    impactVisible.value = false
    await reviewSave()
    return
  }
  saving.value = true
  try {
    const save = mode.value === 'edit' ? updatePermissionGroup : createPermissionGroup
    const payload = mode.value === 'copy' ? { ...reviewedPayload.value, ID: 0, revision: 0, bindingRevision: 0 } : reviewedPayload.value
    const result = await save(payload)
    if (result.code !== 0) {
      // 保存失败保持弹窗，便于按服务端返回的冲突或校验信息调整后重试。
      reviewedPayload.value = null
      return
    }
    impactVisible.value = false
    editorVisible.value = false
    reviewedPayload.value = null
    ElMessage.success('权限组已保存，引用角色立即生效')
    emitter.emit('permissions-saved', { authorityIds: (impact.value.roles || []).map((role) => role.authorityId) })
    await loadList()
  } finally {
    saving.value = false
  }
}
const remove = async (row) => {
  try {
    await ElMessageBox.confirm(`删除权限组“${row.name}”？有角色引用的组无法删除。`, '删除权限组', { type: 'warning' })
  } catch {
    return
  }
  const result = await deletePermissionGroup({ ID: row.ID, revision: row.revision, bindingRevision: row.bindingRevision })
  if (result.code === 0) {
    ElMessage.success('权限组已删除')
    await loadList()
  }
}
const inspectImpact = (role) => {
  impactRole.value = role
  detailVisible.value = true
}
const openReferences = async (group) => {
  referenceGroup.value = group
  referencesVisible.value = true
  referencesLoading.value = true
  try {
    const result = await getPermissionGroupReferences({ ID: group.ID })
    if (result.code === 0) references.value = Array.isArray(result.data) ? result.data : result.data.roles || []
  } finally {
    referencesLoading.value = false
  }
}
loadList()
</script>
