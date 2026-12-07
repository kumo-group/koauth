import service from '@/utils/request'

export const getVersionList = (params) => service({ url: '/flow/version/getList', method: 'get', params })
export const publishVersion = (data) => service({ url: '/flow/version/publish', method: 'post', data })
export const rollbackVersion = (data) => service({ url: '/flow/version/rollback', method: 'post', data })
export const setVersionStatus = (data) => service({ url: '/flow/version/setStatus', method: 'put', data })
