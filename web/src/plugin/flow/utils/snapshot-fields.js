const parseJSONValue = (value, fallback) => {
  if (value === null || value === undefined || value === '') return fallback
  if (typeof value !== 'string') return value
  try {
    return JSON.parse(value)
  } catch (_) {
    return fallback
  }
}

const asRecord = (value) => {
  const parsed = parseJSONValue(value, {})
  return parsed && typeof parsed === 'object' && !Array.isArray(parsed) ? parsed : {}
}

const collectOptionLabels = (rule) => {
  const options = Array.isArray(rule?.options)
    ? rule.options
    : Array.isArray(rule?.props?.options)
      ? rule.props.options
      : []
  const labels = new Map()

  for (const option of options) {
    if (option && typeof option === 'object' && !Array.isArray(option)) {
      const value = option.value ?? option.key ?? option.code
      if (value === undefined || value === null) continue
      const label = option.label ?? option.name ?? option.text ?? value
      labels.set(String(value), String(label))
      continue
    }
    if (option !== undefined && option !== null) {
      labels.set(String(option), String(option))
    }
  }
  return labels
}

const formatFieldValue = (value, optionLabels) => {
  if (!optionLabels?.size) return value
  const labelOf = (item) => optionLabels.get(String(item))

  if (Array.isArray(value)) {
    return value.map((item) => labelOf(item) ?? String(item)).join('、')
  }
  return labelOf(value) ?? value
}

const collectSchemaFields = (schema) => {
  const parsed = parseJSONValue(schema, [])
  const roots = Array.isArray(parsed) ? parsed : parsed?.fields
  if (!Array.isArray(roots)) return []

  const fields = []
  const seen = new Set()
  const visit = (rules) => {
    for (const rule of rules) {
      if (!rule || typeof rule !== 'object' || Array.isArray(rule)) continue
      const key = String(rule.key || rule.field || '').trim()
      if (key && !seen.has(key)) {
        seen.add(key)
        fields.push({
          key,
          label: String(rule.label || rule.title || key).trim() || key,
          optionLabels: collectOptionLabels(rule)
        })
      }
      if (Array.isArray(rule.children)) visit(rule.children)
    }
  }
  visit(roots)
  return fields
}

const buildEntries = (snapshot, fields) => {
  const values = asRecord(snapshot)
  const entries = []
  const included = new Set()
  const createEntry = (field, value) => {
    const entry = {
      key: field.key,
      label: field.label,
      value: formatFieldValue(value, field.optionLabels)
    }
    if (field.key !== 'previous') return entry

    entry.label = '上一步提交数据'
    const nestedValues = asRecord(value)
    if (Object.keys(nestedValues).length) {
      entry.children = buildEntries(nestedValues, fields)
    }
    return entry
  }

  for (const field of fields) {
    if (!Object.hasOwn(values, field.key)) continue
    included.add(field.key)
    entries.push(createEntry(field, values[field.key]))
  }
  for (const [key, value] of Object.entries(values)) {
    if (included.has(key)) continue
    entries.push(createEntry({ key, label: key }, value))
  }
  return entries
}

const asRuntimeFormList = (runtimeForms) => (
  Array.isArray(runtimeForms)
    ? runtimeForms
    : Object.values(asRecord(runtimeForms))
)

const collectRuntimeFormFields = (runtimeForms) => {
  const fields = []
  const included = new Map()

  for (const runtimeForm of runtimeForms) {
    for (const field of collectSchemaFields(runtimeForm?.schema)) {
      const existing = included.get(field.key)
      if (existing) {
        if (!existing.optionLabels?.size && field.optionLabels?.size) {
          existing.optionLabels = field.optionLabels
        }
        continue
      }
      included.set(field.key, field)
      fields.push(field)
    }
  }
  return fields
}

export const buildSnapshotEntries = (snapshot, runtimeForm = {}) => (
  buildEntries(snapshot, collectSchemaFields(runtimeForm?.schema))
)

export const buildCurrentDataEntries = (snapshot, runtimeForms = {}) => (
  buildEntries(snapshot, collectRuntimeFormFields(asRuntimeFormList(runtimeForms)))
)

export const buildStepSnapshotEntries = (
  snapshot,
  runtimeForm = {},
  runtimeForms = {}
) => buildEntries(snapshot, collectRuntimeFormFields([
  runtimeForm,
  ...asRuntimeFormList(runtimeForms)
]))
