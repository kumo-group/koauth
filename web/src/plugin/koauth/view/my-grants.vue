<script setup>
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { listMyGrants } from '@/plugin/koauth/api/user'
import { useKoauthSessionStore } from '@/plugin/koauth/store/session'

const router = useRouter()
const session = useKoauthSessionStore()
const grants = ref([])

const leave = () => {
  session.clear()
  return router.replace({
    name: 'KoauthLogin',
    query: { redirect: '/koauth/grants' }
  })
}

onMounted(async () => {
  if (!session.token) {
    await leave()
    return
  }
  try {
    const result = await listMyGrants(session.token)
    grants.value = Array.isArray(result) ? result : []
  } catch (error) {
    if (error.code === 'invalid_credentials') {
      await leave()
    }
  }
})
</script>

<template>
  <div class="kma-table-box">
    <el-table :data="grants">
      <el-table-column prop="app_id" label="应用" min-width="220" />
      <el-table-column prop="status" label="状态" width="100" />
      <el-table-column label="权限" min-width="180">
        <template #default="{ row }">
          {{ Array.isArray(row.permissions) ? row.permissions.join(' ') : '' }}
        </template>
      </el-table-column>
      <el-table-column prop="expires_at" label="过期时间" min-width="180" />
    </el-table>
  </div>
</template>
