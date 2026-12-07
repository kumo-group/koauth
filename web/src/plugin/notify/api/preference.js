import service from '@/utils/request'

// @Summary 获取我的通知偏好
// @Router /notify/preference/getMy [get]
export const getMyPreference = () => {
  return service({
    url: '/notify/preference/getMy',
    method: 'get'
  })
}

// @Summary 保存我的通知偏好
// @Router /notify/preference/updateMy [put]
export const updateMyPreference = (data) => {
  return service({
    url: '/notify/preference/updateMy',
    method: 'put',
    data
  })
}
