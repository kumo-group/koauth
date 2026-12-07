import service from '@/utils/request'

export const getGrants = (params) => service({ url: '/flow/grant/getGrants', method: 'get', params })
export const setGrants = (data) => service({ url: '/flow/grant/setGrants', method: 'post', data })
