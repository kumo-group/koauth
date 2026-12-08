import { koauthAdmin } from '@/plugin/koauth/api/client'

/**
 * @param {string} userId
 */
export const listGrants = (userId) => {
  return koauthAdmin({
    url: `/oauth/user/${userId}/grants`,
    method: 'get',
    loading: true
  })
}

/**
 * @param {string} userId
 * @param {string} appId
 * @param {{ permissions: string[], attributes: object, quota: object, expires_at: string | null }} data
 */
export const setGrant = (userId, appId, data) => {
  return koauthAdmin({
    url: `/oauth/user/${userId}/grants/${appId}`,
    method: 'put',
    data,
    loading: true
  })
}

/**
 * @param {string} userId
 * @param {string} appId
 */
export const revokeGrant = (userId, appId) => {
  return koauthAdmin({
    url: `/oauth/user/${userId}/grants/${appId}`,
    method: 'delete',
    loading: true
  })
}
