import service from '@/utils/request'

export const createDefinition = (data) =>
  service({
    url: '/customForm/definition',
    method: 'post',
    data
  })

export const updateDefinition = (data) =>
  service({
    url: '/customForm/definition',
    method: 'put',
    data
  })

export const getDefinition = (params) =>
  service({
    url: '/customForm/definition',
    method: 'get',
    params
  })

export const getDefinitionList = (params) =>
  service({
    url: '/customForm/definitions',
    method: 'get',
    params
  })

export const publishDefinition = (data) =>
  service({
    url: '/customForm/publish',
    method: 'post',
    data
  })

export const getVersionList = (params) =>
  service({
    url: '/customForm/versions',
    method: 'get',
    params
  })

export const activateVersion = (data) =>
  service({
    url: '/customForm/activateVersion',
    method: 'post',
    data
  })

export const archiveDefinition = (data) =>
  service({
    url: '/customForm/archive',
    method: 'put',
    data
  })

export const getRuntimeForm = (params) =>
  service({
    url: '/customForm/runtime',
    method: 'get',
    params
  })

export const createSubmission = (data) =>
  service({
    url: '/customForm/submissions',
    method: 'post',
    data
  })

export const getSubmissionList = (params) =>
  service({
    url: '/customForm/submissions',
    method: 'get',
    params
  })

export const getSubmission = (params) =>
  service({
    url: '/customForm/submission',
    method: 'get',
    params
  })

export const exportSubmissions = (params) =>
  service({
    url: '/customForm/submissions/export',
    method: 'get',
    params,
    responseType: 'blob'
  })
