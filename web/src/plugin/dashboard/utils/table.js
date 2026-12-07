export const TABLE_COLUMN_DEFAULT_MIN_WIDTH = 120
export const TABLE_COLUMN_DEFAULT_MAX_WIDTH = 360

const TABLE_COLUMN_MIN_WIDTH = 60
const TABLE_COLUMN_MAX_MIN_WIDTH = 800
const TABLE_COLUMN_MAX_WIDTH = 1200

const clampInteger = (value, fallback, minimum, maximum) => {
  const number = Number(value)
  if (!Number.isFinite(number)) return fallback
  return Math.min(maximum, Math.max(minimum, Math.round(number)))
}

const normalizeFixed = (value) => ['left', 'right'].includes(value) ? value : ''

export const normalizeTableColumnConfigs = (configs = [], fields = []) => {
  const byField = new Map((configs || []).map((item) => [item.field, item]))
  return fields.map((field) => {
    const current = byField.get(field.name) || {}
    const minWidth = clampInteger(
      current.minWidth,
      TABLE_COLUMN_DEFAULT_MIN_WIDTH,
      TABLE_COLUMN_MIN_WIDTH,
      TABLE_COLUMN_MAX_MIN_WIDTH
    )
    const maxWidth = Math.max(minWidth, clampInteger(
      current.maxWidth,
      TABLE_COLUMN_DEFAULT_MAX_WIDTH,
      TABLE_COLUMN_MIN_WIDTH,
      TABLE_COLUMN_MAX_WIDTH
    ))
    return {
      field: field.name,
      fixed: normalizeFixed(current.fixed),
      minWidth,
      maxWidth
    }
  })
}

const estimateTextWidth = (value) => {
  const text = value === null || value === undefined ? '' : String(value)
  const contentWidth = Array.from(text).reduce((width, character) => (
    width + (character.codePointAt(0) > 255 ? 14 : 8)
  ), 0)
  return contentWidth + 32
}

export const resolveTableColumns = (panel = {}, result = {}) => {
  const columns = result.columns || []
  const selected = panel.query?.fields || []
  const visibleColumns = selected.length
    ? columns.filter((column) => selected.includes(column.name))
    : columns
  const configs = normalizeTableColumnConfigs(panel.chart?.tableColumns, visibleColumns)
  const configByField = new Map(configs.map((item) => [item.field, item]))
  const horizontalScroll = panel.chart?.tableHorizontalScroll !== false
  const rows = (result.rows || []).slice(0, 100)

  return visibleColumns.map((column) => {
    const config = configByField.get(column.name)
    const measuredWidth = Math.max(
      estimateTextWidth(column.label || column.name),
      ...rows.map((row) => estimateTextWidth(row[column.name]))
    )
    return {
      ...column,
      fixed: config.fixed || false,
      minWidth: horizontalScroll ? config.minWidth : 1,
      maxWidth: config.maxWidth,
      width: horizontalScroll
        ? Math.min(config.maxWidth, Math.max(config.minWidth, measuredWidth))
        : undefined
    }
  })
}
