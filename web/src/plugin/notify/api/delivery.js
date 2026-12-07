import service from '@/utils/request'

// @Summary 分页获取投递记录
// @Router /notify/deliveries [get]
export const getDeliveryList = (params) => {
  return service({
    url: '/notify/deliveries',
    method: 'get',
    params
  })
}

// @Summary 重发失败的投递记录
// @Router /notify/delivery/resend [post]
export const resendDelivery = (data) => {
  return service({
    url: '/notify/delivery/resend',
    method: 'post',
    data
  })
}
