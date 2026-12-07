export const chartTypes = [
  { label: '数据表', value: 'table', icon: 'lucide:table-2' },
  { label: '指标卡', value: 'stat', icon: 'lucide:square-sigma' },
  { label: '折线图', value: 'line', icon: 'lucide:chart-line' },
  { label: '面积图', value: 'area', icon: 'lucide:chart-area' },
  { label: '柱状图', value: 'bar', icon: 'lucide:chart-column' },
  { label: '饼图', value: 'pie', icon: 'lucide:chart-pie' },
  { label: '环形图', value: 'donut', icon: 'lucide:circle-dot' },
  { label: '散点图', value: 'scatter', icon: 'lucide:scatter-chart' }
]

export const aggregationOptions = [
  { label: '求和', value: 'sum' },
  { label: '计数', value: 'count' },
  { label: '去重计数', value: 'countdistinct' },
  { label: '平均值', value: 'avg' },
  { label: '最小值', value: 'min' },
  { label: '最大值', value: 'max' }
]

export const filterOperators = [
  { label: '等于', value: 'eq' },
  { label: '不等于', value: 'ne' },
  { label: '大于', value: 'gt' },
  { label: '大于等于', value: 'gte' },
  { label: '小于', value: 'lt' },
  { label: '小于等于', value: 'lte' },
  { label: '包含', value: 'like' },
  { label: '属于列表', value: 'in' },
  { label: '在范围内', value: 'between' },
  { label: '为空', value: 'isnull' },
  { label: '不为空', value: 'notnull' }
]

export const DASHBOARD_GRID_COLUMNS = 24
export const DASHBOARD_GRID_CELL_HEIGHT = 72
export const DASHBOARD_GRID_MARGIN = 8

const clampInteger = (value, minimum, maximum) => Math.min(
  maximum,
  Math.max(minimum, Math.round(Number(value)))
)

export const normalizePanelLayout = (layout = {}, index = 0) => {
  const legacyWidth = Number(layout.span) > 0 ? Number(layout.span) : 12
  const legacyHeight = Number(layout.height) > 0
    ? Math.ceil(Number(layout.height) / DASHBOARD_GRID_CELL_HEIGHT)
    : 5
  const w = clampInteger(Number(layout.w) > 0 ? layout.w : legacyWidth, 4, DASHBOARD_GRID_COLUMNS)
  const h = clampInteger(Number(layout.h) > 0 ? layout.h : legacyHeight, 3, 12)
  const defaultX = (index % 2) * 12
  const defaultY = Math.floor(index / 2) * 5
  const rawX = Number.isFinite(Number(layout.x)) ? Number(layout.x) : defaultX
  const rawY = Number.isFinite(Number(layout.y)) ? Number(layout.y) : defaultY
  const x = clampInteger(rawX, 0, DASHBOARD_GRID_COLUMNS - w)
  const y = Math.max(0, Math.round(rawY))

  return {
    x,
    y,
    w,
    h,
    span: w,
    height: h * DASHBOARD_GRID_CELL_HEIGHT
  }
}

export const panelGridKey = (panel, index = 0) => String(panel.ID || `new-${index}`)

export const applyGridLayout = (panels = [], nodes = []) => {
  const nodesByID = new Map(nodes.map((node) => [String(node.id), node]))
  return panels
    .map((panel, index) => {
      const node = nodesByID.get(panelGridKey(panel, index))
      const layout = normalizePanelLayout(node ? { ...panel.layout, ...node } : panel.layout, index)
      return { ...panel, layout }
    })
    .sort((left, right) => (
      left.layout.y - right.layout.y ||
      left.layout.x - right.layout.x ||
      left.sort - right.sort
    ))
    .map((panel, index) => ({ ...panel, sort: index }))
}

export const createEmptyPanel = () => ({
  ID: 0,
  title: '未命名图表',
  description: '',
  chartType: 'bar',
  datasetCode: '',
  revision: 0,
  status: 'enabled',
  sort: 0,
  query: {
    datasetCode: '',
    revision: 0,
    mode: 'aggregate',
    parameters: {},
    fields: [],
    filters: [],
    sort: [],
    page: 1,
    pageSize: 100,
    dimensions: [],
    measures: [],
    timeGrain: ''
  },
  chart: {
    categoryField: '',
    valueFields: [],
    seriesField: '',
    seriesColors: {},
    tableHorizontalScroll: true,
    tableColumns: [],
    stacked: false,
    smooth: true,
    showLegend: true
  },
  layout: normalizePanelLayout()
})

