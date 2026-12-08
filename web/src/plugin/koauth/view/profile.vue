<script setup>
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { getMe, updateMe } from '@/plugin/koauth/api/user'
import { useKoauthSessionStore } from '@/plugin/koauth/store/session'

const STATUS_LABEL = {
  1: '待审核',
  2: '正常',
  3: '已拒绝',
  4: '已停用'
}

const router = useRouter()
const session = useKoauthSessionStore()

const email = ref('')
const statusLabel = ref('')
const displayName = ref('')
const avatarURL = ref('')
const phone = ref('')
const saving = ref(false)

const leave = () => {
  session.clear()
  return router.replace({
    name: 'KoauthLogin',
    query: { redirect: '/koauth/profile' }
  })
}

const applyUser = (user) => {
  session.user = user
  email.value = user?.email || ''
  statusLabel.value = STATUS_LABEL[user?.status] || ''
  displayName.value = user?.display_name || ''
  avatarURL.value = user?.avatar_url || ''
  phone.value = user?.phone || ''
}

const load = async () => {
  if (!session.token) {
    await leave()
    return
  }
  try {
    const user = await getMe(session.token)
    applyUser(user)
  } catch (error) {
    if (error.code === 'invalid_credentials') {
      await leave()
    }
  }
}

const save = async () => {
  if (!displayName.value) {
    ElMessage.warning('请填写显示名')
    return
  }
  saving.value = true
  try {
    const user = await updateMe(session.token, {
      display_name: displayName.value,
      avatar_url: avatarURL.value,
      phone: phone.value
    })
    applyUser(user)
    ElMessage.success('已保存')
  } catch (error) {
    if (error.code === 'invalid_credentials') {
      await leave()
    }
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <el-card class="w-full max-w-md">
    <template #header>
      <span>个人资料</span>
    </template>
    <el-form label-position="top" @submit.prevent="save">
      <el-form-item label="邮箱">
        <el-input :model-value="email" disabled />
      </el-form-item>
      <el-form-item label="状态">
        <el-input :model-value="statusLabel" disabled />
      </el-form-item>
      <el-form-item label="显示名">
        <el-input v-model="displayName" />
      </el-form-item>
      <el-form-item label="头像地址">
        <el-input v-model="avatarURL" />
      </el-form-item>
      <el-form-item label="手机">
        <el-input v-model="phone" />
      </el-form-item>
      <el-button type="primary" :loading="saving" native-type="submit">
        保存
      </el-button>
    </el-form>
  </el-card>
</template>
