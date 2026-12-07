<template>
  <div v-loading="loading">
    <header
      class="flex flex-wrap items-center justify-between gap-3 border border-[var(--el-border-color-light)] bg-[var(--el-bg-color)] px-5 py-4"
    >
      <div>
        <h1 class="m-0 text-lg font-600 tracking-0">报表配置</h1>
      </div>
      <div class="flex items-center gap-2">
        <el-button :disabled="saving" @click="resetDefaults">
          <svg-icon icon="lucide:rotate-ccw" class="mr-1" />
          恢复默认值
        </el-button>
        <el-button type="primary" :loading="saving" @click="save">
          <svg-icon icon="lucide:save" class="mr-1" />
          保存
        </el-button>
      </div>
    </header>

    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-position="top"
      class="border-x border-b border-[var(--el-border-color-light)] bg-[var(--el-bg-color)]"
    >
      <section class="border-b border-[var(--el-border-color-light)] px-5 py-5">
        <h2 class="mb-4 mt-0 text-base font-600 tracking-0">后台任务</h2>
        <div class="grid grid-cols-1 gap-x-6 gap-y-1 md:grid-cols-2">
          <el-form-item label="导出 Worker">
            <el-switch
              v-model="form.exportWorkerEnabled"
              active-text="启用"
              inactive-text="停用"
            />
          </el-form-item>
          <el-form-item label="邮件投递 Worker">
            <el-switch
              v-model="form.deliveryWorkerEnabled"
              active-text="启用"
              inactive-text="停用"
            />
          </el-form-item>
        </div>
      </section>

      <section class="border-b border-[var(--el-border-color-light)] px-5 py-5">
        <h2 class="mb-4 mt-0 text-base font-600 tracking-0">设计限制</h2>
        <div class="grid grid-cols-1 gap-x-6 gap-y-1 md:grid-cols-2 xl:grid-cols-3">
          <el-form-item label="单个报表区块数">
            <el-input-number
              v-model="form.maxBlocks"
              :min="1"
              :max="100"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
          <el-form-item label="单个报表参数数">
            <el-input-number
              v-model="form.maxParameters"
              :min="1"
              :max="200"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
          <el-form-item label="单个报表授权角色数">
            <el-input-number
              v-model="form.maxGrants"
              :min="1"
              :max="500"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
          <el-form-item label="预览行数">
            <el-input-number
              v-model="form.previewRows"
              :min="1"
              :max="5000"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
          <el-form-item label="单个报表调度数">
            <el-input-number
              v-model="form.maxSchedulesPerReport"
              :min="1"
              :max="500"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
        </div>
      </section>

      <section class="border-b border-[var(--el-border-color-light)] px-5 py-5">
        <h2 class="mb-4 mt-0 text-base font-600 tracking-0">导出执行</h2>
        <div class="grid grid-cols-1 gap-x-6 gap-y-1 md:grid-cols-2 xl:grid-cols-3">
          <el-form-item label="最大导出行数">
            <el-input-number
              v-model="form.maxExportRows"
              :min="1"
              :max="1000000"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
          <el-form-item label="最大 PDF 行数">
            <el-input-number
              v-model="form.maxPDFRows"
              :min="1"
              :max="100000"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
          <el-form-item label="全局导出并发数">
            <el-input-number
              v-model="form.maxConcurrentExports"
              :min="1"
              :max="64"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
          <el-form-item label="单用户导出并发数">
            <el-input-number
              v-model="form.maxExportsPerUser"
              :min="1"
              :max="20"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
          <el-form-item label="导出队列长度">
            <el-input-number
              v-model="form.maxQueuedExports"
              :min="1"
              :max="10000"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
          <el-form-item label="导出超时（秒）">
            <el-input-number
              v-model="form.exportTimeout"
              :min="30"
              :max="3600"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
        </div>
      </section>

      <section class="px-5 py-5">
        <h2 class="mb-4 mt-0 text-base font-600 tracking-0">产物存储</h2>
        <div class="grid grid-cols-1 gap-x-6 gap-y-1 md:grid-cols-2 xl:grid-cols-3">
          <el-form-item
            label="本地产物目录"
            prop="artifactLocalPath"
            class="md:col-span-2 xl:col-span-3"
          >
            <el-input v-model.trim="form.artifactLocalPath" maxlength="512" />
          </el-form-item>
          <el-form-item label="产物保留天数">
            <el-input-number
              v-model="form.artifactRetentionDays"
              :min="1"
              :max="365"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
          <el-form-item label="最大文件大小（MB）">
            <el-input-number
              v-model="form.maxFileSizeMB"
              :min="1"
              :max="1024"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
        </div>
      </section>
    </el-form>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import {
  getReportConfig,
  updateReportConfig
} from '@/plugin/report/api/report'

defineOptions({ name: 'ReportConfig' })

const defaults = Object.freeze({
  artifactLocalPath: 'uploads/report-artifacts',
  maxBlocks: 20,
  maxParameters: 50,
  maxGrants: 100,
  previewRows: 500,
  maxExportRows: 100000,
  maxPDFRows: 10000,
  exportWorkerEnabled: true,
  deliveryWorkerEnabled: true,
  maxConcurrentExports: 4,
  maxExportsPerUser: 2,
  maxQueuedExports: 1000,
  maxSchedulesPerReport: 50,
  exportTimeout: 600,
  artifactRetentionDays: 7,
  maxFileSizeMB: 100
})

const formRef = ref()
const loading = ref(false)
const saving = ref(false)
const form = reactive({
  version: 0,
  ...defaults
})
const rules = {
  artifactLocalPath: [
    { required: true, message: '请输入本地产物目录', trigger: 'blur' }
  ]
}

const applyConfig = (value) => {
  Object.assign(form, defaults, value || {})
}

const load = async () => {
  loading.value = true
  try {
    const response = await getReportConfig()
    if (response.code === 0) {
      applyConfig(response.data)
      return
    }
    ElMessage.error(response.msg || '加载报表配置失败')
  } finally {
    loading.value = false
  }
}

const resetDefaults = () => {
  Object.assign(form, defaults)
}

const save = async () => {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) {
    return
  }
  if (form.maxPDFRows > form.maxExportRows) {
    ElMessage.warning('最大 PDF 行数不能超过最大导出行数')
    return
  }
  saving.value = true
  try {
    const response = await updateReportConfig({ ...form })
    if (response.code === 0) {
      applyConfig(response.data)
      ElMessage.success('报表配置已生效')
      return
    }
    if (response.data?.reason === 'conflict') {
      await load()
      ElMessage.warning('配置已被其他管理员更新，已加载最新值')
      return
    }
    ElMessage.error(response.msg || '保存报表配置失败')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
