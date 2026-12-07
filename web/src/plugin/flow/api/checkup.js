import service from '@/utils/request'

export const getGraphIssues = (params) => service({ url: '/flow/checkup/getGraphIssues', method: 'get', params })
export const getRuntimeIssues = (params) => service({ url: '/flow/checkup/getRuntimeIssues', method: 'get', params })
export const retryNotification = (data) => service({ url: '/flow/checkup/retryNotification', method: 'post', data })
