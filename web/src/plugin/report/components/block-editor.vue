<template>
  <el-drawer v-model="visible" title="内容块设置" size="min(760px, 100%)" destroy-on-close>
    <el-form ref="formRef" :model="draft" :rules="rules" label-position="top">
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <el-form-item label="内容类型" prop="type">
          <el-select v-model="draft.type" @change="handleTypeChange">
            <el-option
              v-for="item in blockTypes"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="标题" prop="title">
          <el-input v-model="draft.title" maxlength="128" />
        </el-form-item>
      </div>

      <template v-if="draft.type === 'text'">
        <el-form-item label="文本内容">
          <el-input
            v-model="draft.content"
            type="textarea"
            :rows="10"
            maxlength="4000"
            show-word-limit
          />
        </el-form-item>
      </template>

      <template v-else>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <el-form-item label="数据集" prop="datasetCode">
            <el-select
              v-model="draft.datasetCode"
              filterable
              remote
              reserve-keyword
              :remote-method="searchDatasets"
              :loading="describing || datasetsLoading"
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
          <el-form-item label="锁定版本">
            <el-input
              :model-value="draft.revision ? `Revision ${draft.revision}` : '发布版本'"
              disabled
            />
          </el-form-item>
        </div>

        <template v-if="description">
          <el-form-item label="查询模式">
            <el-radio-group v-model="draft.query.mode" @change="handleModeChange">
              <el-radio-button value="detail" :disabled="draft.type === 'pivot'">
                明细
              </el-radio-button>
              <el-radio-button v-if="description.capabilities?.aggregate" value="aggregate">
                聚合
              </el-radio-button>
            </el-radio-group>
          </el-form-item>

          <el-form-item v-if="draft.query.mode === 'detail'" label="输出字段">
            <el-select
              v-model="draft.query.fields"
              multiple
              filterable
              collapse-tags
              @change="syncColumns"
            >
              <el-option
                v-for="field in columns"
                :key="field.name"
                :label="field.label || field.name"
                :value="field.name"
              />
            </el-select>
          </el-form-item>

          <template v-else>
            <el-form-item label="维度">
              <el-select v-model="draft.query.dimensions" multiple filterable @change="syncColumns">
                <el-option
                  v-for="field in dimensions"
                  :key="field.name"
                  :label="field.label || field.name"
                  :value="field.name"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="指标">
              <div class="grid w-full gap-2">
                <div
                  v-for="(measure, index) in draft.query.measures"
                  :key="index"
                  class="grid grid-cols-1 items-center gap-2 sm:grid-cols-[minmax(130px,1fr)_120px_minmax(130px,1fr)_32px]"
                >
                  <el-select v-model="measure.field" filterable @change="syncMeasure(measure)">
                    <el-option
                      v-for="field in measures"
                      :key="field.name"
                      :label="field.label || field.name"
                      :value="field.name"
                    />
                  </el-select>
                  <el-select v-model="measure.aggregation" @change="syncMeasure(measure)">
                    <el-option
                      v-for="item in aggregations"
                      :key="item.value"
                      :label="item.label"
                      :value="item.value"
                    />
                  </el-select>
                  <el-input v-model="measure.alias" placeholder="结果别名" @change="syncColumns" />
                  <el-button text type="danger" title="删除指标" @click="removeMeasure(index)">
                    <svg-icon icon="lucide:trash-2" />
                  </el-button>
                </div>
                <el-button plain @click="addMeasure">
                  <svg-icon icon="lucide:plus" class="mr-1" />
                  添加指标
                </el-button>
              </div>
            </el-form-item>
          </template>

          <el-form-item label="过滤条件">
            <div class="grid w-full gap-2">
              <div
                v-for="(filter, index) in draft.query.filters"
                :key="index"
                class="grid grid-cols-1 items-center gap-2 sm:grid-cols-[minmax(130px,1fr)_120px_minmax(130px,1fr)_32px]"
              >
                <el-select v-model="filter.field" filterable>
                  <el-option
                    v-for="field in filterableFields"
                    :key="field.name"
                    :label="field.label || field.name"
                    :value="field.name"
                  />
                </el-select>
                <el-select v-model="filter.operator">
                  <el-option
                    v-for="item in operators"
                    :key="item.value"
                    :label="item.label"
                    :value="item.value"
                  />
                </el-select>
                <el-input
                  v-model="filter.value"
                  :disabled="['isnull', 'notnull'].includes(filter.operator)"
                  placeholder="值；IN 使用逗号分隔"
                />
                <el-button
                  text
                  type="danger"
                  title="删除条件"
                  @click="draft.query.filters.splice(index, 1)"
                >
                  <svg-icon icon="lucide:trash-2" />
                </el-button>
              </div>
              <el-button plain @click="addFilter">
                <svg-icon icon="lucide:plus" class="mr-1" />
                添加条件
              </el-button>
            </div>
          </el-form-item>

          <div v-if="description.parameters?.length">
            <div
              class="mb-3.5 mt-5.5 border-t border-[var(--el-border-color-light)] pt-4.5 text-sm font-650"
            >
              Dataset 固定参数
            </div>
            <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <el-form-item
                v-for="parameter in description.parameters"
                :key="parameter.name"
                :label="parameter.label || parameter.name"
              >
                <ParameterInput
                  v-model="draft.query.parameters[parameter.name]"
                  :parameter="parameter"
                />
              </el-form-item>
            </div>
          </div>

          <template v-if="['table', 'group_table'].includes(draft.type)">
            <div
              class="mb-3.5 mt-5.5 border-t border-[var(--el-border-color-light)] pt-4.5 text-sm font-650"
            >
              列设置
            </div>
            <div class="mb-4 grid gap-2">
              <div
                v-for="column in draft.columns"
                :key="column.field"
                class="grid grid-cols-1 items-center gap-2"
                :class="
                  draft.type === 'group_table'
                    ? 'sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_minmax(0,110px)_minmax(0,90px)_minmax(0,110px)_minmax(0,100px)]'
                    : 'sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_minmax(0,110px)_minmax(0,90px)_minmax(0,110px)]'
                "
              >
                <code class="min-w-0 truncate" :title="column.field">{{ column.field }}</code>
                <el-input
                  v-model="column.label"
                  class="!w-full min-w-0"
                  placeholder="列名"
                />
                <el-input-number
                  v-model="column.width"
                  class="!w-full min-w-0"
                  :min="60"
                  :max="800"
                  :step="10"
                  controls-position="right"
                />
                <el-select v-model="column.align" class="!w-full min-w-0">
                  <el-option label="左" value="left" />
                  <el-option label="中" value="center" />
                  <el-option label="右" value="right" />
                </el-select>
                <el-select
                  v-model="column.format"
                  class="!w-full min-w-0"
                  clearable
                  placeholder="格式"
                >
                  <el-option label="数字" value="number" />
                  <el-option label="金额" value="currency" />
                  <el-option label="百分比" value="percent" />
                </el-select>
                <el-select
                  v-if="draft.type === 'group_table'"
                  v-model="column.aggregate"
                  class="!w-full min-w-0"
                  clearable
                  placeholder="小计"
                >
                  <el-option label="求和" value="sum" />
                  <el-option label="平均" value="avg" />
                  <el-option label="计数" value="count" />
                </el-select>
              </div>
            </div>
            <el-form-item v-if="draft.type === 'group_table'" label="分组字段">
              <el-select v-model="draft.groupBy" multiple>
                <el-option
                  v-for="field in outputFields"
                  :key="field.name"
                  :label="field.label || field.name"
                  :value="field.name"
                />
              </el-select>
            </el-form-item>
          </template>

          <template v-if="draft.type === 'pivot'">
            <div
              class="mb-3.5 mt-5.5 border-t border-[var(--el-border-color-light)] pt-4.5 text-sm font-650"
            >
              交叉表设置
            </div>
            <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <el-form-item label="行维度">
                <el-select v-model="draft.pivot.rowFields" multiple filterable>
                  <el-option
                    v-for="field in pivotDimensions"
                    :key="field.name"
                    :label="field.label || field.name"
                    :value="field.name"
                    :disabled="field.name === draft.pivot.columnField"
                  />
                </el-select>
              </el-form-item>
              <el-form-item label="列维度">
                <el-select v-model="draft.pivot.columnField" filterable>
                  <el-option
                    v-for="field in pivotDimensions"
                    :key="field.name"
                    :label="field.label || field.name"
                    :value="field.name"
                    :disabled="draft.pivot.rowFields.includes(field.name)"
                  />
                </el-select>
              </el-form-item>
              <el-form-item label="数值指标">
                <el-select v-model="draft.pivot.valueField" filterable>
                  <el-option
                    v-for="field in pivotValues"
                    :key="field.name"
                    :label="field.label || field.name"
                    :value="field.name"
                  />
                </el-select>
              </el-form-item>
            </div>
          </template>

          <template v-if="draft.type === 'stat' || draft.type === 'chart'">
            <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <el-form-item v-if="draft.type === 'chart'" label="图表类型">
                <el-select v-model="draft.chartType">
                  <el-option
                    v-for="item in chartTypes"
                    :key="item.value"
                    :label="item.label"
                    :value="item.value"
                  />
                </el-select>
              </el-form-item>
              <el-form-item v-if="draft.type === 'chart'" label="分类字段">
                <el-select v-model="draft.chart.categoryField">
                  <el-option
                    v-for="field in outputFields"
                    :key="field.name"
                    :label="field.label || field.name"
                    :value="field.name"
                  />
                </el-select>
              </el-form-item>
              <el-form-item label="数值字段">
                <el-select v-model="draft.chart.valueFields" :multiple="draft.type === 'chart'">
                  <el-option
                    v-for="field in valueFields"
                    :key="field.name"
                    :label="field.label || field.name"
                    :value="field.name"
                  />
                </el-select>
              </el-form-item>
              <el-form-item v-if="draft.type === 'chart'" label="系列字段">
                <el-select v-model="draft.chart.seriesField" clearable>
                  <el-option
                    v-for="field in outputFields"
                    :key="field.name"
                    :label="field.label || field.name"
                    :value="field.name"
                  />
                </el-select>
              </el-form-item>
            </div>
          </template>
        </template>
      </template>

      <div
        class="mb-3.5 mt-5.5 border-t border-[var(--el-border-color-light)] pt-4.5 text-sm font-650"
      >
        版式
      </div>
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <el-form-item label="宽度">
          <el-select v-model="draft.span">
            <el-option label="1/3" :value="8" />
            <el-option label="1/2" :value="12" />
            <el-option label="2/3" :value="16" />
            <el-option label="整行" :value="24" />
          </el-select>
        </el-form-item>
        <el-form-item label="分页">
          <el-switch v-model="draft.pageBreak" active-text="此块后分页" />
        </el-form-item>
      </div>
    </el-form>
    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" @click="confirm">应用</el-button>
    </template>
  </el-drawer>
