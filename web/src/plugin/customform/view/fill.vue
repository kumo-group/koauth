<template>
  <div class="kma-form-box mx-auto max-w-3xl">
    <div class="mb-5 flex flex-wrap items-start justify-between gap-3">
      <div>
        <div class="text-xl font-semibold">{{ runtime.name || '填写表单' }}</div>
        <div v-if="runtime.description" class="mt-2 text-sm leading-6 text-muted-foreground">
          {{ runtime.description }}
        </div>
        <el-tag v-if="runtime.version.version" class="mt-2" effect="plain">
          v{{ runtime.version.version }}
        </el-tag>
      </div>
      <el-button @click="back">
        <svg-icon icon="lucide:arrow-left" class="mr-1 h-4 w-4" />
        返回
      </el-button>
    </div>

    <el-skeleton v-if="loading" :rows="8" animated />
    <template v-else>
      <form-create
        v-model:api="formApi"
        :rule="rules"
        :option="options"
      />
      <div class="mt-5 flex justify-end gap-2 border-t border-base pt-4">
        <el-button @click="resetForm">
          <svg-icon icon="lucide:rotate-ccw" class="mr-1 h-4 w-4" />
          重置
        </el-button>
        <el-button type="primary" :loading="submitting" @click="submitForm">
          <svg-icon icon="lucide:send" class="mr-1 h-4 w-4" />
          提交
        </el-button>
      </div>
    </template>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  createSubmission,
  getRuntimeForm
} from '@/plugin/customform/api/form'
import { cloneSchemaValue } from '@/plugin/customform/utils/schema'

defineOptions({
  name: 'CustomFormFill'
})

const route = useRoute()
const router = useRouter()
const loading = ref(true)
const submitting = ref(false)
const formApi = ref()
const rules = ref([])
const options = ref({
  submitBtn: false,
  resetBtn: false
})
const runtime = reactive({
  ID: 0,
  name: '',
  description: '',
  version: {}
})

const loadRuntime = async () => {
  loading.value = true
  try {
    const res = await getRuntimeForm({ ID: Number(route.query.ID) })
    if (res.code === 0) {
      Object.assign(runtime, res.data)
      rules.value = cloneSchemaValue(res.data.version.schema, [])
      options.value = {
        ...cloneSchemaValue(res.data.version.options, {}),
        submitBtn: false,
        resetBtn: false
      }
    }
  } finally {
    loading.value = false
  }
}

const submitForm = async () => {
  if (!formApi.value) {
    return
  }
  submitting.value = true
  try {
    await formApi.value.validate()
    const res = await createSubmission({
      formID: runtime.ID,
      versionID: runtime.version.ID,
      data: formApi.value.formData()
    })
    if (res.code === 0) {
      ElMessage.success('提交成功')
      formApi.value.resetFields()
    }
  } finally {
    submitting.value = false
  }
}

const resetForm = () => formApi.value?.resetFields()
const back = () => router.push({ name: 'customFormList' })

loadRuntime()
</script>
