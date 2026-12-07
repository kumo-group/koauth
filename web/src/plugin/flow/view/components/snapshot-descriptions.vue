<template>
  <el-descriptions :column="2" border class="w-full">
    <el-descriptions-item
      v-for="entry in entries"
      :key="entry.key"
      :label="entry.label"
      :span="entry.children?.length ? 2 : 1"
    >
      <el-descriptions
        v-if="entry.children?.length"
        :column="2"
        border
        class="w-full"
      >
        <el-descriptions-item
          v-for="child in entry.children"
          :key="child.key"
          :label="child.label"
        >
          {{ displayValue(child.value) }}
        </el-descriptions-item>
      </el-descriptions>
      <template v-else>
        {{ displayValue(entry.value) }}
      </template>
    </el-descriptions-item>
  </el-descriptions>
</template>

<script setup>
defineOptions({ name: 'FlowSnapshotDescriptions' })

defineProps({
  entries: { type: Array, default: () => [] }
})

const displayValue = (value) => {
  if (value === null || value === undefined || value === '') return '-'
  if (typeof value === 'object') return JSON.stringify(value)
  if (typeof value === 'boolean') return value ? '是' : '否'
  return String(value)
}
</script>