</template>

<script setup>
  import { computed, reactive, ref, watch } from 'vue'
  import { ElMessage } from 'element-plus'
  import { describeDataset, getDatasetList } from '@/plugin/dataset/api/dataset'
  import ParameterInput from '@/plugin/report/components/parameter-input.vue'
  import {
    blockTypes,
    chartTypes,
    cloneValue,
    createEmptyBlock
  } from '@/plugin/report/utils/report'

  const visible = defineModel({ type: Boolean })
  const props = defineProps({
    block: Object,
    datasets: {
      type: Array,
      default: () => []
    }
  })
  const emit = defineEmits(['confirm'])
  const draft = reactive(createEmptyBlock())
  const formRef = ref()
  const description = ref(null)
  const describing = ref(false)
  const datasetsLoading = ref(false)
  const remoteDatasets = ref([])
  let describeSequence = 0
  const rules = {
    type: [{ required: true, message: '请选择内容类型', trigger: 'change' }],
    title: [{ required: true, message: '请输入标题', trigger: 'blur' }],
    datasetCode: [{ required: true, message: '请选择数据集', trigger: 'change' }]
  }
  let datasetSearchSequence = 0
  const datasetOptions = computed(() => {
    const merged = new Map(
      [...props.datasets, ...remoteDatasets.value].map((item) => [item.code, item])
    )
    return [...merged.values()].filter(
      (item) => item.status === 'enabled' && item.publishedRevision
    )
  })
  const columns = computed(() => description.value?.columns || [])
  const dimensions = computed(() =>
    columns.value.filter((item) => item.role === 'dimension' || item.role === 'time')
  )
  const measures = computed(() => columns.value.filter((item) => item.aggregatable))
  const filterableFields = computed(() => columns.value.filter((item) => item.filterable))
  const outputFields = computed(() => {
    if (draft.query.mode === 'aggregate')
      return [
        ...draft.query.dimensions.map(
          (name) => columns.value.find((item) => item.name === name) || { name, label: name }
        ),
        ...draft.query.measures
          .filter((item) => item.alias)
          .map((item) => ({ name: item.alias, label: item.alias, type: 'number', role: 'measure' }))
      ]
    return draft.query.fields.length
      ? columns.value.filter((item) => draft.query.fields.includes(item.name))
      : columns.value
  })
  const valueFields = computed(() =>
    outputFields.value.filter(
      (item) => item.role === 'measure' || ['number', 'integer'].includes(item.type)
    )
  )
  const pivotDimensions = computed(() =>
    outputFields.value.filter((item) => draft.query.dimensions.includes(item.name))
  )
  const pivotValues = computed(() =>
    outputFields.value.filter((item) =>
      draft.query.measures.some((measure) => measure.alias === item.name)
    )
  )
  const aggregations = [
    { value: 'sum', label: '求和' },
    { value: 'count', label: '计数' },
    { value: 'countdistinct', label: '去重计数' },
    { value: 'avg', label: '平均' },
    { value: 'min', label: '最小' },
    { value: 'max', label: '最大' }
  ]
  const operators = [
    { value: 'eq', label: '等于' },
    { value: 'ne', label: '不等于' },
    { value: 'gt', label: '大于' },
    { value: 'gte', label: '大于等于' },
    { value: 'lt', label: '小于' },
    { value: 'lte', label: '小于等于' },
    { value: 'like', label: '包含' },
    { value: 'in', label: '属于' },
    { value: 'between', label: '区间' },
    { value: 'isnull', label: '为空' },
    { value: 'notnull', label: '不为空' }
  ]

  watch(visible, async (open) => {
    if (!open) {
      return
    }
    Object.assign(draft, createEmptyBlock(), cloneValue(props.block || {}))
    draft.query = { ...createEmptyBlock().query, ...(cloneValue(props.block?.query) || {}) }
    draft.chart = { ...createEmptyBlock().chart, ...(cloneValue(props.block?.chart) || {}) }
    draft.pivot = { ...createEmptyBlock().pivot, ...(cloneValue(props.block?.pivot) || {}) }
    description.value = null
    if (draft.datasetCode && draft.type !== 'text') {
      await loadDescription(false)
    }
  })

  const loadDescription = async (reset) => {
    if (!draft.datasetCode) {
      return
    }
    const sequence = ++describeSequence
    describing.value = true
    try {
      const res = await describeDataset({
        code: draft.datasetCode,
        revision: reset ? 0 : draft.revision || 0
      })
      if (res.code !== 0 || sequence !== describeSequence) {
        return
      }
      description.value = res.data
      draft.revision = res.data.revision
      if (reset) {
        draft.query = {
          ...createEmptyBlock().query,
          datasetCode: draft.datasetCode,
          revision: draft.revision
        }
        if (draft.type === 'stat' || draft.type === 'chart' || draft.type === 'pivot')
          draft.query.mode = res.data.capabilities?.aggregate ? 'aggregate' : 'detail'
        if (draft.query.mode === 'aggregate') {
          addMeasure()
        }
      }
      draft.query.datasetCode = draft.datasetCode
      draft.query.revision = draft.revision
      syncColumns()
    } finally {
      if (sequence === describeSequence) {
        describing.value = false
      }
    }
  }
  const handleDatasetChange = () => {
    draft.revision = 0
    return loadDescription(true)
  }
  const searchDatasets = async (name) => {
    const sequence = ++datasetSearchSequence
    datasetsLoading.value = true
    try {
      const res = await getDatasetList({
        page: 1,
        pageSize: 100,
        status: 'enabled',
        name: name?.trim() || ''
      })
      if (res.code === 0 && sequence === datasetSearchSequence) {
        remoteDatasets.value = res.data.list || []
      }
    } finally {
      if (sequence === datasetSearchSequence) {
        datasetsLoading.value = false
      }
    }
  }
  const handleTypeChange = () => {
    if (draft.type === 'text') {
      description.value = null
      draft.datasetCode = ''
      return
    }
    if (draft.type === 'pivot') {
      draft.query.mode = 'aggregate'
      if (!draft.query.measures.length) {
        addMeasure()
      }
      syncColumns()
    }
  }
  const handleModeChange = () => {
    draft.query.fields = []
    draft.query.dimensions = []
    draft.query.measures = []
    if (draft.query.mode === 'aggregate') {
      addMeasure()
    }
    syncColumns()
  }
  const addMeasure = () => {
    const field = measures.value[0]
    if (!field) {
      return
    }
    const aggregation = field.defaultAggregation || 'sum'
    draft.query.measures.push({
      field: field.name,
      aggregation,
      alias: `${field.name}_${aggregation}`
    })
    syncColumns()
  }
  const removeMeasure = (index) => {
    draft.query.measures.splice(index, 1)
    syncColumns()
  }
  const syncMeasure = (measure) => {
    if (measure.field && measure.aggregation) {
      measure.alias = `${measure.field}_${measure.aggregation}`
    }
    syncColumns()
  }
  const addFilter = () => {
    draft.query.filters.push({
      field: filterableFields.value[0]?.name || '',
      operator: 'eq',
      value: ''
    })
  }
  const syncColumns = () => {
    const current = new Map((draft.columns || []).map((item) => [item.field, item]))
    draft.columns =
      draft.type === 'pivot'
        ? []
        : outputFields.value.map(
            (field) =>
              current.get(field.name) || {
                field: field.name,
                label: field.label || field.name,
                width: 140,
                align: ['number', 'integer'].includes(field.type) ? 'right' : 'left',
                format: '',
                aggregate: ''
              }
          )
    const names = outputFields.value.map((item) => item.name)
    if (!names.includes(draft.chart.categoryField)) {
      draft.chart.categoryField =
        outputFields.value.find((item) => item.role !== 'measure')?.name || names[0] || ''
    }
    const values = valueFields.value.map((item) => item.name)
    draft.chart.valueFields = (draft.chart.valueFields || []).filter((item) =>
      values.includes(item)
    )
    if (!draft.chart.valueFields.length && values.length) {
      draft.chart.valueFields = [values[0]]
    }
    const dimensionNames = draft.query.dimensions || []
    draft.pivot.rowFields = (draft.pivot.rowFields || []).filter(
      (item) => dimensionNames.includes(item) && item !== draft.pivot.columnField
    )
    if (draft.type === 'pivot' && !draft.pivot.rowFields.length && dimensionNames.length >= 2) {
      draft.pivot.rowFields = [dimensionNames[0]]
    }
    if (!dimensionNames.includes(draft.pivot.columnField)) {
      draft.pivot.columnField =
        dimensionNames.find((item) => !draft.pivot.rowFields.includes(item)) || ''
    }
    if (draft.pivot.rowFields.includes(draft.pivot.columnField)) {
      draft.pivot.columnField =
        dimensionNames.find((item) => !draft.pivot.rowFields.includes(item)) || ''
    }
    const pivotValueNames = (draft.query.measures || []).map((item) => item.alias).filter(Boolean)
    if (!pivotValueNames.includes(draft.pivot.valueField)) {
      draft.pivot.valueField = pivotValueNames[0] || ''
    }
  }
  const normalized = () => {
    const block = cloneValue(draft)
    block.query.filters = block.query.filters
      .filter((item) => item.field && item.operator)
      .map((item) => {
        if (item.operator === 'in')
          return {
            ...item,
            value: String(item.value || '')
              .split(',')
              .map((value) => value.trim())
              .filter(Boolean)
          }
        if (item.operator === 'between')
          return {
            ...item,
            value: String(item.value || '')
              .split(',')
              .map((value) => value.trim())
              .slice(0, 2)
          }
        return item
      })
    if (block.type === 'stat') {
      block.chart.valueFields = block.chart.valueFields.slice(0, 1)
    }
    if (block.type === 'pivot') {
      block.columns = []
    }
    return block
  }
  const confirm = async () => {
    try {
      await formRef.value?.validate()
    } catch (_) {
      return
    }
    if (draft.type !== 'text' && !description.value) {
      ElMessage.warning('请选择有效的数据集')
      return
    }
    if (draft.query.mode === 'aggregate' && !draft.query.measures.length) {
      ElMessage.warning('聚合查询至少需要一个指标')
      return
    }
    if ((draft.type === 'stat' || draft.type === 'chart') && !draft.chart.valueFields.length) {
      ElMessage.warning('请选择数值字段')
      return
    }
    if (draft.type === 'pivot') {
      if (draft.query.mode !== 'aggregate') {
        ElMessage.warning('交叉表必须使用聚合查询')
        return
      }
      if (!draft.pivot.rowFields.length || !draft.pivot.columnField || !draft.pivot.valueField) {
        ElMessage.warning('请完整配置交叉表的行维度、列维度和数值指标')
        return
      }
      if (
        new Set([...draft.pivot.rowFields, draft.pivot.columnField]).size !==
        draft.query.dimensions.length
      ) {
        ElMessage.warning('查询维度需要全部用于交叉表的行维度或列维度')
        return
      }
    }
    emit('confirm', normalized())
    visible.value = false
  }
</script>
