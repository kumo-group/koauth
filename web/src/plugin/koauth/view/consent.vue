<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { consentAuthorize, previewAuthorize } from '@/plugin/koauth/api/oauth'
import { useKoauthSessionStore } from '@/plugin/koauth/store/session'

const QUERY_KEYS = [
  'client_id',
  'redirect_uri',
  'response_type',
  'scope',
  'state',
  'code_challenge',
  'code_challenge_method'
]

const route = useRoute()
const router = useRouter()
const session = useKoauthSessionStore()

const consent = ref(null)
const submitting = ref(false)

const email = computed(() => session.user?.email || '')
const scopes = computed(() => Array.isArray(consent.value?.scope) ? consent.value.scope : [])

const queryFields = () => {
  const fields = {}
  QUERY_KEYS.forEach((key) => {
    const value = route.query[key]
    fields[key] = typeof value === 'string' ? value : ''
  })
  return fields
}

const leave = () => {
  session.clear()
  return router.replace({
    name: 'KoauthLogin',
    query: { redirect: route.fullPath }
  })
}

const load = async () => {
  if (!session.token) {
    await router.replace({
      name: 'KoauthLogin',
      query: { redirect: route.fullPath }
    })
    return
  }
  try {
    consent.value = await previewAuthorize(session.token, queryFields())
  } catch (error) {
    if (error.code === 'invalid_credentials') {
      await leave()
    }
  }
}

const allow = async () => {
  if (!consent.value) {
    return
  }
  submitting.value = true
  try {
    const issued = await consentAuthorize(session.token, queryFields())
    const url = new URL(issued.redirect_uri)
    url.searchParams.set('code', issued.code)
    if (issued.state) {
      url.searchParams.set('state', issued.state)
    }
    window.location.assign(url.toString())
  } catch (error) {
    if (error.code === 'invalid_credentials') {
      await leave()
    }
  } finally {
    submitting.value = false
  }
}

const deny = () => {
  if (!consent.value?.redirect_uri) {
    return
  }
  const url = new URL(consent.value.redirect_uri)
  url.searchParams.set('error', 'access_denied')
  if (consent.value.state) {
    url.searchParams.set('state', consent.value.state)
  }
  window.location.assign(url.toString())
}

onMounted(load)
</script>

<template>
  <div class="min-h-screen flex items-center justify-center p-6">
    <el-card class="w-full max-w-md">
      <template #header>
        <span>授权</span>
      </template>
      <div v-if="consent" class="flex flex-col gap-4">
        <p v-if="email">
          当前账号 {{ email }}
        </p>
        <p>客户端 {{ consent.client_id }}</p>
        <p>应用 {{ consent.app_id }}</p>
        <ul class="flex flex-col gap-2">
          <li v-for="item in scopes" :key="item">
            {{ item }}
          </li>
        </ul>
        <div class="flex gap-2">
          <el-button class="flex-1" @click="deny">
            拒绝
          </el-button>
          <el-button type="primary" class="flex-1" :loading="submitting" @click="allow">
            授权并继续
          </el-button>
        </div>
      </div>
      <el-button v-else disabled>
        拒绝
      </el-button>
    </el-card>
  </div>
</template>
