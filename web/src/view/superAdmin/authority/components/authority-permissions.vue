<template>
  <div v-loading="loading">
    <div class="flex items-center justify-between gap-3 mb-4">
      <span>{{ row.authorityName }} · 草稿修改后统一保存</span>
      <div class="flex gap-2">
        <el-button :disabled="loading || saving" @click="reload">重新加载</el-button>
        <el-button type="primary" :loading="saving" :disabled="loading || previewing || !preview" @click="openSaveConfirm">保存全部权限</el-button>
      </div>
    </div>
    <div :inert="saving" :class="saving ? 'pointer-events-none opacity-60' : ''">
    <el-tabs v-model="activeTab">
      <el-tab-pane label="权限组" name="groups">
        <div class="pt-4">
          <el-alert title="权限组与单独授权取并集。移除一个来源时，其它来源授予的权限继续保留。禁用组保留绑定但不生效。" type="info" :closable="false" />
          <el-input v-model="groupSearch" class="my-3" placeholder="搜索权限组名称或编码" clearable />
          <el-checkbox-group v-model="draft.permissionGroupIds">
            <div v-for="group in filteredGroups" :key="group.ID" class="flex items-center gap-2 py-2">
              <el-checkbox :value="group.ID" :disabled="!group.enabled && !draft.permissionGroupIds.includes(group.ID)">
                {{ group.name }} · {{ group.code }}
              </el-checkbox>
              <el-tag v-if="!group.enabled" size="small" type="warning">已禁用，不生效</el-tag>
              <el-button link type="primary" @click="inspectGroup(group)">查看内容</el-button>
            </div>
          </el-checkbox-group>
          <el-empty v-if="!filteredGroups.length" description="暂无可选权限组" />
        </div>
      </el-tab-pane>
      <el-tab-pane label="单独权限" name="direct">
        <div class="pt-4">
          <PermissionResourceSelector
            v-model="draft.direct"
            :catalog="catalog"
            cascade-menus
          />
        </div>
      </el-tab-pane>
      <el-tab-pane label="最终权限" name="effective">
        <div v-loading="previewing" class="pt-4">
          <el-alert v-if="previewError" :title="previewError" type="warning" :closable="false" class="mb-3" />
          <el-alert v-if="preview && !hasAccessiblePage" title="当前组合没有可访问页面。该角色登录后将显示“暂无可访问页面”。" type="warning" :closable="false" class="mb-3" />
          <div class="flex items-center gap-2 mb-4">
            <span class="whitespace-nowrap">默认首页</span>
            <el-select v-model="draft.defaultRouter" class="flex-1" filterable clearable placeholder="从最终授权的页面中选择">
              <el-option v-for="menu in homeMenus" :key="menu.ID" :label="menu.fullTitle" :value="menu.name" />
            </el-select>
          </div>
          <PermissionPreview :catalog="catalog" :effective="preview?.effective || {}" :sources="preview?.sources || {}" />
        </div>
      </el-tab-pane>
    </el-tabs>
    </div>
    <el-dialog v-model="groupVisible" :title="inspectedGroup.name" width="75%" destroy-on-close>
      <PermissionPreview :catalog="catalog" :effective="inspectedGroup.resources || {}" />
    </el-dialog>
    <el-dialog v-model="confirmVisible" title="确认保存权限组合" width="640px" destroy-on-close>
      <div class="space-y-4">
        <section>
          <div class="font-medium mb-2">已选权限组</div>
          <el-empty v-if="!combination.groups.length" description="未选择权限组" :image-size="60" />
          <div v-for="group in combination.groups" :key="group.id" class="flex flex-wrap items-center justify-between gap-2 py-1">
            <span>{{ group.name }}</span>
            <div class="flex items-center gap-2">
              <el-tag size="small" :type="group.enabled ? 'success' : 'warning'">
                {{ group.enabled ? '生效' : '已禁用，不生效' }}
              </el-tag>
              <span class="text-xs text-gray-500">
                API {{ group.counts.apis }} · 菜单 {{ group.counts.menus }} · 按钮 {{ group.counts.buttons }}
              </span>
            </div>
          </div>
        </section>
        <el-divider class="!my-2" />
        <section>
          <div class="font-medium mb-2">单独权限</div>
          <span class="text-sm">
            API {{ combination.direct.apis }} · 菜单 {{ combination.direct.menus }} · 按钮 {{ combination.direct.buttons }}
          </span>
        </section>
        <el-divider class="!my-2" />
        <section>
          <div class="font-medium mb-2">最终权限（并集）</div>
          <span class="text-sm">
            API {{ combination.effective.apis }} · 菜单 {{ combination.effective.menus }} · 按钮 {{ combination.effective.buttons }}
          </span>
          <div v-if="combination.multiSource" class="text-xs text-orange-500 mt-1">
            有 {{ combination.multiSource }} 项资源由多个来源共同授予，移除任一来源后仍会保留。
          </div>
        </section>
        <el-alert v-if="preview?.warnings?.length" :title="preview.warnings.join('；')" type="warning" :closable="false" />
      </div>
      <template #footer>
        <el-button @click="confirmVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">确认保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getAuthorityPermissions, getPermissionCatalog, previewAuthorityPermissions, saveAuthorityPermissions } from '@/api/authorityPermissions'
