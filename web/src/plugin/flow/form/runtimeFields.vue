<template>
  <form-create
    v-if="isCustomForm"
    v-model:api="formApi"
    :rule="customRules"
    :option="customOptions"
  />
  <div v-else-if="fields.length" class="grid grid-cols-2 gap-x-4 max-md:grid-cols-1">
    <el-form-item
      v-for="field in fields"
      :key="field.key"
      :label="field.label || field.key"
      :required="Boolean(field.required)"
    >
      <el-input
        v-if="field.type === 'textarea'"
        v-model="value[field.key]"
        type="textarea"
        :rows="3"
        :placeholder="placeholder(field)"
      />
      <el-input-number
        v-else-if="field.type === 'number'"
        v-model="value[field.key]"
        class="w-full"
        controls-position="right"
      />
      <el-select
        v-else-if="field.type === 'select'"
        v-model="value[field.key]"
        class="w-full"
        clearable
        :placeholder="placeholder(field)"
      >
        <el-option
          v-for="option in field.options || []"
          :key="String(option.value)"
          :label="option.label"
          :value="option.value"
        />
      </el-select>
      <el-date-picker
        v-else-if="field.type === 'date' || field.type === 'datetime'"
        v-model="value[field.key]"
        class="w-full"
        :type="field.type"
        :value-format="field.type === 'date' ? 'YYYY-MM-DD' : 'YYYY-MM-DD HH:mm:ss'"
        :placeholder="placeholder(field)"
      />
      <el-switch v-else-if="field.type === 'switch'" v-model="value[field.key]" />
      <el-checkbox-group v-else-if="field.type === 'checkbox'" v-model="value[field.key]">
        <el-checkbox
          v-for="option in field.options || []"
          :key="String(option.value)"
          :value="option.value"
        >
          {{ option.label }}
        </el-checkbox>
      </el-checkbox-group>
      <el-input v-else v-model="value[field.key]" :placeholder="placeholder(field)" />
    </el-form-item>
  </div>
  <div v-else  class="mb-4">
    <el-alert type="info" :closable="false" title="当前节点无需填写业务字段" />
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { cloneSchemaValue, parseSchemaValue } from '@/plugin/customform/utils/schema'

const props = defineProps({
  runtimeForm: { type: Object, default: () => ({}) },
  schema: { type: [Object, Array, String], default: () => ({}) }
})

const value = defineModel({ type: Object, required: true })
const formApi = ref()

const runtimeForm = computed(() => props.runtimeForm || {})
const isCustomForm = computed(() => runtimeForm.value.source === 'customform')

const normalizedSchema = computed(() => {
  const schema = runtimeForm.value.schema ?? props.schema
  return parseSchemaValue(schema, {})
})

const fields = computed(() => (
  Array.isArray(normalizedSchema.value)
    ? normalizedSchema.value
    : normalizedSchema.value?.fields || []
))

const placeholder = (field) => field.placeholder || `请输入${field.label || field.key}`

// 字段值只做结构化复制，不能走 schema 的 JSON 解析：
// 解析会把字符串 "1" 变成数字 1，提交时后端类型校验会直接拒绝。
const cloneFieldValue = (input) => {
  if (input === null || typeof input !== 'object') return input
  return JSON.parse(JSON.stringify(input))
}

const buildRules = () => {
  const rules = cloneSchemaValue(runtimeForm.value.schema, [])
  // 内联表单的 schema 是 { fields: [...] }，不是 form-create 的规则数组；
  // 直接拿去遍历会报 “items is not iterable”，只有自定义表单才构建规则。
  if (!Array.isArray(rules)) return []
  const initialValues = value.value || {}
  const applyInitialValues = (items) => {
    for (const rule of items) {
      if (rule?.field && Object.hasOwn(initialValues, rule.field)) {
        rule.value = cloneFieldValue(initialValues[rule.field])
      }
      if (Array.isArray(rule?.children)) applyInitialValues(rule.children)
    }
  }
  applyInitialValues(rules)
  return rules
}

// 规则只在表单定义变化时重建。如果跟随 value 重建，每次提交回写表单值都会
// 重设一次规则，用户之后的修改会被旧值覆盖，表现为“改了也不录入”。
const customRules = ref([])

watch(
  () => [isCustomForm.value, runtimeForm.value.schema, props.schema],
  () => {
    customRules.value = isCustomForm.value ? buildRules() : []
  },
  { immediate: true }
)

const customOptions = computed(() => ({
  ...cloneSchemaValue(runtimeForm.value.options, {}),
  submitBtn: false,
  resetBtn: false
}))

const validateInline = () => {
  for (const field of fields.value) {
    if (!field.required) continue
    const current = value.value[field.key]
    const empty = current === undefined || current === null || current === '' ||
      (Array.isArray(current) && current.length === 0)
    if (empty) return `${field.label || field.key}不能为空`
  }
  return ''
}

const validate = async () => {
  if (!isCustomForm.value) return validateInline()
  if (!formApi.value) return '表单尚未加载完成'
  try {
    await formApi.value.validate()
  } catch (_) {
    return '请检查表单中的必填项'
  }
  value.value = formApi.value.formData()
  return ''
}

defineExpose({ validate })
</script>
