import { koauthSession } from '@/plugin/koauth/api/client'

/**
 * @param {string} sessionToken
 * @param {Record<string, string>} params
 */
export const previewAuthorize = (sessionToken, params) => {
  return koauthSession(sessionToken, {
    url: '/oauth/authorize',
    method: 'get',
    params,
    loading: true
  })
}

/**
 * @param {string} sessionToken
 * @param {Record<string, string>} data
 */
export const consentAuthorize = (sessionToken, data) => {
  return koauthSession(sessionToken, {
    url: '/oauth/authorize',
    method: 'post',
    data,
    loading: true
  })
}
