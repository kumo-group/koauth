import service from '@/utils/request'

const taskPage = (url, params) => service({ url, method: 'get', params })

export const getMyTodoList = (params) => taskPage('/flow/task/getMyTodoList', params)
export const getMyDoneList = (params) => taskPage('/flow/task/getMyDoneList', params)
export const getMyCcList = (params) => taskPage('/flow/task/getMyCcList', params)
export const getMyStartedList = (params) => taskPage('/flow/task/getMyStartedList', params)
export const getMyCount = () => service({ url: '/flow/task/getMyCount', method: 'get' })
export const claimTask = (data) => service({ url: '/flow/task/claim', method: 'post', data })
export const completeTask = (data) => service({ url: '/flow/task/complete', method: 'post', data })
export const transferTask = (data) => service({ url: '/flow/task/transfer', method: 'post', data })
export const addSignTask = (data) => service({ url: '/flow/task/addSign', method: 'post', data })
export const markTaskRead = (data) => service({ url: '/flow/task/markRead', method: 'post', data })
export const commentCc = (data) => service({ url: '/flow/task/commentCc', method: 'post', data })