export const createEmptyDashboard = () => ({
  ID: 0,
  version: 0,
  name: '',
  code: '',
  description: '',
  status: 'enabled',
  refreshInterval: 0,
  layout: { columns: 24 },
  panels: [],
  variables: [],
  grants: [],
  canView: true,
  canEdit: true,
  canManage: true
})

export const cloneValue = (value) => value === undefined ? undefined : JSON.parse(JSON.stringify(value))

export const hydrateDashboard = (source = {}) => ({
  ...createEmptyDashboard(),
  ...cloneValue(source),
  layout: { columns: 24, ...(source.layout || {}) },
  panels: (source.panels || []).map((panel, index) => ({
    ...createEmptyPanel(),
    ...cloneValue(panel),
    sort: index,
    query: { ...createEmptyPanel().query, ...(panel.query || {}) },
    chart: {
      ...createEmptyPanel().chart,
      ...cloneValue(panel.chart || {}),
      seriesColors: { ...(panel.chart?.seriesColors || {}) },
      tableHorizontalScroll: panel.chart?.tableHorizontalScroll !== false,
      tableColumns: cloneValue(panel.chart?.tableColumns || [])
    },
    layout: normalizePanelLayout(panel.layout, index)
  })),
  variables: cloneValue(source.variables || []),
  grants: cloneValue(source.grants || [])
})

export const parseParameterOptions = (optionsJSON) => {
  if (!optionsJSON) return []
  try {
    const values = typeof optionsJSON === 'string' ? JSON.parse(optionsJSON) : optionsJSON
    if (!Array.isArray(values)) return []
    return values.map((item) => item && typeof item === 'object'
      ? { label: String(item.label ?? item.value ?? ''), value: item.value ?? item.label }
      : { label: String(item), value: item })
  } catch (_) {
    return []
  }
}

export const normalizeParameterDefault = (type, value) => {
  if (value === null || value === undefined || value === '') {
    return type === 'multi_select' || type === 'date_range' ? [] : ''
  }
  if (type === 'integer' || type === 'number') {
    const number = Number(value)
    return Number.isNaN(number) ? value : number
  }
  if (type === 'boolean') return value === true || value === 'true' || value === 1 || value === '1'
  if ((type === 'multi_select' || type === 'date_range') && !Array.isArray(value)) {
    try {
      const parsed = JSON.parse(value)
      return Array.isArray(parsed) ? parsed : []
    } catch (_) {
      return String(value).split(',').map((item) => item.trim()).filter(Boolean)
    }
  }
  return value
}

export const normalizeFilterValue = (filter, columns = []) => {
  if (filter.operator === 'isnull' || filter.operator === 'notnull') return null
  const field = columns.find((item) => item.name === filter.field)
  const convert = (value) => {
    if (field?.type === 'integer' || field?.type === 'number') {
      const number = Number(value)
      return Number.isNaN(number) ? value : number
    }
    if (field?.type === 'boolean') return value === true || value === 'true'
    return value
  }
  if (filter.operator === 'in' || filter.operator === 'between') {
    const values = Array.isArray(filter.value)
      ? filter.value
      : String(filter.value ?? '').split(',').map((item) => item.trim()).filter(Boolean)
    return values.map(convert)
  }
  if (filter.operator === 'like') {
    const value = String(filter.value ?? '')
    return value.includes('%') ? value : `%${value}%`
  }
  return convert(filter.value)
}

export const formatMetric = (value, column = {}) => {
  if (value === null || value === undefined || value === '') return '-'
  if (typeof value !== 'number') return String(value)
  const precision = Number.isInteger(column.precision) ? column.precision : 2
  const formatted = new Intl.NumberFormat('zh-CN', {
    maximumFractionDigits: precision,
    minimumFractionDigits: 0
  }).format(value)
  return column.unit ? `${formatted} ${column.unit}` : formatted
}
