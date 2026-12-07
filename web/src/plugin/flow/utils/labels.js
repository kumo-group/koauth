export const workStatusMeta = {
  running: { label: '进行中', type: 'primary' },
  completed: { label: '已完成', type: 'success' },
  rejected: { label: '已驳回', type: 'danger' },
  canceled: { label: '已终止', type: 'info' },
  withdrawn: { label: '已撤回', type: 'warning' }
}

export const taskStatusMeta = {
  pending: { label: '待处理', type: 'warning' },
  done: { label: '已完成', type: 'success' },
  canceled: { label: '已取消', type: 'info' },
  transferred: { label: '已转办', type: 'primary' },
  expired: { label: '已失效', type: 'info' }
}

export const urgencyMeta = {
  low: { label: '低', type: 'info' },
  normal: { label: '普通', type: '' },
  high: { label: '紧急', type: 'warning' },
  urgent: { label: '特急', type: 'danger' }
}

export const issueLevelMeta = {
  error: { label: '错误', type: 'danger' },
  warning: { label: '警告', type: 'warning' },
  info: { label: '提示', type: 'info' }
}

export const metaOf = (map, value, fallback = '未知') => map[value] || { label: value || fallback, type: 'info' }

export const formatFlowTime = (value) => {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '-'
  return date.toLocaleString('zh-CN', { hour12: false })
}

export const operationKey = (prefix) => {
  const random = globalThis.crypto?.randomUUID?.() || `${Date.now()}-${Math.random().toString(16).slice(2)}`
  return `${prefix}:${random}`
}
