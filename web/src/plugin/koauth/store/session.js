import { defineStore } from 'pinia'
import { useStorage } from '@vueuse/core'

export const useKoauthSessionStore = defineStore('koauth-session', () => {
  const token = useStorage('koauth-session', '')
  const user = useStorage('koauth-user', null)

  const setSession = (next) => {
    token.value = next?.token || ''
    user.value = next?.user || null
  }

  const clear = () => {
    token.value = ''
    user.value = null
  }

  return {
    token,
    user,
    setSession,
    clear
  }
})
