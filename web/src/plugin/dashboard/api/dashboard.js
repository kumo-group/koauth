import service from '@/utils/request'

export const createDashboard = (data) => service({
  url: '/dashboard/createDashboard',
  method: 'post',
  data
})

export const updateDashboard = (data) => service({
  url: '/dashboard/updateDashboard',
  method: 'put',
  data
})

export const deleteDashboard = (params) => service({
  url: '/dashboard/deleteDashboard',
  method: 'delete',
  params
})

export const getDashboardList = (params) => service({
  url: '/dashboard/getDashboardList',
  method: 'get',
  params
})

export const findDashboard = (params) => service({
  url: '/dashboard/findDashboard',
  method: 'get',
  params
})

export const runDashboard = (data, options = {}) => service({
  url: '/dashboard/runDashboard',
  method: 'post',
  data,
  timeout: 70000,
  donNotShowLoading: true,
  signal: options.signal,
  silentCancel: true
})

export const runPanel = (data, options = {}) => service({
  url: '/dashboard/runPanel',
  method: 'post',
  data,
  timeout: 70000,
  donNotShowLoading: true,
  signal: options.signal,
  silentCancel: true
})

export const previewPanel = (data) => service({
  url: '/dashboard/previewPanel',
  method: 'post',
  data
})

export const getDashboardConfig = () => service({
  url: '/dashboard/getDashboardConfig',
  method: 'get'
})

export const updateDashboardConfig = (data) => service({
  url: '/dashboard/updateDashboardConfig',
  method: 'put',
  data
})
