export const parseSchemaValue = (value, fallback) => {
  if (value === null || typeof value === 'undefined' || value === '') {
    return fallback
  }
  if (typeof value === 'string') {
    try {
      return JSON.parse(value)
    } catch (_) {
      return fallback
    }
  }
  return value
}

export const cloneSchemaValue = (value, fallback) => {
  const parsed = parseSchemaValue(value, fallback)
  return JSON.parse(JSON.stringify(parsed))
}

export const formatSubmissionValue = (value) => {
  if (value === null || typeof value === 'undefined') {
    return '-'
  }
  if (typeof value === 'string') {
    return value || '-'
  }
  if (typeof value === 'boolean') {
    return value ? '是' : '否'
  }
  return JSON.stringify(value)
}
