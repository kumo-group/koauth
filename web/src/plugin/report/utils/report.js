import { isRef, toRaw } from 'vue'

const unwrapReactiveValue = (value, seen = new WeakMap()) => {
  const current = isRef(value) ? value.value : toRaw(value)
  if (current === null || typeof current !== 'object') {
    return current
  }
  if (seen.has(current)) {
    return seen.get(current)
  }
  if (current instanceof Date) {
    return new Date(current.getTime())
  }
  if (current instanceof RegExp) {
    return new RegExp(current.source, current.flags)
  }
  if (current instanceof Map) {
    const cloned = new Map()
    seen.set(current, cloned)
    current.forEach((item, key) => {
      cloned.set(unwrapReactiveValue(key, seen), unwrapReactiveValue(item, seen))
    })
    return cloned
  }
  if (current instanceof Set) {
    const cloned = new Set()
    seen.set(current, cloned)
    current.forEach((item) => cloned.add(unwrapReactiveValue(item, seen)))
    return cloned
  }
  if (Array.isArray(current)) {
    const cloned = []
    seen.set(current, cloned)
    current.forEach((item) => cloned.push(unwrapReactiveValue(item, seen)))
    return cloned
  }
  const prototype = Object.getPrototypeOf(current)
  if (prototype !== Object.prototype && prototype !== null) {
    return current
  }

  const cloned = prototype === null ? Object.create(null) : {}
  seen.set(current, cloned)
  Object.entries(current).forEach(([key, item]) => {
    cloned[key] = unwrapReactiveValue(item, seen)
  })
  return cloned
}

export const cloneValue = (value) =>
  value === undefined ? undefined : structuredClone(unwrapReactiveValue(value))

export const scrollToReportBlock = (container, key) => {
  const target = Array.from(container?.querySelectorAll?.('[data-report-block-key]') || []).find(
    (element) => element.dataset.reportBlockKey === String(key)
  )
  if (typeof target?.scrollIntoView !== 'function') {
    return false
  }
  target.scrollIntoView({ behavior: 'smooth', block: 'start', inline: 'nearest' })
  return true
}

export const buildBlockPreviewDefinition = (block, parameters = []) => ({
  ...createEmptyDefinition(),
  parameters: (parameters || []).flatMap((parameter) => {
    const bindings = (parameter.bindings || []).filter(
      (binding) => binding.blockKey === block.key
    )
    if (!bindings.length) {
      return []
    }
    return [
      {
        ...cloneValue(parameter),
        bindings: cloneValue(bindings)
      }
    ]
  }),
  blocks: [cloneValue(block)]
})

export const createEmptyDefinition = () => ({
  schemaVersion: 1,
  page: {
    size: 'A4',
    orientation: 'portrait',
    marginTop: 12,
    marginRight: 12,
    marginBottom: 12,
    marginLeft: 12
  },
  header: '',
  footer: '',
  parameters: [],
  blocks: []
})

export const createEmptyReport = () => ({
  ID: 0,
  version: 0,
  name: '',
  code: '',
  description: '',
  status: 'draft',
  grants: [],
  definition: createEmptyDefinition()
})

export const createEmptyBlock = (type = 'table', index = 0) => ({
  key: `block_${Date.now()}_${index}`,
  type,
  chartType: 'bar',
  title: type === 'text' ? '文本' : '数据表格',
  datasetCode: '',
  revision: 0,
  query: {
    datasetCode: '',
    revision: 0,
    mode: 'detail',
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
  columns: [],
  groupBy: [],
  chart: {
    categoryField: '',
    valueFields: [],
    seriesField: '',
    stacked: false,
    smooth: true,
    showLegend: true
  },
  pivot: {
    rowFields: [],
    columnField: '',
    valueField: ''
  },
  content: '',
  span: 24,
  height: 360,
  pageBreak: false
})

export const hydrateReport = (detail = {}) => {
  const report = detail.report || detail
  const definition = {
    ...createEmptyDefinition(),
    ...(detail.definition || {})
  }
  definition.page = {
    ...createEmptyDefinition().page,
    ...(definition.page || {})
  }
  definition.parameters = cloneValue(definition.parameters || [])
  definition.blocks = (definition.blocks || []).map((block, index) => ({
    ...createEmptyBlock(block.type, index),
    ...cloneValue(block),
    query: {
      ...createEmptyBlock().query,
      ...(cloneValue(block.query) || {})
    },
    chart: {
      ...createEmptyBlock().chart,
      ...(cloneValue(block.chart) || {})
    },
    pivot: {
      ...createEmptyBlock().pivot,
      ...(cloneValue(block.pivot) || {})
    },
    columns: cloneValue(block.columns || []),
    groupBy: cloneValue(block.groupBy || [])
  }))
  return {
    ...createEmptyReport(),
    ...cloneValue(report),
    definition,
    revision: cloneValue(detail.revision)
  }
}

export const normalizeDefault = (type, value) => {
  if (value === null || value === undefined || value === '') {
    if (type === 'multi_select' || type === 'date_range') {
      return []
    }
    return undefined
  }
  if (type === 'integer' || type === 'number') {
    return Number(value)
  }
  if (type === 'boolean') {
    return value === true || value === 'true'
  }
  return cloneValue(value)
}

export const parameterOptions = (parameter) => {
  if (Array.isArray(parameter?.options)) {
    return parameter.options
  }
  try {
    const parsed = JSON.parse(parameter?.optionsJSON || '[]')
    if (!Array.isArray(parsed)) {
      return []
    }
    return parsed.map((item) =>
      typeof item === 'object' ? item : { label: String(item), value: item }
    )
  } catch (_) {
    return []
  }
}

export const blockTypes = [
  { value: 'text', label: '文本', icon: 'lucide:type' },
  { value: 'table', label: '明细表', icon: 'lucide:table-2' },
  { value: 'group_table', label: '分组表', icon: 'lucide:rows-3' },
  { value: 'pivot', label: '交叉表', icon: 'lucide:table-properties' },
  { value: 'stat', label: '统计值', icon: 'lucide:sigma' },
  { value: 'chart', label: '图表', icon: 'lucide:chart-column' }
]

export const chartTypes = [
  { value: 'line', label: '趋势图' },
  { value: 'area', label: '面积图' },
  { value: 'bar', label: '柱状图' },
  { value: 'pie', label: '饼图' },
  { value: 'donut', label: '环形图' },
  { value: 'scatter', label: '散点图' }
]
