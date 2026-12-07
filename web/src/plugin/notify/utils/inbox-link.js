const LEGACY_FLOW_ROUTE_PREFIX = '/flowCenter/'

export const normalizeInboxLink = (link) => {
  const target = typeof link === 'string' ? link.trim() : ''
  if (target.startsWith(LEGACY_FLOW_ROUTE_PREFIX)) {
    return `/layout${target}`
  }
  return target
}
