export const NOTIFY_UNREAD_CHANGED = 'notify:unread-changed'

export const unreadTotalFromResponse = (response) => {
  if (response?.code !== 0) return 0
  const total = Number(response.data?.total)
  return Number.isFinite(total) && total > 0 ? total : 0
}
