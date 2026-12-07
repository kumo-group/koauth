const MEASURE_ALIAS_PATTERN = /^[A-Za-z_][A-Za-z0-9_]{0,127}$/

export const buildMeasureAlias = (fieldName, aggregation) => (
  fieldName && aggregation ? `${fieldName}_${aggregation}` : ''
)

export const defaultMeasureLabel = (field = {}) => field.label || field.name || ''

export const isValidMeasureAlias = (alias) => MEASURE_ALIAS_PATTERN.test(String(alias || '').trim())

export const createQueryMeasure = (field = {}, aggregation = '') => ({
  field: field.name || '',
  aggregation,
  alias: buildMeasureAlias(field.name, aggregation),
  label: defaultMeasureLabel(field)
})
