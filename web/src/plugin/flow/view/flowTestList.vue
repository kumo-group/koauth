<template>
  <div class="p-4">
    <el-skeleton :rows="3" animated />
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'

defineOptions({ name: 'FlowTestListLegacyRedirect' })

const router = useRouter()

onMounted(() => {
  router.replace({ name: 'flowWork' })
})
</script>
