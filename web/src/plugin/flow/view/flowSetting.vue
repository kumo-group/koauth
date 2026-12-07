<template>
  <div class="p-4">
    <el-skeleton :rows="3" animated />
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'

defineOptions({ name: 'FlowSettingLegacyRedirect' })

const route = useRoute()
const router = useRouter()

onMounted(() => {
  router.replace({
    name: 'flowDefinitionDesigner',
    params: { uuid: route.params.uuid },
    query: route.query
  })
})
</script>
