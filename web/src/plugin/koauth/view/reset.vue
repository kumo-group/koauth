<script setup>
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { resetPassword } from '@/plugin/koauth/api/user'
import { useKoauthSessionStore } from '@/plugin/koauth/store/session'

const route = useRoute()
const router = useRouter()
const session = useKoauthSessionStore()

const email = ref(typeof route.query.email === 'string' ? route.query.email : '')
const code = ref('')
const password = ref('')
const confirmPassword = ref('')
const submitting = ref(false)

const submit = async () => {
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
    await resetPassword({
      email: email.value,
      code: code.value,
      password: password.value
    })
    session.clear()
    ElMessage.success('密码已重置')
    await router.push({ name: 'KoauthLogin' })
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
        <span>重置密码</span>
      </template>
      <el-form label-position="top" @submit.prevent="submit">
        <el-form-item label="邮箱">
          <el-input v-model="email" autocomplete="email" />
        </el-form-item>
        <el-form-item label="验证码">
          <el-input v-model="code" maxlength="6" />
        </el-form-item>
        <el-form-item label="新密码">
          <el-input v-model="password" type="password" show-password autocomplete="new-password" />
        </el-form-item>
        <el-form-item label="确认密码">
          <el-input v-model="confirmPassword" type="password" show-password autocomplete="new-password" />
        </el-form-item>
        <el-button type="primary" class="w-full" :loading="submitting" native-type="submit">
          重置密码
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
