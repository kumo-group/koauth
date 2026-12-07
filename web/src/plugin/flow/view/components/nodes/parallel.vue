<template>
  <div class="relative w-14 h-14 overflow-visible">
    <div class="absolute left-1/2 top-1/2 box-border w-10 h-10 -translate-x-1/2 -translate-y-1/2 bg-amber-500 border-2 border-solid border-amber-600 transform rotate-45 flex items-center justify-center text-white">
      <span class="-rotate-45">并行</span>
    </div>
    <div class="absolute top-14 left-1/2 -translate-x-1/2 w-14 text-sm text-center">
      {{ data.title }}
    </div>
  </div>
</template>

<script setup>
import {ref, inject, onMounted} from 'vue'

defineOptions({
  name: 'ParallelNode',
})

const data = ref({})
const getNode = inject('getNode')

onMounted(() => {
  const node = getNode()
  data.value = node.getData()
})

</script>
