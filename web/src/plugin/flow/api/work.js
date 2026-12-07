import service from '@/utils/request'

export const getStartableList = () => service({ url: '/flow/work/getStartableList', method: 'get' })
export const getWorkFlowOptions = (params) => service({ url: '/flow/work/getFlowOptions', method: 'get', params })
export const startWork = (data) => service({ url: '/flow/work/start', method: 'post', data })
export const getWorkList = (params) => service({ url: '/flow/work/getList', method: 'get', params })
export const getWorkDetail = (params) => service({ url: '/flow/work/getDetail', method: 'get', params })
export const getWorkTimeline = (params) => service({ url: '/flow/work/getTimeline', method: 'get', params })
export const withdrawWork = (data) => service({ url: '/flow/work/withdraw', method: 'post', data })
export const cancelWork = (data) => service({ url: '/flow/work/cancel', method: 'post', data })
export const urgeWork = (data) => service({ url: '/flow/work/urge', method: 'post', data })
