export const normalizeWhitelistText = (value) => [
  ...new Set(`${value || ''}`.split(/\r?\n/).map((item) => item.trim()).filter(Boolean))
]

const isAbsoluteRunnerPath = (value) => (
  value.startsWith('/') ||
  /^[A-Za-z]:[\\/]/.test(value) ||
  /^\\\\[^\\/]+[\\/][^\\/]+/.test(value)
)

const isIPv4 = (value) => {
  const parts = value.split('.')
  return parts.length === 4 && parts.every((part) => /^\d{1,3}$/.test(part) && Number(part) <= 255)
}

const isIPv6 = (value) => {
  if (!value.includes(':')) return false
  try {
    new URL(`http://[${value}]/`)
    return true
  } catch (_) {
    return false
  }
}

const isDNSName = (value) => {
  if (!value || value.length > 253 || value.startsWith('.') || value.endsWith('.')) return false
  return value.split('.').every((label) => (
    label.length > 0 &&
    label.length <= 63 &&
    /^[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?$/.test(label)
  ))
}

const isHostEntry = (value) => {
  if (!value || value.trim() !== value || /\s/.test(value) || value === '*') return false
  if (isIPv4(value) || isIPv6(value)) return true
  if (['/', '\\', ':', '@', '?', '#', '[', ']'].some((character) => value.includes(character))) return false
  if (value.startsWith('*.')) {
    const base = value.slice(2)
    return base.includes('.') && isDNSName(base)
  }
  return !value.includes('*') && isDNSName(value)
}

export const validateRunnerWhitelist = (value, enabled) => {
  const entries = normalizeWhitelistText(value)
  if (enabled && entries.length === 0) return '启用脚本节点时至少配置一个 Runner 绝对路径'
  if (entries.some((entry) => !isAbsoluteRunnerPath(entry))) return 'Runner 白名单中的每一项都必须是绝对路径'
  return ''
}

export const validateHostWhitelist = (value) => {
  const invalid = normalizeWhitelistText(value).find((entry) => !isHostEntry(entry))
  return invalid ? `Host 白名单项格式无效：${invalid}` : ''
}
