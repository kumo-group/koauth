import service from '@/utils/request'

// @Summary 分页获取消息模板列表
// @Router /notify/templates [get]
export const getTemplateList = (params) => {
  return service({
    url: '/notify/templates',
    method: 'get',
    params
  })
}

// @Summary 获取消息模板详情
// @Router /notify/template [get]
export const getTemplate = (params) => {
  return service({
    url: '/notify/template',
    method: 'get',
    params
  })
}

// @Summary 创建消息模板
// @Router /notify/template [post]
export const createTemplate = (data) => {
  return service({
    url: '/notify/template',
    method: 'post',
    data
  })
}

// @Summary 更新消息模板
// @Router /notify/template [put]
export const updateTemplate = (data) => {
  return service({
    url: '/notify/template',
    method: 'put',
    data
  })
}

// @Summary 删除消息模板
// @Router /notify/template [delete]
export const deleteTemplate = (params) => {
  return service({
    url: '/notify/template',
    method: 'delete',
    params
  })
}

// @Summary 预览消息模板渲染结果
// @Router /notify/template/preview [post]
export const previewTemplate = (data) => {
  return service({
    url: '/notify/template/preview',
    method: 'post',
    data
  })
}

// @Summary 获取消息模板测试动态表单
// @Router /notify/template/test-form [get]
export const getTemplateTestForm = (params) => {
  return service({
    url: '/notify/template/test-form',
    method: 'get',
    params
  })
}

// @Summary 发送消息模板测试消息
// @Router /notify/template/test [post]
export const testTemplate = (data) => {
  return service({
    url: '/notify/template/test',
    method: 'post',
    data
  })
}
