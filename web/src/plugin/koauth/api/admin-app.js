import { koauthAdmin } from '@/plugin/koauth/api/client'

/**
 * @param {{ page: number, pageSize: number, keyword?: string }} params
 */
export const listApps = (params) => {
  return koauthAdmin({
    url: '/oauth/app/list',
    method: 'get',
    params,
    loading: true
  })
}

/**
 * @param {{ name: string, description: string }} data
 */
export const createApp = (data) => {
  return koauthAdmin({
    url: '/oauth/app',
    method: 'post',
    data,
    loading: true
  })
}

/**
 * @param {string} id
 * @param {{ name: string, description: string }} data
 */
export const updateApp = (id, data) => {
  return koauthAdmin({
    url: `/oauth/app/${id}`,
    method: 'put',
    data,
    loading: true
  })
}

/**
 * @param {string} id
 */
export const enableApp = (id) => {
  return koauthAdmin({
    url: `/oauth/app/${id}/enable`,
    method: 'post',
    loading: true
  })
}

/**
 * @param {string} id
 */
export const disableApp = (id) => {
  return koauthAdmin({
    url: `/oauth/app/${id}/disable`,
    method: 'post',
    loading: true
  })
}

/**
 * @param {string} appId
 */
export const listClients = (appId) => {
  return koauthAdmin({
    url: `/oauth/app/${appId}/clients`,
    method: 'get',
    loading: true
  })
}

/**
 * @param {string} appId
 * @param {{ confidential: boolean, redirect_uris: string[], grant_types: string[] }} data
 */
export const createClient = (appId, data) => {
  return koauthAdmin({
    url: `/oauth/app/${appId}/clients`,
    method: 'post',
    data,
    loading: true
  })
}

/**
 * @param {string} appId
 * @param {string} clientId
 * @param {{ redirect_uris: string[], grant_types: string[] }} data
 */
export const updateClient = (appId, clientId, data) => {
  return koauthAdmin({
    url: `/oauth/app/${appId}/clients/${clientId}`,
    method: 'put',
    data,
    loading: true
  })
}

/**
 * @param {string} appId
 * @param {string} clientId
 */
export const enableClient = (appId, clientId) => {
  return koauthAdmin({
    url: `/oauth/app/${appId}/clients/${clientId}/enable`,
    method: 'post',
    loading: true
  })
}

/**
 * @param {string} appId
 * @param {string} clientId
 */
export const disableClient = (appId, clientId) => {
  return koauthAdmin({
    url: `/oauth/app/${appId}/clients/${clientId}/disable`,
    method: 'post',
    loading: true
  })
}

/**
 * @param {string} appId
 */
export const listPermissions = (appId) => {
  return koauthAdmin({
    url: `/oauth/app/${appId}/permissions`,
    method: 'get',
    loading: true
  })
}

/**
 * @param {string} appId
 * @param {{ code: string, name?: string, description?: string }} data
 */
export const registerPermission = (appId, data) => {
  return koauthAdmin({
    url: `/oauth/app/${appId}/permissions`,
    method: 'post',
    data,
    loading: true
  })
}