import { getPermissionGroup, getPermissionGroupList } from '@/api/permissionGroup'
import { authorityPermissionDraft, flattenPermissionMenus, isAccessiblePermissionMenu, isDerivedPermissionSource, withPermissionCatalogRevision } from '@/utils/permissionResources'
import { emitter } from '@/utils/bus'
import PermissionResourceSelector from './permission-resource-selector.vue'
import PermissionPreview from './permission-preview.vue'

const props = defineProps({ row: { type: Object, required: true } })
const emit = defineEmits(['saved'])
const loading = ref(true)
const saving = ref(false)
const previewing = ref(false)
const activeTab = ref('groups')
const groupSearch = ref('')
const groups = ref([])
const catalog = ref({ apis: [], menus: [] })
const draft = ref(authorityPermissionDraft(props.row.authorityId))
const preview = ref(null)
const previewError = ref('')
const original = ref('')
const groupVisible = ref(false)
const inspectedGroup = ref({})
const confirmVisible = ref(false)
let previewTimer
let previewSequence = 0
let stopped = false
let applying = false

const filteredGroups = computed(() => groups.value.filter((group) => {
  const available = group.enabled || draft.value.permissionGroupIds.includes(group.ID)
  const text = `${group.name} ${group.code}`.toLowerCase()
  return available && text.includes(groupSearch.value.toLowerCase())
}))
const homeMenus = computed(() => flattenPermissionMenus(catalog.value.menus).filter((menu) =>
  (preview.value?.effective?.menuIds || []).includes(menu.ID) &&
  isAccessiblePermissionMenu(menu)
))
const hasAccessiblePage = computed(() => homeMenus.value.length > 0)
const dirty = computed(() => JSON.stringify(draft.value) !== original.value)
const combination = computed(() => {
  const selected = draft.value.permissionGroupIds.map((id) => {
    const group = groups.value.find((item) => item.ID === id) || {}
    return {
      id,
      name: group.name || `权限组 #${id}`,
      enabled: group.enabled !== false,
      counts: group.counts || { apis: 0, menus: 0, buttons: 0 }
    }
  })
  const direct = draft.value.direct || {}
  const effective = preview.value?.effective || {}
  // 派生来源（按钮所属菜单、子菜单所需父目录）不是可撤销的独立来源，
  // 只有两条以上真实来源（单独授权 / 权限组）才算多来源。
  const multiSource = Object.values(preview.value?.sources || {}).filter(
    (items) => items.filter((item) => !isDerivedPermissionSource(item)).length > 1
  ).length
  return {
    groups: selected,
    direct: {
      apis: (direct.apiIds || []).length + (direct.legacyApis || []).length,
      menus: (direct.menuIds || []).length,
      buttons: (direct.buttonIds || []).length
    },
    effective: {
      // 服务端返回的 apis 已按 path+method 汇总（含未登记的历史 API）。
      apis: (effective.apis || []).length,
      menus: (effective.menuIds || []).length,
      buttons: (effective.buttonIds || []).length
    },
    multiSource
  }
})

const currentPayload = () => withPermissionCatalogRevision({
  ...draft.value,
  groupRevisions: draft.value.permissionGroupIds.map((groupId) => ({
    groupId,
    revision: groups.value.find((group) => group.ID === groupId)?.revision || 0
  }))
}, catalog.value)

