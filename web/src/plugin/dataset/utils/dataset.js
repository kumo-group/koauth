const integerTypes = ['tinyint', 'smallint', 'mediumint', 'int', 'integer', 'bigint', 'serial']
const numberTypes = ['decimal', 'numeric', 'number', 'float', 'double', 'real', 'money']
const booleanTypes = ['bool', 'boolean', 'bit']
const dateTypes = ['date']
const datetimeTypes = ['datetime', 'timestamp', 'timestamptz', 'smalldatetime']
const jsonTypes = ['json', 'jsonb']

const aggregationOptions = [
  { label: '求和', value: 'sum', numericOnly: true },
  { label: '计数', value: 'count' },
  { label: '去重计数', value: 'countdistinct' },
  { label: '平均', value: 'avg', numericOnly: true },
  { label: '最小', value: 'min', numericOnly: true },
  { label: '最大', value: 'max', numericOnly: true }
]

const aggregationFunctions = {
  sum: (field) => `SUM(${field})`,
  count: (field) => `COUNT(${field})`,
  countdistinct: (field) => `COUNT(DISTINCT ${field})`,
  avg: (field) => `AVG(${field})`,
  min: (field) => `MIN(${field})`,
  max: (field) => `MAX(${field})`
}

const parameterOperatorOptions = {
  string: [
    { label: '等于', value: 'eq' },
    { label: '不等于', value: 'ne' },
    { label: '包含', value: 'contains' }
  ],
  select: [
    { label: '等于', value: 'eq' },
    { label: '不等于', value: 'ne' }
  ],
  integer: [
    { label: '等于', value: 'eq' },
    { label: '不等于', value: 'ne' },
    { label: '大于', value: 'gt' },
    { label: '大于等于', value: 'gte' },
    { label: '小于', value: 'lt' },
    { label: '小于等于', value: 'lte' }
  ],
  number: [
    { label: '等于', value: 'eq' },
    { label: '不等于', value: 'ne' },
    { label: '大于', value: 'gt' },
    { label: '大于等于', value: 'gte' },
    { label: '小于', value: 'lt' },
    { label: '小于等于', value: 'lte' }
  ],
  boolean: [
    { label: '等于', value: 'eq' },
    { label: '不等于', value: 'ne' }
  ],
  date: [
    { label: '等于', value: 'eq' },
    { label: '不等于', value: 'ne' },
    { label: '晚于', value: 'gt' },
    { label: '不早于', value: 'gte' },
    { label: '早于', value: 'lt' },
    { label: '不晚于', value: 'lte' }
  ],
  datetime: [
    { label: '等于', value: 'eq' },
    { label: '不等于', value: 'ne' },
    { label: '晚于', value: 'gt' },
    { label: '不早于', value: 'gte' },
    { label: '早于', value: 'lt' },
    { label: '不晚于', value: 'lte' }
  ],
  date_range: [{ label: '在范围内', value: 'between' }],
  multi_select: [{ label: '属于任一选项', value: 'in' }]
}

export const datasetEditorSteps = ['basic', 'source', 'fields', 'parameters', 'permissions', 'preview']

export const normalizeSQLDynamicFilterKey = (value = '') => {
  const key = value.trim()
  return /^[A-Za-z_][A-Za-z0-9_]*$/.test(key) ? key : ''
}

