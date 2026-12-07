<template>
  <div class="relative w-20 h-14 overflow-visible">
    <div class="absolute inset-0 box-border rounded-xl border-2 border-solid border-cyan-700 bg-cyan-600 flex items-center justify-center text-white">
      HTTP
    </div>
    <div class="absolute top-14 left-1/2 -translate-x-1/2 w-20 text-sm text-center">
      {{ data.title }}
    </div>
  </div>
</template>

<script setup>
import { ref, inject, onMounted } from 'vue'

defineOptions({
  name: 'HttpNode',
})

const data = ref({})
const getNode = inject('getNode')

onMounted(() => {
  const node = getNode()
  data.value = node.getData()
})
</script>

