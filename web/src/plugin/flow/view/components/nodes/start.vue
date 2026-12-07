<template>
  <div class="relative w-14 h-14 overflow-visible">
    <div class="absolute inset-0 box-border rounded-full border-2 border-solid border-green-600 bg-green-500 flex items-center justify-center text-white">
      开始
    </div>
    <div class="absolute top-14 left-1/2 -translate-x-1/2 w-14 text-sm text-center">{{data.title}}</div>
  </div>
</template>

<script setup>
import { ref,inject,onMounted } from 'vue'

defineOptions({
  name: 'StartNode',
})

const getNode = inject('getNode')

const data = ref({})

onMounted(() => {
  const node = getNode()
  data.value = node.getData()
})

</script>
