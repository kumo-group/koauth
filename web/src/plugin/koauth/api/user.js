import { koauthPublic, koauthSession } from '@/plugin/koauth/api/client'

/**
 * @param {string} email
 */
export const sendRegisterCode = (email) => {
  return koauthPublic({
    url: '/oauth/user/register/code',
    method: 'post',
    data: { email },
    loading: true
  })
}

/**
 * @param {{ email: string, code: string, password: string, display_name?: string }} data
 */
export const registerUser = (data) => {
  return koauthPublic({
    url: '/oauth/user/register',
    method: 'post',
    data,
    loading: true
  })
}

/**
 * @param {{ email: string, password: string }} data
 * @returns {Promise<{ token: string, user: object }>}
 */
export const loginUser = (data) => {
  return koauthPublic({
    url: '/oauth/user/login',
    method: 'post',
    data,
    loading: true
  })
}

/**
 * @param {string} email
 */
export const sendResetCode = (email) => {
  return koauthPublic({
    url: '/oauth/user/password/reset/code',
    method: 'post',
    data: { email },
    loading: true
  })
}

/**
 * @param {{ email: string, code: string, password: string }} data
 */
export const resetPassword = (data) => {
  return koauthPublic({
    url: '/oauth/user/password/reset',
    method: 'post',
    data,
    loading: true
  })
}

/**
 * @param {string} sessionToken
 */
export const getMe = (sessionToken) => {
  return koauthSession(sessionToken, {
    url: '/oauth/user/me',
    method: 'get',
    loading: true
  })
}

/**
 * @param {string} sessionToken
 * @param {{ display_name: string, avatar_url: string, phone: string }} data
 */
export const updateMe = (sessionToken, data) => {
  return koauthSession(sessionToken, {
    url: '/oauth/user/me',
    method: 'put',
    data,
    loading: true
  })
}

/**
 * @param {string} sessionToken
 * @param {{ current_password: string, password: string }} data
 */
export const changePassword = (sessionToken, data) => {
  return koauthSession(sessionToken, {
    url: '/oauth/user/me/password',
    method: 'put',
    data,
    loading: true
  })
}

/**
 * @param {string} sessionToken
 */
export const listMyGrants = (sessionToken) => {
  return koauthSession(sessionToken, {
    url: '/oauth/user/me/grants',
    method: 'get',
    loading: true
  })
}

/**
 * @param {string} sessionToken
 */
export const logoutUser = (sessionToken) => {
  return koauthSession(sessionToken, {
    url: '/oauth/user/logout',
    method: 'post',
    loading: true
  })
}
