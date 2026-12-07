<template>
  <div v-loading="dashboardLoading || saving" class="flex flex-col">
    <template v-if="dashboardMode === 'list'">
      <section class="kma-table-box">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="text-sm text-[var(--el-text-color-secondary)]">
            共 {{ dashboardPagination.total }} 个看板
          </div>
          <div class="kma-btn-list">
            <el-button v-if="btnAuth.dashboardCreate" type="primary" @click="openDashboardSettings(true)">
              <svg-icon icon="lucide:plus" class="mr-1 h-4 w-4" />
              新建看板
            </el-button>
          </div>
        </div>
        <el-table v-loading="listLoading" :data="dashboardList" row-key="ID">
          <el-table-column prop="name" label="名称" min-width="180" show-overflow-tooltip />
          <el-table-column prop="code" label="Code" min-width="160" show-overflow-tooltip />
          <el-table-column prop="description" label="描述" min-width="240" show-overflow-tooltip />
          <el-table-column label="状态" width="100">
            <template #default="{ row }">
              <el-tag :type="row.status === 'enabled' ? 'success' : 'info'" effect="plain">
                {{ row.status === 'enabled' ? '启用' : '停用' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" fixed="right" width="240">
            <template #default="{ row }">
              <el-button link type="primary" @click="openDashboard(row, 'view')">
                <svg-icon icon="lucide:eye" class="mr-1 h-4 w-4" />
                查看
              </el-button>
              <el-button
                v-if="dashboardActions(row).edit"
                link
                type="primary"
                @click="openDashboard(row, 'edit')"
              >
                <svg-icon icon="lucide:pencil" class="mr-1 h-4 w-4" />
                编辑
              </el-button>
              <el-button
                v-if="dashboardActions(row).delete"
                link
                type="danger"
                @click="removeDashboard(row)"
              >
                <svg-icon icon="lucide:trash-2" class="mr-1 h-4 w-4" />
                删除
              </el-button>
            </template>
          </el-table-column>
        </el-table>
        <div class="kma-pagination">
          <el-pagination
            v-model:current-page="dashboardPagination.page"
            v-model:page-size="dashboardPagination.pageSize"
            :page-sizes="[10, 20, 50, 100]"
            :total="dashboardPagination.total"
            layout="total, sizes, prev, pager, next, jumper"
            @current-change="loadDashboardList"
            @size-change="handleDashboardPageSizeChange"
          />
        </div>
      </section>
    </template>

    <template v-else-if="currentDashboard">
      <section class="kma-table-box sticky top-0 z-20">
        <div class="flex min-w-0 flex-wrap items-center justify-between gap-3">
          <div class="flex min-w-0 items-center gap-2">
            <el-button title="返回看板列表" @click="returnToDashboardList">
              <svg-icon icon="lucide:arrow-left" class="h-4 w-4" />
            </el-button>
            <div class="flex min-w-0 flex-wrap items-center gap-2">
              <h2 class="m-0 text-lg font-semibold leading-snug text-[var(--el-text-color-primary)]">
                {{ currentDashboard.name }}
              </h2>
              <el-tag v-if="dashboardMode === 'view'" type="info" effect="plain">只读</el-tag>
              <el-tag v-if="currentDashboard.status !== 'enabled'" type="info" effect="plain">已停用</el-tag>
              <span
                v-if="currentDashboard.description"
                class="max-w-90 truncate text-sm text-[var(--el-text-color-secondary)] max-[1100px]:hidden"
              >
                {{ currentDashboard.description }}
              </span>
            </div>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <el-button title="刷新" :loading="running" @click="runCurrentDashboard">
              <svg-icon icon="lucide:refresh-cw" class="h-4 w-4" />
            </el-button>
            <el-button
              v-if="dashboardMode === 'view' && dashboardActions(currentDashboard).edit"
              @click="switchToEditMode"
            >
              <svg-icon icon="lucide:pencil" class="mr-1 h-4 w-4" />
              编辑
            </el-button>
            <el-button v-if="canEditDashboard" @click="openDashboardSettings(false)">
              <svg-icon icon="lucide:settings-2" class="mr-1 h-4 w-4" />
              看板设置
            </el-button>
          </div>
        </div>
      </section>

      <section v-if="currentDashboard.variables?.length" class="kma-search-box dashboard-variable-bar">
        <div class="flex flex-wrap items-end gap-3 pb-4">
          <div
            v-for="variable in currentDashboard.variables"
            :key="variable.ID || variable.name"
            class="variable-control"
          >
            <label>{{ variable.label }}</label>
            <el-input-number
              v-if="['integer', 'number'].includes(variable.type)"
              v-model="variableValues[variable.name]"
              controls-position="right"
            />
            <el-select
              v-else-if="variable.type === 'boolean'"
              v-model="variableValues[variable.name]"
              clearable
            >
              <el-option label="是" :value="true" />
              <el-option label="否" :value="false" />
            </el-select>
            <el-date-picker
              v-else-if="variable.type === 'date'"
              v-model="variableValues[variable.name]"
              type="date"
              value-format="YYYY-MM-DD"
            />
            <el-date-picker
              v-else-if="variable.type === 'datetime'"
              v-model="variableValues[variable.name]"
              type="datetime"
              value-format="YYYY-MM-DD HH:mm:ss"
            />
            <el-date-picker
              v-else-if="variable.type === 'date_range'"
              v-model="variableValues[variable.name]"
              type="daterange"
              value-format="YYYY-MM-DD"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
            />
            <el-select
              v-else-if="variable.type === 'select' || variable.type === 'multi_select'"
              v-model="variableValues[variable.name]"
              :multiple="variable.type === 'multi_select'"
              clearable
              filterable
            >
              <el-option
                v-for="option in variable.options || []"
                :key="String(option.value)"
                :label="option.label"
                :value="option.value"
              />
            </el-select>
            <el-input
              v-else
              v-model="variableValues[variable.name]"
              clearable
              @keyup.enter="runCurrentDashboard"
            />
          </div>
          <div class="flex items-center gap-2">
            <el-button type="primary" :loading="running" @click="runCurrentDashboard">
              <svg-icon icon="lucide:search" class="mr-1 h-4 w-4" />
              查询
            </el-button>
            <el-button @click="resetVariables">
              <svg-icon icon="lucide:rotate-ccw" class="mr-1 h-4 w-4" />
              重置
            </el-button>
          </div>
        </div>
      </section>

      <section class="flex flex-wrap items-center justify-between gap-2 px-1 py-2">
        <div class="flex flex-wrap items-center gap-2 text-sm text-[var(--el-text-color-secondary)]">
          <span>{{ currentDashboard.panels.length }} 个图表</span>
          <span v-if="lastUpdated">更新于 {{ lastUpdated }}</span>
          <span v-if="currentDashboard.refreshInterval > 0">每 {{ currentDashboard.refreshInterval }} 秒刷新</span>
          <el-tag v-if="layoutEditing" size="small" type="warning" effect="plain">布局编辑中</el-tag>
        </div>
        <div v-if="canEditDashboard" class="flex flex-wrap items-center gap-2">
          <template v-if="layoutEditing">
            <el-button @click="cancelLayoutEditing">取消</el-button>
            <el-button type="primary" :loading="saving" @click="saveLayout">
              <svg-icon icon="lucide:save" class="mr-1 h-4 w-4" />
              保存布局
            </el-button>
          </template>
          <template v-else>
            <el-button :disabled="!currentDashboard.panels.length" @click="startLayoutEditing">
              <svg-icon icon="lucide:move" class="mr-1 h-4 w-4" />
              调整布局
            </el-button>
            <el-button type="primary" plain @click="openPanelEditor()">
              <svg-icon icon="lucide:panel-top-open" class="mr-1 h-4 w-4" />
              添加图表
            </el-button>
          </template>
        </div>
      </section>

      <div
        v-if="currentDashboard.panels.length"
        ref="panelGridRef"
        class="grid-stack panel-grid"
        :class="{ 'layout-editing': layoutEditing }"
        :style="{ '--dashboard-grid-margin': `${DASHBOARD_GRID_MARGIN}px` }"
      >
        <article
          v-for="(panel, index) in currentDashboard.panels"
          :key="panel.ID || `${panel.title}-${index}`"
          class="grid-stack-item"
          :gs-id="panelGridKey(panel, index)"
          :gs-x="panel.layout.x"
          :gs-y="panel.layout.y"
          :gs-w="panel.layout.w"
          :gs-h="panel.layout.h"
          :gs-min-w="4"
          :gs-min-h="3"
          :gs-max-h="12"
        >
          <div class="grid-stack-item-content dashboard-panel">
            <header class="panel-header">
              <div class="panel-title">
                <strong>{{ panel.title }}</strong>
                <span>{{ panel.datasetCode }}</span>
              </div>
              <div class="panel-actions">
                <span v-if="layoutEditing" class="panel-drag-handle" title="拖拽移动">
                  <svg-icon icon="lucide:grip-vertical" class="h-4 w-4" />
                </span>
                <template v-else>
                  <el-button text title="刷新图表" :loading="panelLoading.has(panel.ID)" @click="runSinglePanel(panel)">
                    <svg-icon icon="lucide:refresh-cw" class="h-4 w-4" />
                  </el-button>
                  <el-button v-if="canEditDashboard" text title="编辑图表" @click="openPanelEditor(panel, index)">
                    <svg-icon icon="lucide:pencil" class="h-4 w-4" />
                  </el-button>
                  <el-button v-if="canEditDashboard" text type="danger" title="删除图表" @click="removePanel(index)">
                    <svg-icon icon="lucide:trash-2" class="h-4 w-4" />
                  </el-button>
                </template>
              </div>
            </header>
            <div class="panel-content">
              <ChartRenderer
                :panel="panel"
                :panel-result="panelResults[panel.ID] || {}"
                :loading="running || panelLoading.has(panel.ID)"
              />
            </div>
          </div>
        </article>
      </div>
      <div v-else class="dashboard-empty">
        <el-empty description="暂无图表">
          <el-button v-if="canEditDashboard" type="primary" @click="openPanelEditor()">添加图表</el-button>
        </el-empty>
      </div>
    </template>

    <div v-else class="dashboard-empty dashboard-empty-page">
      <el-empty description="看板加载失败">
        <el-button @click="returnToDashboardList">返回列表</el-button>
      </el-empty>
    </div>

    <el-drawer
      v-model="settingsVisible"
      :title="settingsForm.ID ? '看板设置' : '新建看板'"
      size="min(680px, 100%)"
      destroy-on-close
    >
      <el-form ref="settingsFormRef" :model="settingsForm" :rules="settingsRules" label-position="top">
        <div class="settings-grid">
          <el-form-item label="名称" prop="name">
            <el-input v-model="settingsForm.name" maxlength="128" />
          </el-form-item>
          <el-form-item label="Code" prop="code">
            <el-input v-model="settingsForm.code" :disabled="Boolean(settingsForm.ID)" maxlength="64" />
          </el-form-item>
        </div>
        <el-form-item label="描述">
          <el-input v-model="settingsForm.description" type="textarea" :rows="2" maxlength="1024" show-word-limit />
        </el-form-item>
        <div class="settings-grid">
          <el-form-item label="状态">
            <el-radio-group v-model="settingsForm.status">
              <el-radio-button value="enabled">启用</el-radio-button>
              <el-radio-button value="disabled">停用</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="自动刷新">
            <el-select v-model="settingsForm.refreshInterval">
              <el-option label="关闭" :value="0" />
              <el-option label="15 秒" :value="15" />
              <el-option label="30 秒" :value="30" />
              <el-option label="1 分钟" :value="60" />
              <el-option label="5 分钟" :value="300" />
            </el-select>
          </el-form-item>
        </div>

        <div class="settings-section-header">
          <strong>搜索条件</strong>
          <el-button plain @click="addVariable">
            <svg-icon icon="lucide:plus" class="mr-1 h-4 w-4" />
            添加
          </el-button>
        </div>
        <div v-if="settingsForm.variables.length" class="variable-editor-list">
          <div v-for="(variable, index) in settingsForm.variables" :key="variable._key || variable.ID || index" class="variable-editor">
            <div class="variable-editor-head">
              <span>条件 {{ index + 1 }}</span>
              <el-button text type="danger" title="删除条件" @click="settingsForm.variables.splice(index, 1)">
                <svg-icon icon="lucide:trash-2" class="h-4 w-4" />
              </el-button>
            </div>
            <div class="settings-grid">
              <el-form-item label="数据集" required>
                <el-select v-model="variable.datasetCode" filterable @change="handleVariableDatasetChange(variable)">
                  <el-option v-for="item in publishedDatasets" :key="item.code" :label="`${item.name} (${item.code})`" :value="item.code" />
                </el-select>
              </el-form-item>
              <el-form-item label="Dataset 参数" required>
                <el-select v-model="variable.parameter" filterable :loading="variableDescriptionLoading" @change="handleVariableParameterChange(variable)">
                  <el-option
                    v-for="parameter in parametersFor(variable.datasetCode)"
                    :key="parameter.name"
                    :label="parameter.label || parameter.name"
                    :value="parameter.name"
                  />
                </el-select>
              </el-form-item>
              <el-form-item label="显示名称" required>
                <el-input v-model="variable.label" />
              </el-form-item>
              <el-form-item label="变量名" required>
                <el-input v-model="variable.name" />
              </el-form-item>
            </div>
            <el-form-item label="默认值">
              <el-select
                v-if="variable.type === 'select' || variable.type === 'multi_select'"
                v-model="variable.defaultValue"
                :multiple="variable.type === 'multi_select'"
                clearable
                filterable
              >
                <el-option v-for="option in variable.options || []" :key="String(option.value)" :label="option.label" :value="option.value" />
              </el-select>
              <el-date-picker
                v-else-if="variable.type === 'date_range'"
                v-model="variable.defaultValue"
                type="daterange"
                value-format="YYYY-MM-DD"
                range-separator="至"
              />
              <el-date-picker v-else-if="variable.type === 'date'" v-model="variable.defaultValue" type="date" value-format="YYYY-MM-DD" />
              <el-input-number v-else-if="['integer', 'number'].includes(variable.type)" v-model="variable.defaultValue" controls-position="right" />
              <el-input v-else v-model="variable.defaultValue" clearable />
            </el-form-item>
          </div>
        </div>
        <el-empty v-else description="暂无搜索条件" :image-size="56" />

        <template v-if="!settingsForm.ID || canManageDashboard">
          <div class="settings-section-header">
            <strong>角色授权</strong>
          </div>
          <div v-if="settingsForm.grants.length" class="grant-list">
            <div v-for="(grant, index) in settingsForm.grants" :key="grant.authorityID" class="grant-row">
              <span>{{ authorityName(grant.authorityID) }}</span>
              <el-checkbox v-model="grant.canView" disabled>查看</el-checkbox>
              <el-checkbox v-model="grant.canEdit" @change="normalizeGrant(grant)">编辑</el-checkbox>
              <el-checkbox v-model="grant.canManage" @change="normalizeGrant(grant)">管理</el-checkbox>
              <el-button text type="danger" title="移除授权" @click="settingsForm.grants.splice(index, 1)">
                <svg-icon icon="lucide:trash-2" class="h-4 w-4" />
              </el-button>
            </div>
          </div>
          <div class="grant-add">
            <el-select v-model="selectedAuthorityID" filterable clearable placeholder="选择角色" :loading="authorityLoading">
              <el-option
                v-for="authority in availableAuthorities"
                :key="authority.id"
                :label="`${authority.name} (#${authority.id})`"
                :value="authority.id"
              />
            </el-select>
            <el-button plain :disabled="!selectedAuthorityID" @click="addGrant">
              <svg-icon icon="lucide:plus" class="mr-1 h-4 w-4" />
              添加角色
            </el-button>
          </div>
        </template>
      </el-form>
      <template #footer>
        <el-button @click="settingsVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveDashboardSettings">保存</el-button>
      </template>
    </el-drawer>

    <PanelEditor
      v-model="panelEditorVisible"
      :panel="editingPanel"
      :datasets="datasets"
      @confirm="savePanel"
    />
  </div>
</template>

<script setup>
  import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import { GridStack } from 'gridstack'
  import 'gridstack/dist/gridstack.min.css'
  import { getAuthorityList } from '@/api/authority'
  import { useBtnAuth } from '@/utils/btnAuth'
  import { describeDataset, getDatasetList } from '@/plugin/dataset/api/dataset'
  import {
    createDashboard,
    deleteDashboard,
    findDashboard,
    getDashboardList,
    runDashboard,
    runPanel,
    updateDashboard
  } from '@/plugin/dashboard/api/dashboard'
  import ChartRenderer from '@/plugin/dashboard/components/chartRenderer.vue'
  import PanelEditor from '@/plugin/dashboard/components/panelEditor.vue'
  import {
    applyGridLayout,
    cloneValue,
    createEmptyDashboard,
    createEmptyPanel,
    DASHBOARD_GRID_CELL_HEIGHT,
    DASHBOARD_GRID_COLUMNS,
    DASHBOARD_GRID_MARGIN,
    hydrateDashboard,
    normalizePanelLayout,
    normalizeParameterDefault,
    panelGridKey,
    parseParameterOptions
  } from '@/plugin/dashboard/utils/dashboard'
  import {
    canEditDashboardMode,
    dashboardRouteLocation,
    resolveDashboardRoute,
    resolveDashboardItemActions
  } from '@/plugin/dashboard/utils/dashboard-view'

  defineOptions({ name: 'VisualDashboard' })

  const btnAuth = useBtnAuth()
  const route = useRoute()
  const router = useRouter()

  const listLoading = ref(false)
  const dashboardLoading = ref(false)
  const running = ref(false)
  const saving = ref(false)
  const dashboardList = ref([])
  const dashboardMode = ref('list')
  const dashboardPagination = reactive({ page: 1, pageSize: 20, total: 0 })
  const currentDashboardID = ref()
  const currentDashboard = ref(null)
  const datasets = ref([])
  const panelResults = reactive({})
  const panelLoading = reactive(new Set())
  const variableValues = reactive({})
  const lastUpdated = ref('')
  const layoutEditing = ref(false)
  const panelGridRef = ref()
  const settingsVisible = ref(false)
  const settingsFormRef = ref()
  const settingsForm = reactive(createEmptyDashboard())
  const variableDescriptions = reactive({})
  const variableDescriptionLoading = ref(false)
  const panelEditorVisible = ref(false)
  const editingPanel = ref(createEmptyPanel())
  const editingPanelIndex = ref(-1)
  const authorities = ref([])
  const selectedAuthorityID = ref()
  const authorityLoading = ref(false)
  let refreshTimer
  let variableKey = 0
  let dashboardLoadSequence = 0
  let dashboardRunSequence = 0
  let dashboardRunController
  let panelGrid
  let layoutSnapshot
  const panelRunControllers = new Map()

  const settingsRules = {
    name: [{ required: true, message: '请输入看板名称', trigger: 'blur' }],
    code: [
      { required: true, message: '请输入看板 Code', trigger: 'blur' },
      { pattern: /^[A-Za-z][A-Za-z0-9_-]{1,63}$/, message: 'Code 需以字母开头，只能包含字母、数字、下划线和连字符', trigger: 'blur' }
    ]
  }

  const publishedDatasets = computed(() => datasets.value.filter((item) => item.status === 'enabled' && item.publishedRevision))
  const dashboardActions = (dashboard) => resolveDashboardItemActions(dashboard, btnAuth)
  const canEditDashboard = computed(() => canEditDashboardMode(dashboardMode.value, currentDashboard.value, btnAuth))
  const canManageDashboard = computed(() => Boolean(
    dashboardMode.value === 'edit' && dashboardActions(currentDashboard.value).delete
  ))
  const availableAuthorities = computed(() => {
    const granted = new Set((settingsForm.grants || []).map((item) => Number(item.authorityID)))
    return authorities.value.filter((item) => !granted.has(item.id))
  })

  const destroyPanelGrid = () => {
    if (!panelGrid) return
    panelGrid.destroy(false)
    panelGrid = undefined
  }

  const panelGridNodes = () => {
    if (!panelGrid) return []
    return panelGrid.save(false).map((node) => ({
      id: String(node.id),
      x: node.x,
      y: node.y,
      w: node.w,
      h: node.h
    }))
  }

  const syncPanelLayoutsFromGrid = () => {
    if (!layoutEditing.value || !currentDashboard.value) return
    const nodesByID = new Map(panelGridNodes().map((node) => [node.id, node]))
    currentDashboard.value.panels.forEach((panel, index) => {
      const node = nodesByID.get(panelGridKey(panel, index))
      if (node) panel.layout = normalizePanelLayout({ ...panel.layout, ...node }, index)
    })
  }

  const initializePanelGrid = async () => {
    destroyPanelGrid()
    await nextTick()
    if (!panelGridRef.value || !currentDashboard.value?.panels.length) return
    panelGrid = GridStack.init({
      column: DASHBOARD_GRID_COLUMNS,
      cellHeight: DASHBOARD_GRID_CELL_HEIGHT,
      margin: DASHBOARD_GRID_MARGIN,
      animate: true,
      float: false,
      staticGrid: !layoutEditing.value,
      handle: '.panel-drag-handle',
      alwaysShowResizeHandle: layoutEditing.value,
      resizable: { handles: 'se' },
      columnOpts: {
        breakpoints: [{ w: 900, c: 1, layout: 'list' }]
      }
    }, panelGridRef.value)
    panelGrid.on('change', syncPanelLayoutsFromGrid)
  }

  const loadDatasets = async () => {
    const res = await getDatasetList({ page: 1, pageSize: 100, status: 'enabled' })
    if (res.code === 0) datasets.value = res.data.list || []
  }

  const loadDashboardList = async () => {
    listLoading.value = true
    try {
      const res = await getDashboardList({
        page: dashboardPagination.page,
        pageSize: dashboardPagination.pageSize
      })
      if (res.code !== 0) return
      dashboardList.value = res.data.list || []
      dashboardPagination.total = res.data.total || 0
    } finally {
      listLoading.value = false
    }
  }

  const handleDashboardPageSizeChange = () => {
    dashboardPagination.page = 1
    loadDashboardList()
  }

  const openDashboard = async (dashboard, mode) => {
    const actions = dashboardActions(dashboard)
    if (!actions.view || (mode === 'edit' && !actions.edit)) return
    await router.push(dashboardRouteLocation(dashboard.ID, mode))
  }

  const clearDashboardState = () => {
    dashboardLoadSequence++
    dashboardMode.value = 'list'
    currentDashboardID.value = undefined
    currentDashboard.value = null
    lastUpdated.value = ''
    layoutEditing.value = false
    layoutSnapshot = undefined
    clearInterval(refreshTimer)
    cancelDashboardRun()
    cancelPanelRuns()
    clearPanelResults()
    destroyPanelGrid()
  }

  const returnToDashboardList = async () => {
    await router.push({ name: 'visualDashboard' })
  }

  const switchToEditMode = async () => {
    if (!dashboardActions(currentDashboard.value).edit) return
    await router.push(dashboardRouteLocation(currentDashboard.value.ID, 'edit'))
  }

  const syncDashboardRoute = async () => {
    const target = resolveDashboardRoute(route)
    if (target.mode === 'list') {
      clearDashboardState()
      if (route.name !== 'visualDashboard') {
        await router.replace({ name: 'visualDashboard' })
        return
      }
      await loadDashboardList()
      return
    }

    const dashboardUnchanged = currentDashboardID.value === target.dashboardID && currentDashboard.value
    dashboardMode.value = target.mode
    currentDashboardID.value = target.dashboardID
    if (dashboardUnchanged) {
      if (target.mode === 'edit' && !datasets.value.length) await loadDatasets()
      return
    }
    currentDashboard.value = null
    await loadDashboard(target.dashboardID)
  }

  const loadDashboard = async (id) => {
    if (!id) return
    const sequence = ++dashboardLoadSequence
    layoutEditing.value = false
    layoutSnapshot = undefined
    cancelDashboardRun()
    cancelPanelRuns()
    dashboardLoading.value = true
    try {
      const res = await findDashboard({ id })
      if (res.code !== 0 || sequence !== dashboardLoadSequence || id !== currentDashboardID.value) return
      currentDashboard.value = hydrateDashboard(res.data)
      const shouldFallbackToView = dashboardMode.value === 'edit' && !dashboardActions(currentDashboard.value).edit
      if (shouldFallbackToView) dashboardMode.value = 'view'
      initializeVariableValues()
      clearPanelResults()
      configureAutoRefresh()
      await initializePanelGrid()
      if (canEditDashboard.value && !datasets.value.length) await loadDatasets()
      if (currentDashboard.value.status === 'enabled' && currentDashboard.value.panels.length) {
        await runCurrentDashboard()
      }
      if (shouldFallbackToView) {
        await router.replace(dashboardRouteLocation(id, 'view'))
      }
    } finally {
      if (sequence === dashboardLoadSequence) dashboardLoading.value = false
    }
  }

  const clearPanelResults = () => {
    Object.keys(panelResults).forEach((key) => delete panelResults[key])
  }

  const initializeVariableValues = () => {
    Object.keys(variableValues).forEach((key) => delete variableValues[key])
    for (const variable of currentDashboard.value?.variables || []) {
      variableValues[variable.name] = cloneValue(normalizeParameterDefault(variable.type, variable.defaultValue))
    }
  }

  const resetVariables = () => {
    initializeVariableValues()
    runCurrentDashboard()
  }

  const cancelDashboardRun = () => {
    dashboardRunSequence++
    dashboardRunController?.abort()
    dashboardRunController = undefined
    running.value = false
  }

  const cancelPanelRuns = () => {
    for (const controller of panelRunControllers.values()) controller.abort()
    panelRunControllers.clear()
    panelLoading.clear()
  }

  const runCurrentDashboard = async () => {
    if (!currentDashboard.value?.ID || currentDashboard.value.status !== 'enabled') return
    const dashboardID = currentDashboard.value.ID
    const sequence = ++dashboardRunSequence
    dashboardRunController?.abort()
    const controller = new AbortController()
    dashboardRunController = controller
    running.value = true
    try {
      const res = await runDashboard({ dashboardID, variables: cloneValue(variableValues) }, { signal: controller.signal })
      if (res.code !== 0 || sequence !== dashboardRunSequence || dashboardID !== currentDashboard.value?.ID) return
      clearPanelResults()
      for (const item of res.data.results || []) panelResults[item.panelID] = item
      lastUpdated.value = new Date().toLocaleTimeString('zh-CN', { hour12: false })
    } catch (error) {
      if (error?.name !== 'CanceledError' && error?.code !== 'ERR_CANCELED') console.error(error)
    } finally {
      if (sequence === dashboardRunSequence) {
        running.value = false
        dashboardRunController = undefined
      }
    }
  }

  const runSinglePanel = async (panel) => {
    if (!panel.ID || panelLoading.has(panel.ID)) return
    const dashboardID = currentDashboard.value?.ID
    const controller = new AbortController()
    panelRunControllers.set(panel.ID, controller)
    panelLoading.add(panel.ID)
    try {
      const res = await runPanel({ panelID: panel.ID, variables: cloneValue(variableValues) }, { signal: controller.signal })
      if (res.code === 0 && dashboardID === currentDashboard.value?.ID && panelRunControllers.get(panel.ID) === controller) {
        panelResults[panel.ID] = res.data
      }
    } catch (error) {
      if (error?.name !== 'CanceledError' && error?.code !== 'ERR_CANCELED') console.error(error)
    } finally {
      if (panelRunControllers.get(panel.ID) === controller) {
        panelRunControllers.delete(panel.ID)
        panelLoading.delete(panel.ID)
      }
    }
  }

  const configureAutoRefresh = () => {
    clearInterval(refreshTimer)
    const seconds = currentDashboard.value?.refreshInterval || 0
    if (seconds > 0) {
      refreshTimer = setInterval(() => {
        if (!document.hidden && !running.value) runCurrentDashboard()
      }, seconds * 1000)
    }
  }

  const startLayoutEditing = async () => {
    if (!canEditDashboard.value || !currentDashboard.value?.panels.length) return
    if ((panelGridRef.value?.clientWidth || 0) < 900) {
      ElMessage.warning('请在更宽的窗口中调整看板布局')
      return
    }
    layoutSnapshot = cloneValue(currentDashboard.value.panels)
    layoutEditing.value = true
    await initializePanelGrid()
  }

  const cancelLayoutEditing = async () => {
    if (layoutSnapshot) currentDashboard.value.panels = cloneValue(layoutSnapshot)
    layoutSnapshot = undefined
    layoutEditing.value = false
    await initializePanelGrid()
  }

  const saveLayout = async () => {
    syncPanelLayoutsFromGrid()
    const next = hydrateDashboard(currentDashboard.value)
    next.panels = applyGridLayout(next.panels, panelGridNodes())
    layoutEditing.value = false
    const saved = await persistCurrent(next, '布局已保存')
    if (saved) {
      layoutSnapshot = undefined
      return
    }
    layoutEditing.value = true
    await initializePanelGrid()
  }

  const openDashboardSettings = async (create) => {
    if (create ? !btnAuth.dashboardCreate : !canEditDashboard.value) return
    if (!datasets.value.length) await loadDatasets()
    const source = create ? createEmptyDashboard() : hydrateDashboard(currentDashboard.value || {})
    Object.assign(settingsForm, source)
    settingsForm.variables = (source.variables || []).map((item) => ({ ...cloneValue(item), _key: ++variableKey }))
    settingsForm.grants = cloneValue(source.grants || [])
    settingsVisible.value = true
    if (create || canManageDashboard.value) await loadAuthorities()
    const codes = [...new Set(settingsForm.variables.map((item) => item.datasetCode).filter(Boolean))]
    await Promise.all(codes.map(loadVariableDescription))
  }

  const flattenAuthorities = (nodes, result = []) => {
    for (const node of nodes || []) {
      const id = Number(node.authorityId || node.ID || node.id)
      if (id) result.push({ id, name: node.authorityName || node.name || `角色 #${id}` })
      flattenAuthorities(node.children, result)
    }
    return result
  }

  const loadAuthorities = async () => {
    if (authorities.value.length) return
    authorityLoading.value = true
    try {
      const res = await getAuthorityList()
      if (res.code === 0) authorities.value = flattenAuthorities(res.data)
    } finally {
      authorityLoading.value = false
    }
  }

  const authorityName = (id) => authorities.value.find((item) => item.id === Number(id))?.name || `角色 #${id}`

  const normalizeGrant = (grant) => {
    if (grant.canManage) grant.canEdit = true
    if (grant.canEdit) grant.canView = true
  }

  const addGrant = () => {
    const authorityID = Number(selectedAuthorityID.value)
    if (!authorityID || settingsForm.grants.some((item) => Number(item.authorityID) === authorityID)) return
    settingsForm.grants.push({ authorityID, canView: true, canEdit: false, canManage: false })
    selectedAuthorityID.value = undefined
  }

  const addVariable = () => {
    settingsForm.variables.push({
      _key: ++variableKey,
      ID: 0,
      name: '',
      label: '',
      type: 'string',
      datasetCode: '',
      parameter: '',
      defaultValue: '',
      options: [],
      required: false,
      sort: settingsForm.variables.length
    })
  }

  const loadVariableDescription = async (code) => {
    if (!code || variableDescriptions[code]) return
    variableDescriptionLoading.value = true
    try {
      const res = await describeDataset({ code })
      if (res.code === 0) variableDescriptions[code] = res.data
    } finally {
      variableDescriptionLoading.value = false
    }
  }

  const parametersFor = (code) => variableDescriptions[code]?.parameters || []

  const handleVariableDatasetChange = async (variable) => {
    variable.parameter = ''
    variable.defaultValue = ''
    variable.options = []
    await loadVariableDescription(variable.datasetCode)
  }

  const handleVariableParameterChange = (variable) => {
    const parameter = parametersFor(variable.datasetCode).find((item) => item.name === variable.parameter)
    if (!parameter) return
    variable.type = parameter.type || 'string'
    variable.label = variable.label || parameter.label || parameter.name
    variable.name = variable.name || `${variable.datasetCode}_${parameter.name}`.replace(/[^A-Za-z0-9_]/g, '_')
    variable.required = parameter.required
    variable.options = parseParameterOptions(parameter.optionsJSON)
    if (variable.defaultValue === '' || variable.defaultValue === undefined) {
      variable.defaultValue = normalizeParameterDefault(variable.type, parameter.defaultValue)
    }
  }

  const serializableDashboard = (source) => {
    const payload = {
      ID: source.ID || 0,
      version: source.version || 0,
      name: source.name,
      code: source.code,
      description: source.description || '',
      status: source.status || 'enabled',
      refreshInterval: source.refreshInterval || 0,
      layout: source.layout || { columns: 24 },
      panels: cloneValue(source.panels || []),
      variables: cloneValue(source.variables || []).map(({ _key, ...item }, index) => ({ ...item, sort: index }))
    }
    if (!source.ID || canManageDashboard.value) payload.grants = cloneValue(source.grants || [])
    return payload
  }

  const reloadAfterConflict = async (res) => {
    if (res?.data?.reason !== 'conflict') return false
    settingsVisible.value = false
    panelEditorVisible.value = false
    await loadDashboard(currentDashboardID.value)
    return true
  }

  const saveDashboardSettings = async () => {
    try {
      await settingsFormRef.value?.validate()
    } catch (_) {
      return
    }
    if (settingsForm.variables.some((item) => !item.name || !item.label || !item.datasetCode || !item.parameter || !item.type)) {
      ElMessage.warning('请完善搜索条件配置')
      return
    }
    saving.value = true
    try {
      const payload = serializableDashboard(settingsForm)
      const res = payload.ID ? await updateDashboard(payload) : await createDashboard(payload)
      if (res.code !== 0) {
        await reloadAfterConflict(res)
        return
      }
      ElMessage.success(payload.ID ? '看板设置已保存' : '看板已创建')
      settingsVisible.value = false
      await loadDashboardList()
      await openDashboard(res.data, 'edit')
    } finally {
      saving.value = false
    }
  }

  const openPanelEditor = async (panel, index = -1) => {
    if (!canEditDashboard.value) return
    if (!datasets.value.length) await loadDatasets()
    editingPanel.value = panel ? cloneValue(panel) : createEmptyPanel()
    editingPanelIndex.value = index
    panelEditorVisible.value = true
  }

  const persistCurrent = async (nextDashboard, message) => {
    saving.value = true
    try {
      const res = await updateDashboard(serializableDashboard(nextDashboard))
      if (res.code !== 0) {
        await reloadAfterConflict(res)
        return false
      }
      currentDashboard.value = hydrateDashboard(res.data)
      currentDashboardID.value = res.data.ID
      initializeVariableValues()
      clearPanelResults()
      configureAutoRefresh()
      await initializePanelGrid()
      ElMessage.success(message)
      if (currentDashboard.value.status === 'enabled' && currentDashboard.value.panels.length) await runCurrentDashboard()
      return true
    } finally {
      saving.value = false
    }
  }

  const savePanel = async (panel) => {
    const next = hydrateDashboard(currentDashboard.value)
    if (editingPanelIndex.value >= 0) next.panels.splice(editingPanelIndex.value, 1, panel)
    else {
      const nextY = next.panels.reduce((bottom, item) => (
        Math.max(bottom, item.layout.y + item.layout.h)
      ), 0)
      panel.layout = normalizePanelLayout({ ...panel.layout, x: 0, y: nextY }, next.panels.length)
      next.panels.push(panel)
    }
    await persistCurrent(next, editingPanelIndex.value >= 0 ? '图表已更新' : '图表已添加')
  }

  const removePanel = async (index) => {
    await ElMessageBox.confirm(`确认删除图表“${currentDashboard.value.panels[index].title}”吗？`, '删除图表', { type: 'warning' })
    const next = hydrateDashboard(currentDashboard.value)
    next.panels.splice(index, 1)
    await persistCurrent(next, '图表已删除')
  }

  const removeDashboard = async (dashboard) => {
    if (!dashboardActions(dashboard).delete) return
    await ElMessageBox.confirm(`确认删除看板“${dashboard.name}”吗？`, '删除看板', { type: 'warning' })
    const res = await deleteDashboard({ id: dashboard.ID })
    if (res.code !== 0) return
    ElMessage.success('看板已删除')
    if (dashboardList.value.length === 1 && dashboardPagination.page > 1) dashboardPagination.page--
    await loadDashboardList()
  }

  const handleVisibilityChange = () => {
    if (document.hidden) {
      cancelDashboardRun()
      cancelPanelRuns()
    } else if (currentDashboard.value?.status === 'enabled' && currentDashboard.value.panels.length) {
      runCurrentDashboard()
    }
  }

  onMounted(async () => {
    document.addEventListener('visibilitychange', handleVisibilityChange)
    await syncDashboardRoute()
  })

  watch(
    () => [route.name, route.params.id],
    () => syncDashboardRoute()
  )

  onBeforeUnmount(() => {
    clearInterval(refreshTimer)
    document.removeEventListener('visibilitychange', handleVisibilityChange)
    cancelDashboardRun()
    cancelPanelRuns()
    destroyPanelGrid()
  })
</script>

<style scoped>
  .variable-control {
    min-width: 190px;
    display: grid;
    gap: 4px;
  }

  .variable-control label {
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }

  .variable-control :deep(.el-date-editor),
  .variable-control :deep(.el-input-number) {
    width: 100%;
  }

  .panel-grid {
    width: 100%;
    min-height: 216px;
  }

  .dashboard-panel {
    min-width: 0;
    container-type: inline-size;
    display: grid;
    grid-template-rows: 44px minmax(0, 1fr);
    overflow: hidden;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-light);
    border-radius: var(--kma-radius, 8px);
  }

  .layout-editing .dashboard-panel {
    border-color: var(--el-color-primary-light-5);
  }

  .layout-editing :deep(.grid-stack-placeholder > .placeholder-content) {
    background: var(--el-color-primary-light-9);
    border: 1px dashed var(--el-color-primary);
  }

  .panel-header {
    min-width: 0;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 0 8px 0 12px;
    border-bottom: 1px solid var(--el-border-color-lighter);
  }

  .panel-title {
    min-width: 0;
    display: flex;
    align-items: baseline;
    gap: 8px;
  }

  .panel-title strong {
    color: var(--el-text-color-primary);
    font-size: 14px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .panel-title span {
    color: var(--el-text-color-placeholder);
    font-family: monospace;
    font-size: 11px;
  }

  .panel-actions {
    flex: none;
    display: flex;
    align-items: center;
  }

  .panel-actions :deep(.el-button + .el-button) {
    margin-left: 0;
  }

  .panel-actions :deep(.el-button) {
    width: 28px;
    height: 28px;
    padding: 0;
  }

  .panel-drag-handle {
    width: 28px;
    height: 28px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: var(--el-color-primary);
    cursor: grab;
  }

  .panel-drag-handle:active {
    cursor: grabbing;
  }

  .layout-editing :deep(.ui-resizable-se) {
    z-index: 5;
    width: 16px;
    height: 16px;
    right: var(--dashboard-grid-margin);
    bottom: var(--dashboard-grid-margin);
    cursor: nwse-resize;
  }

  @container (max-width: 430px) {
    .panel-title span {
      display: none;
    }
  }

  .panel-content {
    min-width: 0;
    min-height: 0;
    padding: 12px;
    overflow: hidden;
  }

  .dashboard-empty {
    min-height: 320px;
    display: flex;
    align-items: center;
    justify-content: center;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-light);
    border-radius: var(--kma-radius, 8px);
  }

  .dashboard-empty-page {
    flex: 1;
  }

  .settings-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }

  .settings-section-header,
  .variable-editor-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .settings-section-header {
    margin: 16px 0 12px;
    padding-top: 18px;
    border-top: 1px solid var(--el-border-color-light);
  }

  .variable-editor-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .variable-editor {
    padding: 12px;
    background: var(--el-fill-color-lighter);
    border: 1px solid var(--el-border-color-light);
    border-radius: 6px;
  }

  .variable-editor-head {
    margin-bottom: 10px;
    color: var(--el-text-color-secondary);
    font-size: 13px;
  }

  .grant-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .grant-row {
    min-height: 42px;
    display: grid;
    grid-template-columns: minmax(120px, 1fr) repeat(3, auto) 32px;
    align-items: center;
    gap: 12px;
    padding: 6px 10px;
    background: var(--el-fill-color-lighter);
    border: 1px solid var(--el-border-color-light);
    border-radius: 6px;
  }

  .grant-row > span {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .grant-add {
    display: flex;
    gap: 10px;
    margin-top: 10px;
  }

  .grant-add > .el-select {
    flex: 1;
  }

  @media (max-width: 720px) {
    .settings-grid {
      grid-template-columns: 1fr;
    }

    .grant-row {
      grid-template-columns: 1fr auto;
    }

    .grant-row :deep(.el-checkbox) {
      margin-right: 0;
    }

    .grant-add {
      flex-direction: column;
    }
  }
</style>
