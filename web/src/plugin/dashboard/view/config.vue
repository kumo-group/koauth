<template>
  <div v-loading="loading">
    <header
      class="flex flex-wrap items-center justify-between gap-3 border border-[var(--el-border-color-light)] bg-[var(--el-bg-color)] px-5 py-4"
    >
      <div>
        <h1 class="m-0 text-lg font-600 tracking-0">看板配置</h1>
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
      label-position="top"
      class="border-x border-b border-[var(--el-border-color-light)] bg-[var(--el-bg-color)]"
    >
      <section class="border-b border-[var(--el-border-color-light)] px-5 py-5">
        <h2 class="mb-4 mt-0 text-base font-600 tracking-0">资源上限</h2>
        <div class="grid grid-cols-1 gap-x-6 gap-y-1 md:grid-cols-2 xl:grid-cols-3">
          <el-form-item label="单个看板图表数">
            <el-input-number
              v-model="form.maxPanels"
              :min="1"
              :max="100"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
          <el-form-item label="单个看板变量数">
            <el-input-number
              v-model="form.maxVariables"
              :min="1"
              :max="100"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
          <el-form-item label="单个看板授权角色数">
            <el-input-number
              v-model="form.maxGrants"
              :min="1"
              :max="500"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
          <el-form-item label="单图表结果行数">
            <el-input-number
              v-model="form.maxPanelResultRows"
              :min="1"
              :max="10000"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
        </div>
      </section>

      <section class="px-5 py-5">
        <h2 class="mb-4 mt-0 text-base font-600 tracking-0">执行策略</h2>
        <div class="grid grid-cols-1 gap-x-6 gap-y-1 md:grid-cols-2 xl:grid-cols-3">
          <el-form-item label="最小刷新间隔（秒）">
            <el-input-number
              v-model="form.minRefreshInterval"
              :min="1"
              :max="3600"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
          <el-form-item label="看板执行超时（秒）">
            <el-input-number
              v-model="form.dashboardTimeout"
              :min="1"
              :max="600"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
          <el-form-item label="单次看板图表并发数">
            <el-input-number
              v-model="form.maxPanelConcurrency"
              :min="1"
              :max="32"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
          <el-form-item label="全局查询并发数">
            <el-input-number
              v-model="form.maxConcurrentQueries"
              :min="1"
              :max="256"
              controls-position="right"
              class="!w-full"
            />
          </el-form-item>
          <el-form-item label="单用户并发执行数">
            <el-input-number
              v-model="form.maxConcurrentRunsPerUser"
              :min="1"
              :max="20"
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
  getDashboardConfig,
  updateDashboardConfig
} from '@/plugin/dashboard/api/dashboard'

defineOptions({ name: 'DashboardConfig' })

const defaults = Object.freeze({
  maxPanels: 30,
  maxVariables: 20,
  maxGrants: 100,
  minRefreshInterval: 15,
  dashboardTimeout: 60,
  maxPanelConcurrency: 6,
  maxConcurrentQueries: 32,
  maxConcurrentRunsPerUser: 2,
  maxPanelResultRows: 2000
})

const formRef = ref()
const loading = ref(false)
const saving = ref(false)
const form = reactive({
  version: 0,
  ...defaults
})

const applyConfig = (value) => {
  Object.assign(form, defaults, value || {})
}

const load = async () => {
  loading.value = true
  try {
    const response = await getDashboardConfig()
    if (response.code === 0) {
      applyConfig(response.data)
      return
    }
    ElMessage.error(response.msg || '加载看板配置失败')
  } finally {
    loading.value = false
  }
}

const resetDefaults = () => {
  Object.assign(form, defaults)
}

const save = async () => {
  if (form.maxPanelConcurrency > form.maxConcurrentQueries) {
    ElMessage.warning('单次看板图表并发数不能超过全局查询并发数')
    return
  }
  saving.value = true
  try {
    const response = await updateDashboardConfig({ ...form })
    if (response.code === 0) {
      applyConfig(response.data)
      ElMessage.success('看板配置已生效')
      return
    }
    if (response.data?.reason === 'conflict') {
      await load()
      ElMessage.warning('配置已被其他管理员更新，已加载最新值')
      return
    }
    ElMessage.error(response.msg || '保存看板配置失败')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
