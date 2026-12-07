<template>
  <div class="relative inline-flex h-9 min-w-9 items-center justify-center">
    <IconButton
      icon="lucide:bell"
      label="站内信"
      aria-label="打开站内信"
      title="站内信"
      data-testid="notify-bell"
      @click="openInbox"
    />
    <span
      v-if="hasUnread"
      class="pointer-events-none absolute right-1 top-1 h-2 w-2 rounded-full bg-error"
      aria-hidden="true"
      data-testid="notify-unread-dot"
    />
  </div>
</template>

<script setup>
  import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
  import { useRouter } from 'vue-router'
  import IconButton from '@/components/iconButton/index.vue'
  import { emitter } from '@/utils/bus.js'
  import { getMyUnreadCount } from '@/plugin/notify/api/inbox'
  import { useNotifyStream } from '@/plugin/notify/api/useNotifyStream'
  import {
    NOTIFY_UNREAD_CHANGED,
    unreadTotalFromResponse
  } from './notify-bell-state.js'

  defineOptions({ name: 'NotifyBell' })

  const router = useRouter()
  const unreadTotal = ref(0)
  const hasUnread = computed(() => unreadTotal.value > 0)

  const refreshUnread = async () => {
    const response = await getMyUnreadCount()
    unreadTotal.value = unreadTotalFromResponse(response)
  }

  const applyUnreadTotal = (total) => {
    const value = Number(total)
    unreadTotal.value = Number.isFinite(value) && value > 0 ? value : 0
  }

  const openInbox = () => {
    router.push({ name: 'notifyInbox' })
  }

  useNotifyStream({
    onMessage: refreshUnread,
    onRecall: refreshUnread
  })

  onMounted(() => {
    emitter.on(NOTIFY_UNREAD_CHANGED, applyUnreadTotal)
    refreshUnread()
  })

  onBeforeUnmount(() => {
    emitter.off(NOTIFY_UNREAD_CHANGED, applyUnreadTotal)
  })
</script>
