import service from '@/utils/request'

export const createReport = (data) =>
  service({
    url: '/report/createReport',
    method: 'post',
    data
  })

export const updateReport = (data) =>
  service({
    url: '/report/updateReport',
    method: 'put',
    data
  })

export const deleteReport = (params) =>
  service({
    url: '/report/deleteReport',
    method: 'delete',
    params
  })

export const getReportList = (params) =>
  service({
    url: '/report/getReportList',
    method: 'get',
    params
  })

export const findReport = (params) =>
  service({
    url: '/report/findReport',
    method: 'get',
    params
  })

export const publishReport = (data) =>
  service({
    url: '/report/publishReport',
    method: 'post',
    data
  })

export const setReportEnabled = (data) =>
  service({
    url: '/report/setReportEnabled',
    method: 'put',
    data
  })

export const rollbackReport = (data) =>
  service({
    url: '/report/rollbackReport',
    method: 'post',
    data
  })

export const previewReport = (data, options = {}) =>
  service({
    url: '/report/previewReport',
    method: 'post',
    data,
    timeout: 610000,
    donNotShowLoading: true,
    signal: options.signal,
    silentCancel: true
  })

export const createExport = (data) =>
  service({
    url: '/report/createExport',
    method: 'post',
    data
  })

export const getRunList = (params) =>
  service({
    url: '/report/getRunList',
    method: 'get',
    params
  })

export const findRun = (params) =>
  service({
    url: '/report/findRun',
    method: 'get',
    params
  })

export const cancelRun = (params) =>
  service({
    url: '/report/cancelRun',
    method: 'post',
    params
  })

export const downloadArtifact = async (params) => {
  const response = await service({
    url: '/report/downloadArtifact',
    method: 'get',
    params,
    responseType: 'blob',
    timeout: 610000
  })
  const contentType =
    response.headers?.get?.('content-type') || response.headers?.['content-type'] || ''
  if (!(response.data instanceof Blob) || !String(contentType).includes('application/json')) {
    return response
  }

  let payload
  try {
    payload = JSON.parse(await response.data.text())
  } catch (_) {
    payload = undefined
  }
  throw new Error(payload?.msg || '报表文件下载失败')
}

export const saveSchedule = (data) =>
  service({
    url: '/report/saveSchedule',
    method: 'post',
    data
  })

export const deleteSchedule = (params) =>
  service({
    url: '/report/deleteSchedule',
    method: 'delete',
    params
  })

export const getScheduleList = (params) =>
  service({
    url: '/report/getScheduleList',
    method: 'get',
    params
  })

export const copyReport = (data) =>
  service({
    url: '/report/copyReport',
    method: 'post',
    data
  })

export const getRevisionList = (params) =>
  service({
    url: '/report/getRevisionList',
    method: 'get',
    params
  })

export const getReportConfig = () =>
  service({
    url: '/report/getReportConfig',
    method: 'get'
  })

export const updateReportConfig = (data) =>
  service({
    url: '/report/updateReportConfig',
    method: 'put',
    data
  })
