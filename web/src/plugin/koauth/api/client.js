import axios from 'axios'
import { ElLoading, ElMessage } from 'element-plus'
import { useUserStore } from '@/pinia/modules/user'

const LOADING_DELAY = 400

const http = axios.create()

/**
 * @typedef {Object} KoauthFailure
 * @property {string} code
 * @property {string} message
 * @property {any} details
 */

/**
 * @param {import('axios').AxiosRequestConfig & { loading?: boolean }} config
 * @param {{ admin?: boolean, sessionToken?: string }} auth
 * @returns {Promise<any>} Koauth `details` when `code` is `ok`
 */
export function koauthRequest(config, auth = {}) {
  const headers = {
    'Content-Type': 'application/json',
    ...config.headers
  }
  if (auth.admin) {
    const userStore = useUserStore()
    headers['x-token'] = userStore.token || ''
  }
  if (auth.sessionToken) {
    headers.Authorization = `Bearer ${auth.sessionToken}`
  }

  const loading = openLoading(config.loading)
  return http
    .request({
      ...config,
      baseURL: import.meta.env.VITE_BASE_API,
      headers
    })
    .then((response) => {
      loading.close()
      return readBody(response.data)
    })
    .catch((error) => {
      loading.close()
      if (error.koauth) {
        return Promise.reject(error)
      }
      const body = error.response?.data
      if (body && typeof body === 'object') {
        return rejectBody(body.code, body.message, body.details)
      }
      return rejectBody('', error.message || '请求失败')
    })
}

/**
 * Admin call. Sends the current kmadmin `x-token` and does not send `x-user-id`.
 * @param {import('axios').AxiosRequestConfig & { loading?: boolean }} config
 */
export function koauthAdmin(config) {
  return koauthRequest(config, { admin: true })
}

/**
 * Koauth user-session call. Does not read or clear the admin session.
 * @param {string} sessionToken
 * @param {import('axios').AxiosRequestConfig & { loading?: boolean }} config
 */
export function koauthSession(sessionToken, config) {
  return koauthRequest(config, { sessionToken })
}

/**
 * Public Koauth call. Sends no admin token and no user session.
 * @param {import('axios').AxiosRequestConfig & { loading?: boolean }} config
 */
export function koauthPublic(config) {
  return koauthRequest(config, {})
}

function readBody(data) {
  if (data && data.code === 'ok') {
    return data.details
  }
  const body = data && typeof data === 'object' ? data : {}
  return rejectBody(body.code, body.message, body.details)
}

function rejectBody(code, message, details) {
  const error = new Error(message || '请求失败')
  error.koauth = true
  error.code = code || ''
  error.details = details
  ElMessage({
    showClose: true,
    message: error.message,
    type: 'error',
    grouping: true
  })
  return Promise.reject(error)
}

function openLoading(enabled) {
  if (!enabled) {
    return { close() {} }
  }
  let instance = null
  const timer = setTimeout(() => {
    instance = ElLoading.service()
  }, LOADING_DELAY)
  return {
    close() {
      clearTimeout(timer)
      if (instance) {
        instance.close()
      }
    }
  }
}
