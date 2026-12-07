/** 保留独立授权来源，去重但不把服务端推导资源回写为直接授权。 */
export const normalizePermissionResources = (value = {}) => ({
  apiIds: [...new Set((value.apiIds || []).map(Number))],
  menuIds: [...new Set((value.menuIds || []).map(Number))],
  buttonIds: [...new Set((value.buttonIds || []).map(Number))]
})

export const flattenPermissionMenus = (menus = [], parents = []) => menus.flatMap((menu) => {
  const titles = [...parents, menu.meta?.title || menu.name || String(menu.ID)]
  return [
    { ...menu, fullTitle: titles.join(' / ') },
    ...flattenPermissionMenus(menu.children || [], titles)
  ]
})

export const permissionResourceKey = (type, value) => `${type}:${value}`

export const isAccessiblePermissionMenu = (menu) =>
  !menu.children?.length && menu.name && menu.name !== 'Reload' &&
  !/^https?:\/\//.test(menu.name) && !String(menu.path || '').startsWith('http') &&
  Boolean(menu.component) && (typeof menu.component !== 'string' || !menu.component.includes('routerHolder'))

export const findAccessiblePermissionPage = (menus = []) => flattenPermissionMenus(menus).find(isAccessiblePermissionMenu)

/** 派生来源不是独立授权：标明它由哪条规则补齐，避免和真实来源同名。 */
export const isDerivedPermissionSource = (source) =>
  typeof source === 'object' && (source?.type === 'derived' || source?.kind === 'derived')

export const permissionSourceLabel = (source) => {
  if (typeof source === 'string') return source
  if (isDerivedPermissionSource(source)) return `派生：${source.reason || '依赖补齐'}`
  if (source?.type === 'direct' || source?.kind === 'direct') return '单独授权'
  return source?.groupName || source?.name || source?.reason || '依赖补齐'
}

export const permissionAPISources = (sources = {}, api = {}) => {
  const items = [
    ...(api.ID ? sources[`api:${api.ID}`] || [] : []),
    ...(sources[`api:${api.method} ${api.path}`] || [])
  ]
  const seen = new Set()
  return items.filter((item) => {
    const key = JSON.stringify(item)
    if (seen.has(key)) return false
    seen.add(key)
    return true
  })
}

export const authorityPermissionDraft = (authorityId, data = {}) => ({
  authorityId,
  permissionGroupIds: [...(data.permissionGroupIds || (data.permissionGroups || []).map((group) => group.ID))],
  direct: {
    ...normalizePermissionResources(data.direct),
    legacyApis: (data.direct?.legacyApis || []).map((api) => ({ ...api }))
  },
  defaultRouter: data.defaultRouter || '',
  revision: data.revision || 0,
  groupRevisions: (data.groupRevisions || []).map((group) => ({ ...group }))
})

/** 保存/预览只接受实际显示目录的版本，Get 配置或预览响应的版本不能替换它。 */
export const withPermissionCatalogRevision = (payload, catalog = {}) => ({
  ...payload,
  resourceRevision: catalog.resourceRevision || ''
})

/** 反向分配仅回填直接来源，组来源保留为只读说明。 */
export const reversePermissionAssignments = (data = {}) => ({
  directAuthorityIds: Array.isArray(data)
    ? data
    : data.directAuthorityIds || data.authorityIds || [],
  sources: data.sources || {},
  revisions: data.revisions || data.authorityRevisions || [],
  resourceRevision: data.resourceRevision || '',
  defaultRouterAuthorityIds: data.defaultRouterAuthorityIds || []
})
