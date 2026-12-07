import service from '@/utils/request'

export const getDelegations = () => service({ url: '/flow/delegation/getList', method: 'get' })
export const getDelegationFlowOptions = () => service({ url: '/flow/delegation/getFlowOptions', method: 'get' })
export const createDelegation = (data) => service({ url: '/flow/delegation/create', method: 'post', data })
export const updateDelegation = (data) => service({ url: '/flow/delegation/update', method: 'put', data })
export const deleteDelegation = (params) => service({ url: '/flow/delegation/delete', method: 'delete', params })
