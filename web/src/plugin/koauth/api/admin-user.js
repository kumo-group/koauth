import { koauthAdmin } from '@/plugin/koauth/api/client'

/**
 * @param {{ page: number, pageSize: number, keyword?: string }} params
 */
export const listUsers = (params) => {
  return koauthAdmin({
    url: '/oauth/user/list',
    method: 'get',
    params,
    loading: true
  })
}

/**
 * @param {string} id
 */
export const getUser = (id) => {
  return koauthAdmin({
    url: `/oauth/user/${id}`,
    method: 'get',
    loading: true
  })
}

/**
 * @param {{ user_id: string, action: 'approve' | 'reject', remark: string }} data
 */
export const auditUser = (data) => {
  return koauthAdmin({
    url: '/oauth/user/audit',
    method: 'post',
    data,
    loading: true
  })
}

/**
 * @param {string} id
 */
export const enableUser = (id) => {
  return koauthAdmin({
    url: `/oauth/user/${id}/enable`,
    method: 'post',
    loading: true
  })
}

/**
 * @param {string} id
 */
export const disableUser = (id) => {
  return koauthAdmin({
    url: `/oauth/user/${id}/disable`,
    method: 'post',
    loading: true
  })
}
