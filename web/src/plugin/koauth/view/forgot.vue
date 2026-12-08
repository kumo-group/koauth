<script setup>
import { onUnmounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { sendResetCode } from '@/plugin/koauth/api/user'

const router = useRouter()
const email = ref('')
const seconds = ref(0)
const sending = ref(false)
let timer = 0

const startCountdown = () => {
  seconds.value = 60
  timer = window.setInterval(() => {
    seconds.value -= 1
    if (seconds.value <= 0) {
      window.clearInterval(timer)
      timer = 0
    }
  }, 1000)
}

const submit = async () => {
  if (!email.value || seconds.value > 0) {
    return
  }
  sending.value = true
  try {
    await sendResetCode(email.value)
    startCountdown()
    await router.push({
      name: 'KoauthReset',
      query: { email: email.value }
    })
  } catch {
    // The client already shows the response message.
  } finally {
    sending.value = false
  }
}

onUnmounted(() => {
  if (timer) {
    window.clearInterval(timer)
  }
})
</script>

<template>
  <div class="min-h-screen flex items-center justify-center p-6">
    <el-card class="w-full max-w-md">
      <template #header>
        <span>忘记密码</span>
      </template>
      <el-form label-position="top" @submit.prevent="submit">
        <el-form-item label="邮箱">
          <el-input v-model="email" autocomplete="email" />
        </el-form-item>
        <el-button type="primary" class="w-full" :disabled="seconds > 0" :loading="sending" native-type="submit">
          {{ seconds > 0 ? `${seconds}s` : '发送验证码' }}
        </el-button>
        <div class="mt-4">
          <router-link to="/koauth/login">
            返回登录
          </router-link>
        </div>
      </el-form>
    </el-card>
  </div>
</template>
