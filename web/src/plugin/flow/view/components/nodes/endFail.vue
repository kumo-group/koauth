<template>
  <div class="relative w-14 h-14 overflow-visible">
    <div class="absolute inset-0 box-border rounded-full border-2 border-solid border-rose-600 bg-rose-500 flex items-center justify-center text-white">
      失败
    </div>
    <div class="absolute top-14 left-1/2 -translate-x-1/2 w-16 text-sm text-center">
      {{ data.title }}
    </div>
  </div>
</template>

<script setup>
import { inject, onMounted, ref } from 'vue'

defineOptions({
  name: 'EndFailNode',
})

const data = ref({})
const getNode = inject('getNode')

onMounted(() => {
  const node = getNode()
  data.value = node.getData()
})
</script>

