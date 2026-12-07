const DEFAULT_MAX_LENGTH = 40
const EDGE_LABEL_POSITION = 0.8

const normalizeText = (value) => `${value ?? ''}`.trim()

const truncateText = (value, maxLength) => {
  if (value.length <= maxLength) {
    return value
  }
  if (maxLength <= 3) {
    return value.slice(0, maxLength)
  }
  return `${value.slice(0, maxLength - 3).trimEnd()}...`
}

export const formatEdgeLabel = (data = {}, options = {}) => {
  const title = normalizeText(data.title)
  const logic = normalizeText(data.logic)
  const expression = normalizeText(data.expression)
  const maxLength = Number.isFinite(options.maxLength) && options.maxLength > 0
    ? options.maxLength
    : DEFAULT_MAX_LENGTH
  const detail = logic || expression
  const label = title && detail
    ? `${title} · ${detail}`
    : title || detail

  return truncateText(label, maxLength)
}

export const buildEdgeLabels = (data = {}, options = {}) => {
  const text = formatEdgeLabel(data, options)
  if (!text) {
    return []
  }

  return [
    {
      position: EDGE_LABEL_POSITION,
      attrs: {
        body: {
          fill: '#ffffff',
          stroke: '#d9e2f3',
          strokeWidth: 1,
          ref: 'label',
          refWidth: '120%',
          refHeight: '150%',
          refX: '-10%',
          refY: '-25%',
          rx: 3,
          ry: 3
        },
        label: {
          text,
          fill: '#1f2937',
          fontSize: 12
        }
      }
    }
  ]
}