const findOuterSQLTrailingClauseIndex = (sql) => {
  let depth = 0
  let hasFrom = false
  for (let index = 0; index < sql.length;) {
    const current = sql[index]
    const next = sql[index + 1]
    if (current === '-' && next === '-') {
      index += 2
      while (index < sql.length && sql[index] !== '\n' && sql[index] !== '\r') index += 1
      continue
    }
    if (current === '/' && next === '*') {
      const commentEnd = sql.indexOf('*/', index + 2)
      index = commentEnd < 0 ? sql.length : commentEnd + 2
      continue
    }
    if (current === "'" || current === '"' || current === '`') {
      const quote = current
      index += 1
      while (index < sql.length) {
        if (sql[index] === '\\') {
          index += 2
          continue
        }
        if (sql[index] !== quote) {
          index += 1
          continue
        }
        if (sql[index + 1] === quote) {
          index += 2
          continue
        }
        index += 1
        break
      }
      continue
    }
    if (current === '[') {
      const bracketEnd = sql.indexOf(']', index + 1)
      index = bracketEnd < 0 ? sql.length : bracketEnd + 1
      continue
    }
    if (current === '(') {
      depth += 1
      index += 1
      continue
    }
    if (current === ')') {
      depth = Math.max(0, depth - 1)
      index += 1
      continue
    }
    if (depth !== 0 || !/[A-Za-z_]/.test(current)) {
      index += 1
      continue
    }
    const word = sql.slice(index).match(/^[A-Za-z_][A-Za-z0-9_]*/)?.[0] || ''
    const upperWord = word.toUpperCase()
    if (upperWord === 'UNION' || upperWord === 'EXCEPT' || upperWord === 'INTERSECT') {
      hasFrom = false
    } else if (upperWord === 'FROM') {
      hasFrom = true
    } else if (hasFrom) {
      const trailingClause = sql.slice(index).match(
        /^(GROUP\s+BY|HAVING|WINDOW|QUALIFY|ORDER\s+BY|LIMIT|OFFSET|FETCH|FOR)\b/i
      )
      if (trailingClause) return index
    }
    index += word.length || 1
  }
  return -1
}

export const appendSQLDynamicFilterTemplate = (
  sql = '',
  parameterName = 'username',
  fieldName = 'username'
) => {
  const source = sql.trimEnd()
  const block = [
    `/* @filter ${parameterName} */`,
    `${fieldName} = :${parameterName}`,
    '/* @end */'
  ].join('\n')
  const trailingClauseIndex = findOuterSQLTrailingClauseIndex(source)
  if (trailingClauseIndex < 0) {
    return [source, block].filter(Boolean).join('\n')
  }
  return [
    source.slice(0, trailingClauseIndex).trimEnd(),
    block,
    source.slice(trailingClauseIndex).trimStart()
  ].filter(Boolean).join('\n')
}

export const mergeSQLParameterDefinitions = (
  names = [],
  optionalNames = [],
  existingParameters = []
) => {
  const existingByName = new Map(existingParameters.map((parameter) => [parameter.name, parameter]))
  const optionalParameters = new Set(optionalNames)
  return names.map((name, index) => {
    const existing = existingByName.get(name)
    return {
      ...existing,
      name,
      label: existing?.label || name,
      type: existing?.type || 'string',
      required: optionalParameters.has(name) ? false : existing?.required ?? true,
      defaultValue: existing?.defaultValue || '',
      optionsJSON: existing?.optionsJSON || '',
      description: existing?.description || '',
      sort: index
    }
  })
}

export const replaceSQLFieldsFromColumns = (fields = [], columns = []) => {
  const existingByName = new Map(fields.map((field) => [field.name, field]))
  return columns.map((column, index) => {
    const generated = fieldFromColumn(column, index)
    const existing = existingByName.get(column.name)
    return {
      ...generated,
      ...existing,
      name: column.name,
      label: existing?.label || generated.label,
      originalType: generated.originalType,
      sourceAlias: '',
      sourceField: '',
      sort: index
    }
  })
}

export const defaultParameterOperator = (type) => {
  if (type === 'date_range') return 'between'
  if (type === 'multi_select') return 'in'
  return 'eq'
}

export const parameterOperatorOptionsForType = (type) => (
  parameterOperatorOptions[type] || parameterOperatorOptions.string
).map((option) => ({ ...option }))

const normalizeDatabaseType = (databaseType = '') => databaseType.trim().toLowerCase()

