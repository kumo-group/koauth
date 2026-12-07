<template>
  <el-drawer v-model="visible" :title="draft.ID ? '编辑图表' : '新增图表'" size="86%" destroy-on-close>
    <div class="panel-editor">
      <el-scrollbar class="panel-form-scroll">
        <el-form ref="formRef" :model="draft" :rules="rules" label-position="top" class="panel-form">
          <div class="section-title">基础配置</div>
          <div class="form-grid">
            <el-form-item label="标题" prop="title">
              <el-input v-model="draft.title" maxlength="128" />
            </el-form-item>
            <el-form-item label="图表类型" prop="chartType">
              <el-select v-model="draft.chartType" @change="ensureChartMapping">
                <el-option v-for="item in chartTypes" :key="item.value" :label="item.label" :value="item.value">
                  <div class="flex items-center gap-2">
                    <svg-icon :icon="item.icon" class="h-4 w-4" />
                    <span>{{ item.label }}</span>
                  </div>
                </el-option>
              </el-select>
            </el-form-item>
          </div>
          <el-form-item label="数据集" prop="datasetCode">
            <el-select
              v-model="draft.datasetCode"
              filterable
              placeholder="选择已发布的数据集"
              :loading="describing"
              @change="handleDatasetChange"
            >
              <el-option
                v-for="item in datasetOptions"
                :key="item.code"
                :label="`${item.name} (${item.code})`"
                :value="item.code"
              />
            </el-select>
          </el-form-item>

          <template v-if="description">
            <div class="dataset-contract">
              <div>
                <span class="contract-label">类型</span>
                <strong>{{ description.type?.toUpperCase() }}</strong>
              </div>
              <div>
                <span class="contract-label">发布版本</span>
                <strong>v{{ description.revision }}</strong>
              </div>
              <div>
                <span class="contract-label">字段</span>
                <strong>{{ columns.length }}</strong>
              </div>
            </div>

            <div class="section-title">查询配置</div>
            <el-form-item v-if="description.type === 'table'" label="查询模式">
              <el-radio-group v-model="draft.query.mode" @change="handleModeChange">
                <el-radio-button value="aggregate">聚合分析</el-radio-button>
                <el-radio-button value="detail">明细数据</el-radio-button>
              </el-radio-group>
            </el-form-item>

            <el-form-item v-if="description.parameters?.length" label="Dataset 参数">
              <div class="parameter-list">
                <div v-for="parameter in description.parameters" :key="parameter.name" class="parameter-row">
                  <div class="parameter-label">
                    <span>{{ parameter.label || parameter.name }}</span>
                    <el-tag v-if="parameter.required" size="small" type="danger" effect="plain">必填</el-tag>
                  </div>
                  <el-input-number
                    v-if="['integer', 'number'].includes(parameter.type)"
                    v-model="draft.query.parameters[parameter.name]"
                    controls-position="right"
                  />
                  <el-select v-else-if="parameter.type === 'boolean'" v-model="draft.query.parameters[parameter.name]" clearable>
                    <el-option label="是" :value="true" />
                    <el-option label="否" :value="false" />
                  </el-select>
                  <el-date-picker
                    v-else-if="parameter.type === 'date_range'"
                    v-model="draft.query.parameters[parameter.name]"
                    type="daterange"
                    value-format="YYYY-MM-DD"
                    range-separator="至"
                  />
                  <el-date-picker
                    v-else-if="parameter.type === 'date' || parameter.type === 'datetime'"
                    v-model="draft.query.parameters[parameter.name]"
                    :type="parameter.type === 'datetime' ? 'datetime' : 'date'"
                    :value-format="parameter.type === 'datetime' ? 'YYYY-MM-DD HH:mm:ss' : 'YYYY-MM-DD'"
                  />
                  <el-select
                    v-else-if="parameter.type === 'select' || parameter.type === 'multi_select'"
                    v-model="draft.query.parameters[parameter.name]"
                    :multiple="parameter.type === 'multi_select'"
                    clearable
                    filterable
                  >
                    <el-option
                      v-for="option in parameterOptions(parameter)"
                      :key="String(option.value)"
                      :label="option.label"
                      :value="option.value"
                    />
                  </el-select>
                  <el-input v-else v-model="draft.query.parameters[parameter.name]" clearable />
                </div>
              </div>
            </el-form-item>

            <template v-if="draft.query.mode === 'aggregate' && description.type === 'table'">
              <el-form-item label="维度">
                <el-select v-model="draft.query.dimensions" multiple filterable placeholder="可选择一个或多个维度" @change="ensureChartMapping">
                  <el-option v-for="field in dimensionFields" :key="field.name" :label="field.label || field.name" :value="field.name" />
                </el-select>
              </el-form-item>
              <el-form-item label="指标">
                <div class="config-list">
                  <div v-for="(measure, index) in draft.query.measures" :key="index" class="config-row measure-row">
                    <el-select v-model="measure.field" filterable placeholder="指标字段" @change="syncMeasureField(measure)">
                      <el-option v-for="field in measureFields" :key="field.name" :label="field.label || field.name" :value="field.name" />
                    </el-select>
                    <el-select v-model="measure.aggregation" placeholder="聚合" @change="syncMeasureAggregation(measure)">
                      <el-option v-for="item in aggregationOptions" :key="item.value" :label="item.label" :value="item.value" />
                    </el-select>
                    <el-input
                      v-model="measure.alias"
                      class="measure-alias"
                      maxlength="128"
                      placeholder="技术别名（英文）"
                      @change="ensureChartMapping"
                    />
                    <el-input
                      v-model="measure.label"
                      class="measure-label"
                      maxlength="128"
                      placeholder="显示名称（可中文）"
                      @change="ensureChartMapping"
                    />
                    <el-button class="measure-remove" text type="danger" title="删除指标" @click="removeMeasure(index)">
                      <svg-icon icon="lucide:trash-2" class="h-4 w-4" />
                    </el-button>
                  </div>
                  <el-button plain @click="addMeasure">
                    <svg-icon icon="lucide:plus" class="mr-1 h-4 w-4" />
                    添加指标
                  </el-button>
                </div>
              </el-form-item>
            </template>

            <el-form-item v-else label="返回字段">
              <el-select v-model="draft.query.fields" multiple filterable collapse-tags collapse-tags-tooltip placeholder="留空表示全部可见字段" @change="ensureChartMapping">
                <el-option v-for="field in columns" :key="field.name" :label="field.label || field.name" :value="field.name" />
              </el-select>
            </el-form-item>

            <el-form-item v-if="description.capabilities?.filter" label="固定过滤条件">
              <div class="config-list">
                <div v-for="(filter, index) in draft.query.filters" :key="index" class="config-row filter-row">
                  <el-select v-model="filter.field" filterable placeholder="字段">
                    <el-option v-for="field in filterableFields" :key="field.name" :label="field.label || field.name" :value="field.name" />
                  </el-select>
                  <el-select v-model="filter.operator" placeholder="条件">
                    <el-option v-for="item in filterOperators" :key="item.value" :label="item.label" :value="item.value" />
                  </el-select>
                  <el-select v-if="fieldType(filter.field) === 'boolean'" v-model="filter.value" :disabled="noFilterValue(filter.operator)" placeholder="值">
                    <el-option label="是" :value="true" />
                    <el-option label="否" :value="false" />
                  </el-select>
                  <el-input-number
                    v-else-if="numericField(filter.field) && !listFilter(filter.operator)"
                    v-model="filter.value"
                    :disabled="noFilterValue(filter.operator)"
                    controls-position="right"
                    placeholder="值"
                  />
                  <el-input
                    v-else
                    v-model="filter.value"
                    :disabled="noFilterValue(filter.operator)"
                    :placeholder="listFilter(filter.operator) ? '多个值使用逗号分隔' : '值'"
                  />
                  <el-button text type="danger" title="删除条件" @click="draft.query.filters.splice(index, 1)">
                    <svg-icon icon="lucide:trash-2" class="h-4 w-4" />
                  </el-button>
                </div>
                <el-button plain @click="addFilter">
                  <svg-icon icon="lucide:plus" class="mr-1 h-4 w-4" />
                  添加条件
                </el-button>
              </div>
            </el-form-item>

            <el-form-item v-if="sortFields.length" label="排序">
              <div class="sort-row">
                <el-select v-model="sortField" clearable filterable placeholder="不排序">
                  <el-option v-for="field in sortFields" :key="field.name" :label="field.label || field.name" :value="field.name" />
                </el-select>
                <el-select v-model="sortDirection" :disabled="!sortField" class="direction-select">
                  <el-option label="升序" value="asc" />
                  <el-option label="降序" value="desc" />
                </el-select>
              </div>
            </el-form-item>

            <template v-if="draft.chartType !== 'table'">
              <div class="section-title">字段映射</div>
              <el-form-item v-if="draft.chartType !== 'stat'" label="分类轴">
                <el-select v-model="draft.chart.categoryField" filterable @change="ensureChartMapping">
                  <el-option v-for="field in outputFields" :key="field.name" :label="field.label || field.name" :value="field.name" />
                </el-select>
              </el-form-item>
              <el-form-item label="数值字段">
                <el-select
                  v-if="!singleValueChart"
                  v-model="draft.chart.valueFields"
                  multiple
                  filterable
                >
                  <el-option v-for="field in valueFieldOptions" :key="field.name" :label="field.label || field.name" :value="field.name" />
                </el-select>
                <el-select v-else v-model="singleValueField" filterable>
                  <el-option v-for="field in valueFieldOptions" :key="field.name" :label="field.label || field.name" :value="field.name" />
                </el-select>
              </el-form-item>
              <div v-if="['line', 'area', 'bar'].includes(draft.chartType)" class="form-grid">
                <el-form-item label="系列字段">
                  <el-select v-model="draft.chart.seriesField" clearable filterable placeholder="可选">
                    <el-option v-for="field in outputFields" :key="field.name" :label="field.label || field.name" :value="field.name" />
                  </el-select>
                </el-form-item>
                <el-form-item label="图表选项">
                  <div class="switches">
                    <el-checkbox v-model="draft.chart.showLegend">显示图例</el-checkbox>
                    <el-checkbox v-if="draft.chartType !== 'bar'" v-model="draft.chart.smooth">平滑曲线</el-checkbox>
                    <el-checkbox v-if="draft.chartType !== 'line'" v-model="draft.chart.stacked">堆叠</el-checkbox>
                  </div>
                </el-form-item>
              </div>
              <template v-if="seriesColorTargets.length">
                <div class="section-title">系列颜色</div>
                <div class="grid grid-cols-2 gap-x-3 gap-y-1">
                  <el-form-item
                    v-for="target in seriesColorTargets"
                    :key="target.key"
                    :label="target.label"
                  >
                    <div class="flex min-w-0 items-center gap-2">
                      <el-color-picker
                        v-model="draft.chart.seriesColors[target.key]"
                        :predefine="SERIES_COLOR_PRESETS"
                      />
                      <span
                        v-if="target.key !== target.label"
                        class="truncate text-xs text-[var(--el-text-color-secondary)]"
                      >
                        {{ target.key }}
                      </span>
                    </div>
                  </el-form-item>
                </div>
              </template>
            </template>
            <template v-else>
              <div class="section-title">表格配置</div>
              <el-form-item label="横向超宽">
                <el-switch
                  v-model="draft.chart.tableHorizontalScroll"
                  active-text="滚动"
                  inactive-text="适应"
                />
              </el-form-item>
              <el-form-item label="列配置">
                <div class="flex w-full flex-col gap-2">
                  <div
                    v-for="column in draft.chart.tableColumns"
                    :key="column.field"
                    class="grid grid-cols-[minmax(120px,1fr)_110px_130px_130px] items-center gap-2"
                  >
                    <span class="truncate" :title="tableColumnLabel(column.field)">
                      {{ tableColumnLabel(column.field) }}
                    </span>
                    <el-select v-model="column.fixed" aria-label="固定位置">
                      <el-option label="不固定" value="" />
                      <el-option label="固定左侧" value="left" />
                      <el-option label="固定右侧" value="right" />
                    </el-select>
                    <el-input-number
                      v-model="column.minWidth"
                      :min="60"
                      :max="800"
                      :step="10"
                      controls-position="right"
                      aria-label="最小宽度"
                    />
                    <el-input-number
                      v-model="column.maxWidth"
                      :min="column.minWidth"
                      :max="1200"
                      :step="10"
                      controls-position="right"
                      aria-label="最大宽度"
                    />
                  </div>
                </div>
              </el-form-item>
            </template>
          </template>
        </el-form>
      </el-scrollbar>

      <div class="preview-pane">
        <div class="preview-header">
          <div>
            <strong>预览</strong>
            <span v-if="previewResult?.result?.duration !== undefined">{{ previewResult.result.duration }}ms</span>
          </div>
          <el-button :loading="previewing" :disabled="!description" @click="handlePreview">
            <svg-icon icon="lucide:play" class="mr-1 h-4 w-4" />
            运行
          </el-button>
        </div>
        <div class="preview-body">
          <ChartRenderer :panel="draft" :panel-result="previewResult || {}" :loading="previewing" />
        </div>
      </div>
    </div>

    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" @click="handleConfirm">保存图表</el-button>
    </template>
  </el-drawer>
