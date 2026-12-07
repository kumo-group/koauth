import service from '@/utils/request'

/** 权限组管理，所有资源关联均由服务端校验。 */
export const getPermissionGroupList = (data) => service({
  url: '/permissionGroup/list',
  method: 'post',
  data
})

export const getPermissionGroup = (data) => service({
  url: '/permissionGroup/get',
  method: 'post',
  data
})

export const createPermissionGroup = (data) => service({
  url: '/permissionGroup/create',
  method: 'post',
  data
})

export const updatePermissionGroup = (data) => service({
  url: '/permissionGroup/update',
  method: 'put',
  data
})

export const previewPermissionGroup = (data) => service({
  url: '/permissionGroup/preview',
  method: 'post',
  data
})

export const copyPermissionGroup = (data) => service({
  url: '/permissionGroup/copy',
  method: 'post',
  data
})

export const deletePermissionGroup = (data) => service({
  url: '/permissionGroup/delete',
  method: 'delete',
  data
})

export const getPermissionGroupReferences = (data) => service({
  url: '/permissionGroup/references',
  method: 'post',
  data
})
