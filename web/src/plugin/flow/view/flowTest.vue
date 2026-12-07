<template>
  <div class="p-4">
    <el-skeleton :rows="3" animated />
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'

defineOptions({ name: 'FlowTestLegacyRedirect' })

const route = useRoute()
const router = useRouter()

onMounted(() => {
  router.replace({
    name: 'flowWorkDetail',
    params: { workUUID: route.params.workUUID },
    query: route.query
  })
})
</script>
