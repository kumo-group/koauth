<template>
  <el-input-number
    v-if="['integer', 'number'].includes(parameter.type)"
    v-model="model"
    controls-position="right"
  />
  <el-select v-else-if="parameter.type === 'boolean'" v-model="model" clearable>
    <el-option label="是" :value="true" />
    <el-option label="否" :value="false" />
  </el-select>
  <el-date-picker
    v-else-if="parameter.type === 'date'"
    v-model="model"
    type="date"
    value-format="YYYY-MM-DD"
  />
  <el-date-picker
    v-else-if="parameter.type === 'datetime'"
    v-model="model"
    type="datetime"
    value-format="YYYY-MM-DD HH:mm:ss"
  />
  <el-date-picker
    v-else-if="parameter.type === 'date_range'"
    v-model="model"
    type="daterange"
    value-format="YYYY-MM-DD"
    range-separator="至"
  />
  <el-select
    v-else-if="['select', 'multi_select'].includes(parameter.type)"
    v-model="model"
    :multiple="parameter.type === 'multi_select'"
    clearable
    filterable
  >
    <el-option
      v-for="option in options"
      :key="String(option.value)"
      :label="option.label"
      :value="option.value"
    />
  </el-select>
  <el-input v-else v-model="model" clearable @keyup.enter="$emit('enter')" />
</template>

<script setup>
  import { computed } from 'vue'
  import { parameterOptions } from '@/plugin/report/utils/report'

  const model = defineModel()
  const props = defineProps({
    parameter: {
      type: Object,
      required: true
    }
  })
  defineEmits(['enter'])
  const options = computed(() => parameterOptions(props.parameter))
</script>

<style scoped>
  :deep(.el-date-editor),
  :deep(.el-input-number),
  .el-select,
  .el-input {
    width: 100%;
  }
</style>
