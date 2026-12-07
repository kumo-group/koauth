<template>
  <div class="flex flex-wrap gap-1">
    <el-tag v-for="(item, index) in items" :key="index" size="small" type="info">
      {{ permissionSourceLabel(item) }}
    </el-tag>
  </div>
</template>

<script setup>
import { permissionSourceLabel } from '@/utils/permissionResources'
defineProps({ items: { type: Array, default: () => [] } })
</script>
