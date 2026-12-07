import service from '@/utils/request'

export const getFlowConfig = () => service({ url: '/flow/config/getConfig', method: 'get' })
export const updateFlowConfig = (data) => service({ url: '/flow/config/updateConfig', method: 'put', data })