</template>

<script setup>
  import { computed, reactive, ref, watch } from 'vue'
  import { ElMessage } from 'element-plus'
  import { describeDataset } from '@/plugin/dataset/api/dataset'
  import {
    buildMeasureAlias,
    createQueryMeasure,
    defaultMeasureLabel,
    isValidMeasureAlias
  } from '@/plugin/dataset/utils/measure'
  import { previewPanel } from '@/plugin/dashboard/api/dashboard'
  import ChartRenderer from '@/plugin/dashboard/components/chartRenderer.vue'
  import {
    normalizeSeriesColors,
    resolveSeriesColorTargets,
    SERIES_COLOR_PRESETS
  } from '@/plugin/dashboard/utils/chartOptions'
  import {
    aggregationOptions,
    chartTypes,
    cloneValue,
    createEmptyPanel,
    filterOperators,
    normalizeFilterValue,
    normalizePanelLayout,
    normalizeParameterDefault,
    parseParameterOptions
  } from '@/plugin/dashboard/utils/dashboard'
  import { normalizeTableColumnConfigs } from '@/plugin/dashboard/utils/table'

  const props = defineProps({
    modelValue: { type: Boolean, default: false },
    panel: { type: Object, default: () => createEmptyPanel() },
    datasets: { type: Array, default: () => [] }
  })

  const emit = defineEmits(['update:modelValue', 'confirm'])
  const visible = computed({
    get: () => props.modelValue,
    set: (value) => emit('update:modelValue', value)
  })
  const formRef = ref()
  const describing = ref(false)
  const previewing = ref(false)
  const description = ref(null)
  const previewResult = ref(null)
  const draft = reactive(createEmptyPanel())
  const sortField = ref('')
  const sortDirection = ref('asc')
  const rules = {
    title: [{ required: true, message: '请输入图表标题', trigger: 'blur' }],
    datasetCode: [{ required: true, message: '请选择数据集', trigger: 'change' }]
  }

  const datasetOptions = computed(() => props.datasets.filter((item) => item.status === 'enabled' && item.publishedRevision))
  const columns = computed(() => description.value?.columns || [])
  const dimensionFields = computed(() => columns.value.filter((item) => item.role === 'dimension' || item.role === 'time'))
  const measureFields = computed(() => columns.value.filter((item) => item.aggregatable))
  const filterableFields = computed(() => columns.value.filter((item) => item.filterable))
  const outputFields = computed(() => {
    if (draft.query.mode === 'aggregate' && description.value?.type === 'table') {
      const dimensions = draft.query.dimensions.map((name) => columns.value.find((item) => item.name === name) || { name, label: name })
      const measures = draft.query.measures.filter((item) => item.alias).map((item) => ({
        name: item.alias,
        label: item.label || item.alias,
        type: 'number',
        role: 'measure'
      }))
      return [...dimensions, ...measures]
    }
    const selected = draft.query.fields || []
    return selected.length ? columns.value.filter((item) => selected.includes(item.name)) : columns.value
  })
  const valueFieldOptions = computed(() => {
    const numeric = outputFields.value.filter((item) => item.role === 'measure' || item.type === 'number' || item.type === 'integer')
    return numeric.length ? numeric : outputFields.value
  })
  const singleValueChart = computed(() => ['stat', 'pie', 'donut'].includes(draft.chartType))
  const singleValueField = computed({
    get: () => draft.chart.valueFields?.[0] || '',
    set: (value) => { draft.chart.valueFields = value ? [value] : [] }
  })
  const sortFields = computed(() => {
    if (draft.query.mode === 'aggregate') return outputFields.value
    return columns.value.filter((item) => item.sortable)
  })
  const seriesColorTargets = computed(() => resolveSeriesColorTargets(draft, {
    columns: previewResult.value?.result?.columns?.length
      ? previewResult.value.result.columns
      : outputFields.value,
    rows: previewResult.value?.result?.rows || []
  }))

  watch(() => props.modelValue, async (open) => {
    if (!open) return
    const hydrated = { ...createEmptyPanel(), ...cloneValue(props.panel || {}) }
    hydrated.query = { ...createEmptyPanel().query, ...(hydrated.query || {}) }
    hydrated.query.filters = (hydrated.query.filters || []).map((item) => ({
      ...item,
      value: Array.isArray(item.value) ? item.value.join(', ') : item.value
    }))
    hydrated.chart = {
      ...createEmptyPanel().chart,
      ...(hydrated.chart || {}),
      seriesColors: { ...(hydrated.chart?.seriesColors || {}) },
      tableHorizontalScroll: hydrated.chart?.tableHorizontalScroll !== false,
      tableColumns: cloneValue(hydrated.chart?.tableColumns || [])
    }
    hydrated.layout = normalizePanelLayout(hydrated.layout)
    Object.assign(draft, hydrated)
    sortField.value = draft.query.sort?.[0]?.field || ''
    sortDirection.value = draft.query.sort?.[0]?.direction || 'asc'
    previewResult.value = null
    description.value = null
    if (draft.datasetCode) await loadDescription(false)
  })

  watch([sortField, sortDirection], () => {
    draft.query.sort = sortField.value ? [{ field: sortField.value, direction: sortDirection.value }] : []
  })

  const loadDescription = async (reset) => {
    if (!draft.datasetCode) return
    describing.value = true
    try {
      const res = await describeDataset({ code: draft.datasetCode, revision: draft.revision || 0 })
      if (res.code !== 0) return
      description.value = res.data
      if (reset) {
        draft.query = { ...createEmptyPanel().query }
        draft.chart.seriesColors = {}
        draft.query.mode = description.value.type === 'table' ? 'aggregate' : 'detail'
        for (const parameter of description.value.parameters || []) {
          draft.query.parameters[parameter.name] = normalizeParameterDefault(parameter.type, parameter.defaultValue)
        }
        if (draft.query.mode === 'aggregate') addMeasure()
      }
      draft.revision = description.value.revision || 0
      draft.query.revision = draft.revision
      if (description.value.type !== 'table') draft.query.mode = 'detail'
      ensureChartMapping()
    } finally {
      describing.value = false
    }
  }

  const handleDatasetChange = () => {
    draft.revision = 0
    return loadDescription(true)
  }

  const handleModeChange = () => {
    draft.query.dimensions = []
    draft.query.measures = []
    draft.query.fields = []
    draft.query.sort = []
    sortField.value = ''
    if (draft.query.mode === 'aggregate') addMeasure()
    ensureChartMapping()
  }

  const addMeasure = () => {
    const field = measureFields.value[0]
    if (!field) {
      ElMessage.warning('当前数据集没有可聚合指标')
      return
    }
    const aggregation = field.defaultAggregation || 'sum'
    draft.query.measures.push(createQueryMeasure(field, aggregation))
    ensureChartMapping()
  }

  const removeMeasure = (index) => {
    draft.query.measures.splice(index, 1)
    ensureChartMapping()
  }

  const syncMeasureAggregation = (measure) => {
    const field = columns.value.find((item) => item.name === measure.field)
    if (!measure.aggregation) measure.aggregation = field?.defaultAggregation || 'sum'
    measure.alias = buildMeasureAlias(measure.field, measure.aggregation)
    ensureChartMapping()
  }

  const syncMeasureField = (measure) => {
    const field = columns.value.find((item) => item.name === measure.field)
    measure.label = defaultMeasureLabel(field)
    syncMeasureAggregation(measure)
  }

  const addFilter = () => {
    const field = filterableFields.value[0]
    draft.query.filters.push({ field: field?.name || '', operator: 'eq', value: '' })
  }

  const fieldType = (name) => columns.value.find((item) => item.name === name)?.type
  const numericField = (name) => ['integer', 'number'].includes(fieldType(name))
  const listFilter = (operator) => operator === 'in' || operator === 'between'
  const noFilterValue = (operator) => operator === 'isnull' || operator === 'notnull'
  const parameterOptions = (parameter) => parseParameterOptions(parameter.optionsJSON)
  const tableColumnLabel = (field) => outputFields.value.find((item) => item.name === field)?.label || field

  const ensureChartMapping = () => {
    const names = outputFields.value.map((item) => item.name)
    draft.chart.tableColumns = normalizeTableColumnConfigs(draft.chart.tableColumns, outputFields.value)
    if (!names.includes(draft.chart.categoryField)) {
      draft.chart.categoryField = outputFields.value.find((item) => item.role !== 'measure')?.name || names[0] || ''
    }
    const allowedValues = valueFieldOptions.value.map((item) => item.name)
    draft.chart.valueFields = (draft.chart.valueFields || []).filter((name) => allowedValues.includes(name))
    if (!draft.chart.valueFields.length && allowedValues.length) {
      draft.chart.valueFields = [allowedValues.find((name) => name !== draft.chart.categoryField) || allowedValues[0]]
    }
    if (singleValueChart.value && draft.chart.valueFields.length > 1) {
      draft.chart.valueFields = draft.chart.valueFields.slice(0, 1)
    }
  }

  const normalizedPanel = () => {
    const panel = cloneValue(draft)
    panel.query.datasetCode = panel.datasetCode
    panel.query.revision = panel.revision || 0
    panel.query.filters = (panel.query.filters || []).filter((item) => item.field && item.operator).map((item) => ({
      ...item,
      value: normalizeFilterValue(item, columns.value)
    }))
    panel.query.sort = sortField.value ? [{ field: sortField.value, direction: sortDirection.value }] : []
    panel.chart.seriesColors = normalizeSeriesColors(panel.chart.seriesColors)
    panel.chart.tableColumns = normalizeTableColumnConfigs(panel.chart.tableColumns, outputFields.value)
    panel.layout = normalizePanelLayout(panel.layout)
    return panel
  }

  const validatePanel = async () => {
    await formRef.value?.validate()
    if (!description.value) throw new Error('请先选择有效的数据集')
    if (draft.query.mode === 'aggregate' && !draft.query.measures.length) throw new Error('聚合查询至少需要一个指标')
    if (draft.query.mode === 'aggregate' && draft.query.measures.some((measure) => !isValidMeasureAlias(measure.alias))) {
      throw new Error('技术别名只能以字母或下划线开头，并且只包含字母、数字和下划线')
    }
    if (
      description.value.type === 'table' &&
      draft.query.mode === 'aggregate' &&
      !['stat', 'table'].includes(draft.chartType) &&
      !draft.query.dimensions.length
    ) throw new Error('当前图表至少需要一个维度')
    if (draft.chartType !== 'table' && !draft.chart.valueFields.length) throw new Error('请选择数值字段')
    if (['pie', 'donut', 'line', 'area', 'bar', 'scatter'].includes(draft.chartType) && !draft.chart.categoryField) {
      throw new Error('请选择分类轴字段')
    }
  }

  const handlePreview = async () => {
    try {
      await validatePanel()
    } catch (error) {
      ElMessage.warning(error.message || '请完善图表配置')
      return
    }
    previewing.value = true
    try {
      const res = await previewPanel({ panel: normalizedPanel() })
      if (res.code === 0) previewResult.value = res.data
    } finally {
      previewing.value = false
    }
  }

  const handleConfirm = async () => {
    try {
      await validatePanel()
    } catch (error) {
      ElMessage.warning(error.message || '请完善图表配置')
      return
    }
    emit('confirm', normalizedPanel())
    visible.value = false
  }
