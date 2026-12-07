import service from '@/utils/request'

// @Summary 分页获取我的站内信
// @Router /notify/inbox/getMyList [get]
export const getMyInboxList = (params) => {
  return service({
    url: '/notify/inbox/getMyList',
    method: 'get',
    params
  })
}

// @Summary 获取我的未读消息数量
// @Router /notify/inbox/getMyUnreadCount [get]
export const getMyUnreadCount = () => {
  return service({
    url: '/notify/inbox/getMyUnreadCount',
    method: 'get'
  })
}

// @Summary 标记站内信已读
// @Router /notify/inbox/markRead [post]
export const markInboxRead = (data) => {
  return service({
    url: '/notify/inbox/markRead',
    method: 'post',
    data
  })
}

// @Summary 全部标记已读
// @Router /notify/inbox/markAllRead [post]
export const markAllInboxRead = (data) => {
  return service({
    url: '/notify/inbox/markAllRead',
    method: 'post',
    data
  })
}

// @Summary 移除我的站内信
// @Router /notify/inbox/remove [delete]
export const removeInbox = (data) => {
  return service({
    url: '/notify/inbox/remove',
    method: 'delete',
    data
  })
}

// @Summary 撤回消息
// @Router /notify/message/recall [post]
export const recallMessage = (data) => {
  return service({
    url: '/notify/message/recall',
    method: 'post',
    data
  })
}

// @Summary 获取通知中心枚举元数据
// @Router /notify/meta [get]
export const getNotifyMeta = () => {
  return service({
    url: '/notify/meta',
    method: 'get'
  })
}