const includesType = (databaseType, candidates) => {
  const baseType = databaseType.split(/[\s(]/, 1)[0]
  return candidates.includes(baseType)
}

const semanticType = (databaseType) => {
  if (includesType(databaseType, integerTypes)) return 'integer'
  if (includesType(databaseType, numberTypes)) return 'number'
  if (includesType(databaseType, booleanTypes)) return 'boolean'
  if (includesType(databaseType, datetimeTypes)) return 'datetime'
  if (includesType(databaseType, dateTypes)) return 'date'
  if (includesType(databaseType, jsonTypes)) return 'json'
  return 'string'
}

const numericPrecision = (databaseType) => {
  const match = databaseType.match(/\(\s*\d+\s*,\s*(\d+)\s*\)/)
  return match ? Number(match[1]) : 0
}

export const aggregationOptionsForField = (field = {}) => {
  const numeric = field.type === 'integer' || field.type === 'number'
  return aggregationOptions
    .filter((option) => numeric || !option.numericOnly)
    .map(({ label, value }) => ({ label, value }))
}

export const buildDatasetPreviewQuery = ({
  datasetCode,
  type,
  mode,
  parameters = {},
  dimensions = [],
  measures = []
}) => {
  if (type === 'table' && mode === 'aggregate') {
    return {
      datasetCode,
      mode: 'aggregate',
      parameters: { ...parameters },
      dimensions: [...dimensions],
      measures: measures.map((measure) => ({ ...measure }))
    }
  }
  return {
    datasetCode,
    mode: 'detail',
    parameters: { ...parameters },
    page: 1,
    pageSize: 100
  }
}

export const buildAggregateSQLPreview = ({ tableName, joins = [], fields = [], dimensions = [], measures = [] }) => {
  if (!tableName) return ''
  const fieldMap = new Map(fields.map((field) => [field.name, field]))
  const sourceName = (sourceAlias) => sourceAlias && sourceAlias !== 'base' ? sourceAlias : tableName
  const fieldExpression = (name) => {
    const field = fieldMap.get(name)
    if (!field) return name
    return `${sourceName(field.sourceAlias)}.${field.sourceField || field.name}`
  }
  const dimensionExpressions = dimensions.filter(Boolean).map((name) => ({
    name,
    expression: fieldExpression(name)
  }))
  const measureExpressions = measures.flatMap((measure) => {
    const aggregate = aggregationFunctions[measure.aggregation]
    if (!measure.field || !aggregate) return []
    const alias = measure.alias || `${measure.field}_${measure.aggregation}`
    return [`${aggregate(fieldExpression(measure.field))} AS ${alias}`]
  })
  if (!measureExpressions.length) return ''

  const selectExpressions = [
    ...dimensionExpressions.map(({ name, expression }) => expression === name ? name : `${expression} AS ${name}`),
    ...measureExpressions
  ]
  const lines = [
    'SELECT',
    ...selectExpressions.map((expression, index) => `  ${expression}${index < selectExpressions.length - 1 ? ',' : ''}`),
    `FROM ${tableName}`
  ]
  for (const join of joins) {
    if (!join.tableName || !join.alias || !join.leftField || !join.rightField) continue
    const leftTable = sourceName(join.leftSource)
    lines.push(
      `${join.type === 'inner' ? 'INNER' : 'LEFT'} JOIN ${join.tableName} AS ${join.alias} ` +
      `ON ${leftTable}.${join.leftField} = ${join.alias}.${join.rightField}`
    )
  }
  if (dimensionExpressions.length) {
    lines.push(`GROUP BY ${dimensionExpressions.map(({ expression }) => expression).join(', ')}`)
  }
  return lines.join('\n')
}

export const createEmptyDataset = () => ({
  ID: 0,
  name: '',
  code: '',
  description: '',
  type: 'table',
  status: 'enabled',
  source: {
    connectionAlias: 'system',
    tableName: '',
    joins: [],
    sql: '',
    cacheEnabled: false,
    cacheTTL: 300,
    timeout: 30,
    maxRows: 1000
  },
  fields: [],
  parameters: [],
  grants: []
})

export const fieldFromColumn = (column, sort = 0, options = {}) => {
  const originalType = column.databaseType || ''
  const databaseType = normalizeDatabaseType(originalType)
  const type = semanticType(databaseType)
  const isMeasure = type === 'integer' || type === 'number'
  const isTime = type === 'date' || type === 'datetime'
  const sourceAlias = options.sourceAlias || 'base'
  const namePrefix = options.namePrefix ? `${options.namePrefix}_` : ''

  return {
    name: `${namePrefix}${column.name}`,
    label: column.comment || column.name,
    type,
    originalType,
    role: isMeasure ? 'measure' : isTime ? 'time' : 'dimension',
    defaultAggregation: isMeasure ? 'sum' : '',
    unit: '',
    timeGrain: '',
    precision: numericPrecision(databaseType),
    format: '',
    sort,
    visible: true,
    filterable: true,
    sortable: true,
    aggregatable: isMeasure,
    description: '',
    sourceAlias,
    sourceField: column.name
  }
}

const fieldSourceAlias = (field) => field.sourceAlias || 'base'
const fieldSourceName = (field) => field.sourceField || field.name

const uniqueFieldName = (preferred, used) => {
  if (!used.has(preferred)) return preferred
  let suffix = 2
  while (used.has(`${preferred}_${suffix}`)) suffix += 1
  return `${preferred}_${suffix}`
}

export const replaceFieldsForSource = (fields = [], sourceAlias, columns = []) => {
  const normalizedAlias = sourceAlias || 'base'
  const firstSourceIndex = fields.findIndex((field) => fieldSourceAlias(field) === normalizedAlias)
  const insertionIndex = firstSourceIndex >= 0 ? firstSourceIndex : fields.length
  const otherFields = fields.filter((field) => fieldSourceAlias(field) !== normalizedAlias)
  const existingBySourceField = new Map(
    fields
      .filter((field) => fieldSourceAlias(field) === normalizedAlias)
      .map((field) => [fieldSourceName(field), field])
  )
  const usedNames = new Set(otherFields.map((field) => field.name))
  const namePrefix = normalizedAlias === 'base' ? '' : normalizedAlias
  const refreshed = columns.map((column, index) => {
    const generated = fieldFromColumn(column, index, { sourceAlias: normalizedAlias, namePrefix })
    const existing = existingBySourceField.get(column.name)
    const preferredName = existing?.name || generated.name
    const name = uniqueFieldName(preferredName, usedNames)
    usedNames.add(name)
    return {
      ...generated,
      ...existing,
      name,
      sourceAlias: normalizedAlias,
      sourceField: column.name
    }
  })
  const before = otherFields.slice(0, insertionIndex)
  const after = otherFields.slice(insertionIndex)
  return [...before, ...refreshed, ...after].map((field, index) => ({ ...field, sort: index }))
}

export const replaceFieldsForSources = (fields = [], sources = []) => sources.reduce(
  (result, source) => replaceFieldsForSource(result, source.sourceAlias, source.columns),
  fields
)

export const hydrateDataset = (detail = {}) => {
  const form = createEmptyDataset()
  const dataset = detail.dataset || {}
  const revision = detail.revision || {}

  const datasetType = revision.type || form.type
  return {
    ...form,
    ID: dataset.ID || 0,
    name: dataset.name || '',
    code: dataset.code || '',
    description: dataset.description || '',
    type: datasetType,
    status: dataset.status || form.status,
    source: {
      connectionAlias: revision.connectionAlias || form.source.connectionAlias,
      tableName: revision.tableName || '',
      joins: (revision.joins || []).map((join) => ({
        type: join.type || 'left',
        tableName: join.tableName || '',
        alias: join.alias || '',
        leftSource: join.leftSource || 'base',
        leftField: join.leftField || '',
        rightField: join.rightField || ''
      })),
      sql: revision.sql || '',
      cacheEnabled: Boolean(revision.cacheEnabled),
      cacheTTL: revision.cacheTTL ?? form.source.cacheTTL,
      timeout: revision.timeout ?? form.source.timeout,
      maxRows: revision.maxRows ?? form.source.maxRows
    },
    fields: (revision.fields || []).map((field) => ({
      ...field,
      sourceAlias: datasetType === 'table' ? field.sourceAlias || 'base' : '',
      sourceField: datasetType === 'table' ? field.sourceField || field.name : ''
    })),
    parameters: (revision.parameters || []).map((parameter) => ({
      ...parameter,
      field: datasetType === 'table' ? parameter.field || parameter.name : '',
      operator: datasetType === 'table'
        ? parameter.operator || defaultParameterOperator(parameter.type)
        : ''
    })),
    grants: detail.grants || []
  }
}