</script>

<style scoped>
  .panel-editor {
    height: calc(100vh - 150px);
    min-height: 520px;
    display: grid;
    grid-template-columns: minmax(420px, 520px) minmax(420px, 1fr);
    border: 1px solid var(--el-border-color-light);
  }

  .panel-form-scroll {
    border-right: 1px solid var(--el-border-color-light);
  }

  .panel-form {
    padding: 20px;
  }

  .section-title {
    margin: 4px 0 16px;
    color: var(--el-text-color-primary);
    font-size: 14px;
    font-weight: 650;
  }

  .section-title:not(:first-child) {
    margin-top: 24px;
    padding-top: 20px;
    border-top: 1px solid var(--el-border-color-lighter);
  }

  .form-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 14px;
  }

  .dataset-contract {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 1px;
    margin-bottom: 20px;
    background: var(--el-border-color-lighter);
    border: 1px solid var(--el-border-color-lighter);
  }

  .dataset-contract > div {
    padding: 10px 12px;
    background: var(--el-fill-color-lighter);
  }

  .contract-label {
    display: block;
    margin-bottom: 3px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }

  .config-list {
    width: 100%;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .parameter-list {
    width: 100%;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px 12px;
  }

  .parameter-row {
    min-width: 0;
    display: grid;
    gap: 5px;
  }

  .parameter-label {
    display: flex;
    align-items: center;
    gap: 6px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }

  .parameter-row :deep(.el-date-editor),
  .parameter-row :deep(.el-input-number) {
    width: 100%;
  }

  .config-row {
    display: grid;
    gap: 8px;
    align-items: center;
  }

  .measure-row {
    grid-template-columns: minmax(120px, 1fr) 110px 32px;
  }

  .measure-alias {
    grid-column: 1;
  }

  .measure-label {
    grid-column: 2 / 4;
  }

  .measure-remove {
    grid-column: 3;
    grid-row: 1;
  }

  .filter-row {
    grid-template-columns: minmax(120px, 1fr) 110px minmax(130px, 1fr) 32px;
  }

  .sort-row {
    width: 100%;
    display: grid;
    grid-template-columns: minmax(0, 1fr) 110px;
    gap: 8px;
  }

  .switches {
    min-height: 32px;
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 4px 12px;
  }

  .preview-pane {
    min-width: 0;
    display: grid;
    grid-template-rows: 54px minmax(0, 1fr);
    background: var(--el-bg-color-page);
  }

  .preview-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 16px;
    background: var(--el-bg-color);
    border-bottom: 1px solid var(--el-border-color-light);
  }

  .preview-header > div {
    display: flex;
    align-items: baseline;
    gap: 10px;
  }

  .preview-header span {
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }

  .preview-body {
    min-height: 0;
    margin: 16px;
    padding: 16px;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-light);
  }

  @media (max-width: 980px) {
    .panel-editor {
      height: auto;
      min-height: 0;
      grid-template-columns: 1fr;
    }

    .panel-form-scroll {
      max-height: 58vh;
      border-right: 0;
      border-bottom: 1px solid var(--el-border-color-light);
    }

    .preview-pane {
      height: 420px;
    }
  }

  @media (max-width: 640px) {
    .form-grid,
    .parameter-list,
    .measure-row,
    .filter-row {
      grid-template-columns: 1fr;
    }

    .measure-alias,
    .measure-label,
    .measure-remove {
      grid-column: 1;
      grid-row: auto;
    }
  }
</style>
