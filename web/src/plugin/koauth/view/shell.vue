<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { logoutUser } from '@/plugin/koauth/api/user'
import { useKoauthSessionStore } from '@/plugin/koauth/store/session'

const route = useRoute()
const router = useRouter()
const session = useKoauthSessionStore()

const email = computed(() => session.user?.email || '')

const items = [
  { name: 'KoauthProfile', title: '个人资料', to: '/koauth/profile' },
  { name: 'KoauthPassword', title: '修改密码', to: '/koauth/password' },
  { name: 'KoauthMyGrants', title: '应用权限', to: '/koauth/grants' }
]

const logout = async () => {
  try {
    if (session.token) {
      await logoutUser(session.token)
    }
  } catch {
    // An expired session still leaves the shell.
  }
  session.clear()
  await router.replace({ name: 'KoauthLogin' })
}
</script>

<template>
  <div class="bg-main text-base-text w-screen h-screen">
    <header class="h-16 flex items-center justify-between px-4">
      <span>Koauth</span>
      <div class="flex items-center gap-4">
        <span>{{ email }}</span>
        <el-button link @click="logout">
          退出
        </el-button>
      </div>
    </header>
    <div class="flex h-[calc(100vh-4rem)]">
      <aside class="w-52 shrink-0 px-3 py-4 flex flex-col gap-2">
        <router-link
          v-for="item in items"
          :key="item.name"
          :to="item.to"
          class="px-3 py-2 rounded"
          :class="route.name === item.name ? 'font-semibold' : ''"
        >
          {{ item.title }}
        </router-link>
      </aside>
      <main class="flex-1 overflow-auto p-4">
        <router-view />
      </main>
    </div>
  </div>
</template>
