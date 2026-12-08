<script setup>
import { onUnmounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { registerUser, sendRegisterCode } from '@/plugin/koauth/api/user'

const router = useRouter()

const email = ref('')
const displayName = ref('')
const code = ref('')
const password = ref('')
const confirmPassword = ref('')
const accepted = ref(false)
const seconds = ref(0)
const sending = ref(false)
const submitting = ref(false)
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

const sendCode = async () => {
  if (!email.value || seconds.value > 0) {
    return
  }
  sending.value = true
  try {
    await sendRegisterCode(email.value)
    startCountdown()
  } catch {
    // The client already shows the response message.
  } finally {
    sending.value = false
  }
}

const submit = async () => {
  if (!accepted.value) {
    ElMessage.warning('请先同意条款')
    return
  }
  if (password.value.length < 8) {
    ElMessage.warning('密码至少 8 位')
    return
  }
  if (password.value !== confirmPassword.value) {
    ElMessage.warning('两次密码不一致')
    return
  }
  submitting.value = true
  try {
    await registerUser({
      email: email.value,
      code: code.value,
      password: password.value,
      display_name: displayName.value
    })
    ElMessage.success('账号已提交，等待审核')
    await router.push({ name: 'KoauthLogin' })
  } catch {
    // The client already shows the response message.
  } finally {
    submitting.value = false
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
        <span>注册</span>
      </template>
      <el-form label-position="top" @submit.prevent="submit">
        <el-form-item label="邮箱">
          <el-input v-model="email" autocomplete="email" />
        </el-form-item>
        <el-form-item label="显示名">
          <el-input v-model="displayName" />
        </el-form-item>
        <el-form-item label="验证码">
          <div class="flex gap-2 w-full">
            <el-input v-model="code" maxlength="6" />
            <el-button :disabled="seconds > 0" :loading="sending" @click="sendCode">
              {{ seconds > 0 ? `${seconds}s` : '发送验证码' }}
            </el-button>
          </div>
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="password" type="password" show-password autocomplete="new-password" />
        </el-form-item>
        <el-form-item label="确认密码">
          <el-input v-model="confirmPassword" type="password" show-password autocomplete="new-password" />
        </el-form-item>
        <el-form-item>
          <el-checkbox v-model="accepted">
            我已阅读并同意条款
          </el-checkbox>
        </el-form-item>
        <el-button type="primary" class="w-full" :loading="submitting" native-type="submit">
          注册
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
