<script setup>
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useStorage } from '@vueuse/core'
import { ElMessage } from 'element-plus'
import { loginUser } from '@/plugin/koauth/api/user'
import { useKoauthSessionStore } from '@/plugin/koauth/store/session'

const route = useRoute()
const router = useRouter()
const session = useKoauthSessionStore()
const rememberedEmail = useStorage('koauth-remember-email', '')

const email = ref(rememberedEmail.value || '')
const password = ref('')
const remember = ref(Boolean(rememberedEmail.value))
const submitting = ref(false)

const goNext = async () => {
  const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : ''
  if (redirect.startsWith('/koauth/') && !redirect.startsWith('/koauth/login')) {
    await router.replace(redirect)
    return
  }
  await router.replace({ name: 'KoauthProfile' })
}

onMounted(async () => {
  if (session.token) {
    await goNext()
  }
})

const submit = async () => {
  if (!email.value || !password.value) {
    ElMessage.warning('请填写邮箱和密码')
    return
  }
  submitting.value = true
  try {
    const details = await loginUser({
      email: email.value,
      password: password.value
    })
    session.setSession(details)
    if (remember.value) {
      rememberedEmail.value = email.value
    } else {
      rememberedEmail.value = ''
    }
    await goNext()
  } catch {
    // The client already shows the response message.
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="min-h-screen flex items-center justify-center p-6">
    <el-card class="w-full max-w-md">
      <template #header>
        <span>登录</span>
      </template>
      <el-form label-position="top" @submit.prevent="submit">
        <el-form-item label="邮箱">
          <el-input v-model="email" autocomplete="username" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="password" type="password" show-password autocomplete="current-password" />
        </el-form-item>
        <el-form-item>
          <el-checkbox v-model="remember">
            记住邮箱
          </el-checkbox>
        </el-form-item>
        <el-button type="primary" class="w-full" :loading="submitting" native-type="submit">
          登录
        </el-button>
        <div class="flex justify-between mt-4">
          <router-link to="/koauth/register">
            注册
          </router-link>
          <router-link to="/koauth/forgot">
            忘记密码
          </router-link>
        </div>
      </el-form>
    </el-card>
  </div>
</template>
