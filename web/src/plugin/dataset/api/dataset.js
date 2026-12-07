import service from '@/utils/request'

export const createDataset = (data) => service({
  url: '/dataset/createDataset',
  method: 'post',
  data
})

export const updateDataset = (data) => service({
  url: '/dataset/updateDataset',
  method: 'put',
  data
})

export const deleteDataset = (params) => service({
  url: '/dataset/deleteDataset',
  method: 'delete',
  params
})

export const publishDataset = (data) => service({
  url: '/dataset/publishDataset',
  method: 'post',
  data
})

export const getDatasetList = (params) => service({
  url: '/dataset/getDatasetList',
  method: 'get',
  params
})

export const findDataset = (params) => service({
  url: '/dataset/findDataset',
  method: 'get',
  params
})

export const testDataset = (data) => service({
  url: '/dataset/testDataset',
  method: 'post',
  data
})

export const describeDataset = (params) => service({
  url: '/dataset/describeDataset',
  method: 'get',
  params
})

export const executeDataset = (data) => service({
  url: '/dataset/executeDataset',
  method: 'post',
  data
})

export const updateDatasetFields = (data) => service({
  url: '/dataset/updateDatasetFields',
  method: 'put',
  data
})

export const updateDatasetParameters = (data) => service({
  url: '/dataset/updateDatasetParameters',
  method: 'put',
  data
})

export const updateDatasetGrants = (data) => service({
  url: '/dataset/updateDatasetGrants',
  method: 'put',
  data
})

export const getDatasetConnections = () => service({
  url: '/dataset/getConnections',
  method: 'get'
})

export const getDatasetTables = (params) => service({
  url: '/dataset/getTables',
  method: 'get',
  params
})

export const getDatasetColumns = (params) => service({
  url: '/dataset/getColumns',
  method: 'get',
  params
})

export const parseDatasetSQL = (data) => service({
  url: '/dataset/parseSQL',
  method: 'post',
  data
})

export const getDatasetQueryLogs = (params) => service({
  url: '/dataset/getQueryLogs',
  method: 'get',
  params
})
