import service from '@/utils/request'

// @Summary 分页获取通知通道列表
// @Router /notify/channels [get]
export const getChannelList = (params) => {
  return service({
    url: '/notify/channels',
    method: 'get',
    params
  })
}

// @Summary 创建通知通道
// @Router /notify/channel [post]
export const createChannel = (data) => {
  return service({
    url: '/notify/channel',
    method: 'post',
    data
  })
}

// @Summary 更新通知通道
// @Router /notify/channel [put]
export const updateChannel = (data) => {
  return service({
    url: '/notify/channel',
    method: 'put',
    data
  })
}

// @Summary 删除通知通道
// @Router /notify/channel [delete]
export const deleteChannel = (params) => {
  return service({
    url: '/notify/channel',
    method: 'delete',
    params
  })
}

// @Summary 测试通知通道连通性
// @Router /notify/channel/test [post]
export const testChannel = (data) => {
  return service({
    url: '/notify/channel/test',
    method: 'post',
    data
  })
}