const updatePreview = async () => {
  const sequence = ++previewSequence
  const payload = currentPayload()
  previewing.value = true
  preview.value = null
  try {
    const result = await previewAuthorityPermissions(payload)
    if (sequence !== previewSequence || stopped) return false
    if (result.code !== 0) {
      previewError.value = result.msg || '无法预览，请检查资源和版本后重试'
      return false
    }
    preview.value = result.data
    previewError.value = ''
    return true
  } catch {
    if (sequence === previewSequence) previewError.value = '预览失败，请重试'
    return false
  } finally {
    if (sequence === previewSequence) previewing.value = false
  }
}

const reload = async () => {
  if (!loading.value && dirty.value) {
    try {
      await ElMessageBox.confirm('重新加载会放弃尚未保存的草稿。是否继续？', '重新加载权限', { type: 'warning' })
    } catch {
      return
    }
  }
  clearTimeout(previewTimer)
  previewSequence += 1
  preview.value = null
  previewing.value = false
  loading.value = true
  try {
    const [permissionResult, catalogResult] = await Promise.all([
      getAuthorityPermissions({ authorityId: props.row.authorityId }),
      getPermissionCatalog()
    ])
    if (permissionResult.code !== 0 || catalogResult.code !== 0) return
    const allGroups = []
    let page = 1
    let total = 0
    do {
      const result = await getPermissionGroupList({ page, pageSize: 100 })
      if (result.code !== 0) return
      const pageGroups = result.data.list || []
      allGroups.push(...pageGroups)
      total = result.data.total || 0
      page += 1
      if (!pageGroups.length) break
    } while (allGroups.length < total)
    const attached = permissionResult.data.permissionGroups || []
    const combined = new Map(allGroups.map((group) => [group.ID, group]))
    attached.forEach((group) => combined.set(group.ID, group))
    groups.value = [...combined.values()]
    catalog.value = catalogResult.data
    draft.value = authorityPermissionDraft(props.row.authorityId, permissionResult.data)
    original.value = JSON.stringify(draft.value)
    preview.value = permissionResult.data
  } finally {
    loading.value = false
  }
}

watch(draft, () => {
  if (loading.value || applying) return
  clearTimeout(previewTimer)
  // 立即令旧预览失效，避免新草稿在请求返回前保存旧结果。
  previewSequence += 1
  preview.value = null
  previewTimer = setTimeout(updatePreview, 250)
}, { deep: true, flush: 'sync' })

const openSaveConfirm = async () => {
  clearTimeout(previewTimer)
  if (!await updatePreview()) return
  if (hasAccessiblePage.value && !homeMenus.value.some((menu) => menu.name === draft.value.defaultRouter)) {
    activeTab.value = 'effective'
    ElMessage.warning('请选择最终授权范围内的默认首页')
    return
  }
  if (!hasAccessiblePage.value) draft.value.defaultRouter = ''
  confirmVisible.value = true
}

const save = async () => {
  saving.value = true
  clearTimeout(previewTimer)
  try {
    const result = await saveAuthorityPermissions(currentPayload())
    if (result.code !== 0) return
    confirmVisible.value = false
    applying = true
    draft.value = authorityPermissionDraft(props.row.authorityId, result.data)
    original.value = JSON.stringify(draft.value)
    preview.value = result.data
    applying = false
    emit('saved', result.data)
    ElMessage.success('权限已保存，已立即生效')
    emitter.emit('permissions-saved', { authorityIds: [props.row.authorityId] })
  } finally {
    saving.value = false
  }
}

const inspectGroup = async (group) => {
  const result = await getPermissionGroup({ ID: group.ID })
  if (result.code === 0) {
    inspectedGroup.value = result.data
    groupVisible.value = true
  }
}

const beforeClose = async (done) => {
  if (saving.value) return
  if (dirty.value) {
    try {
      await ElMessageBox.confirm('尚有未保存的权限修改，关闭将放弃草稿。是否关闭？', '关闭权限配置', { type: 'warning' })
    } catch {
      return
    }
  }
  done()
}
defineExpose({ beforeClose })
reload()
onBeforeUnmount(() => {
  stopped = true
  previewSequence += 1
  clearTimeout(previewTimer)
})
</script>
