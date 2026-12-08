<script setup>
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { changePassword } from '@/plugin/koauth/api/user'
import { useKoauthSessionStore } from '@/plugin/koauth/store/session'

const router = useRouter()
const session = useKoauthSessionStore()

const currentPassword = ref('')
const password = ref('')
const confirmPassword = ref('')
const submitting = ref(false)

const leave = () => {
  session.clear()
  return router.replace({
    name: 'KoauthLogin',
    query: { redirect: '/koauth/password' }
  })
}

onMounted(async () => {
  if (!session.token) {
    await leave()
  }
})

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
    await changePassword(session.token, {
      current_password: currentPassword.value,
      password: password.value
    })
    session.clear()
    ElMessage.success('密码已修改，请重新登录')
    await router.replace({ name: 'KoauthLogin' })
  } catch {
    // A wrong current password uses the same code as an expired session.
    // The client already shows the message. Stay on this page.
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <el-card class="w-full max-w-md">
    <template #header>
      <span>修改密码</span>
    </template>
      <el-form label-position="top" @submit.prevent="submit">
        <el-form-item label="当前密码">
          <el-input v-model="currentPassword" type="password" show-password autocomplete="current-password" />
        </el-form-item>
        <el-form-item label="新密码">
          <el-input v-model="password" type="password" show-password autocomplete="new-password" />
        </el-form-item>
        <el-form-item label="确认密码">
          <el-input v-model="confirmPassword" type="password" show-password autocomplete="new-password" />
        </el-form-item>
        <el-button type="primary" :loading="submitting" native-type="submit">
          保存
        </el-button>
      </el-form>
    </el-card>
</template>
