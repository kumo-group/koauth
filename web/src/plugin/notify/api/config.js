import service from '@/utils/request'

// @Summary 获取通知中心运行配置
// @Router /notify/config [get]
export const getNotifyConfig = () => {
  return service({
    url: '/notify/config',
    method: 'get'
  })
}

// @Summary 更新通知中心运行配置
// @Router /notify/config [put]
export const updateNotifyConfig = (data) => {
  return service({
    url: '/notify/config',
    method: 'put',
    data
  })
}
