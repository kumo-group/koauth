import service from '@/utils/request'

/** 读取角色的直接授权、组绑定、有效权限及来源。 */
export const getAuthorityPermissions = (data) => service({
  url: '/authorityPermission/get',
  method: 'post',
  data
})

/** 预览统一草稿；不修改持久化权限。 */
export const previewAuthorityPermissions = (data) => service({
  url: '/authorityPermission/preview',
  method: 'post',
  data,
  donNotShowLoading: true
})

/** 一次保存所有直接授权、权限组绑定和默认首页。 */
export const saveAuthorityPermissions = (data) => service({
  url: '/authorityPermission/save',
  method: 'put',
  data
})

export const getPermissionCatalog = () => service({
  url: '/authorityPermission/catalog',
  method: 'post'
})
