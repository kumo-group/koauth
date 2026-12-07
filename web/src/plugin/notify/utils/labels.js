// 通知中心的展示映射与解析工具，供各页面复用，避免每个页面各写一份字典

export const CATEGORY_LABELS = {
  system: '系统通知',
  todo: '待办',
  announce: '公告',
  alert: '告警',
  report: '报表'
}

export const CHANNEL_LABELS = {
  inapp: '站内信',
  email: '邮件',
  webhook: 'Webhook',
  sms: '短信'
}

export const DELIVERY_STATUS_LABELS = {
  queued: '排队中',
  running: '投递中',
  success: '成功',
  failed: '失败',
  suppressed: '已抑制'
}

export const DELIVERY_STATUS_TYPES = {
  queued: 'info',
  running: 'warning',
  success: 'success',
  failed: 'danger',
  suppressed: 'info'
}

export const PROVIDER_LABELS = {
  dingtalk: '钉钉',
  wecom: '企业微信',
  feishu: '飞书',
  generic: '通用',
  aliyun: '阿里云',
  tencent: '腾讯云'
}

export const categoryLabel = (value) => CATEGORY_LABELS[value] || value

export const channelLabel = (value) => CHANNEL_LABELS[value] || value

export const providerLabel = (value) => PROVIDER_LABELS[value] || value

export const deliveryStatusLabel = (value) =>
  DELIVERY_STATUS_LABELS[value] || value

export const deliveryStatusType = (value) =>
  DELIVERY_STATUS_TYPES[value] || 'info'

export const deliveryReceiverLabel = (delivery) => {
  if (delivery.channel === 'inapp') {
    return delivery.receiverName || '-'
  }
  return delivery.receiverAddr || delivery.receiverKey || '-'
}

/**
 * 模板的 channels 字段后端存的是 JSON，接口返回时可能是数组也可能是字符串，
 * 这里统一成数组，页面不用各自判断。
 * @param {string|string[]} value
 * @returns {string[]}
 */
export const parseChannels = (value) => {
  if (Array.isArray(value)) return value
  if (typeof value !== 'string' || value.trim() === '') return []
  try {
    const parsed = JSON.parse(value)
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}
