<template>
  <div>
    <div class="kma-form-box">
      <div class="mb-5 flex flex-wrap items-center justify-between gap-3">
        <div>
          <div class="text-base font-medium">运行配置</div>
          <div class="mt-1 text-sm text-[var(--el-text-color-secondary)]">
            当前配置版本 {{ form.version || '-' }}，最后更新 {{ formatFlowTime(form.UpdatedAt) }}
          </div>
        </div>
        <el-button circle title="刷新" :loading="loading" @click="load">
          <svg-icon icon="lucide:refresh-cw" class="h-4 w-4" />
        </el-button>
      </div>

      <el-alert v-if="error" class="mb-4" type="error" :closable="false" :title="error" />
      <el-skeleton v-if="loading && !loaded" :rows="10" animated />
      <el-form v-else ref="formRef" :model="form" :rules="rules" label-position="top">
        <section class="border-b border-[var(--el-border-color-lighter)] pb-5">
          <div class="mb-4 font-medium">容量限制</div>
          <div class="grid grid-cols-1 gap-x-5 md:grid-cols-2 xl:grid-cols-4">
            <el-form-item label="单流程最大节点数" prop="maxNodesPerGraph">
              <el-input-number v-model="form.maxNodesPerGraph" class="w-full" :min="2" :max="2000" />
            </el-form-item>
            <el-form-item label="单并行节点最大分支数" prop="maxParallelBranches">
              <el-input-number v-model="form.maxParallelBranches" class="w-full" :min="2" :max="100" />
            </el-form-item>
            <el-form-item label="单用户最大活动实例数" prop="maxActiveWorksPerUser">
              <el-input-number v-model="form.maxActiveWorksPerUser" class="w-full" :min="1" :max="10000" />
            </el-form-item>
            <el-form-item label="单流程最大授权角色数" prop="maxGrantsPerFlow">
              <el-input-number v-model="form.maxGrantsPerFlow" class="w-full" :min="1" :max="1000" />
            </el-form-item>
          </div>
        </section>

        <section class="border-b border-[var(--el-border-color-lighter)] py-5">
          <div class="mb-4 font-medium">脚本安全</div>
          <div class="grid grid-cols-1 gap-x-5 md:grid-cols-2">
            <el-form-item label="脚本节点">
              <el-switch v-model="form.scriptNodeEnabled" active-text="允许执行" inactive-text="禁用" />
            </el-form-item>
            <el-form-item label="执行超时（秒）" prop="scriptTimeout">
              <el-input-number v-model="form.scriptTimeout" class="w-full" :min="1" :max="300" />
            </el-form-item>
            <el-form-item class="md:col-span-2" label="Runner 绝对路径白名单（每行一项）" prop="scriptRunnerWhitelistText">
              <el-input v-model="form.scriptRunnerWhitelistText" type="textarea" :rows="3" placeholder="C:\\runtime\\python.exe" />
            </el-form-item>
          </div>
        </section>

        <section class="border-b border-[var(--el-border-color-lighter)] py-5">
          <div class="mb-4 font-medium">HTTP 安全</div>
          <div class="grid grid-cols-1 gap-x-5 md:grid-cols-2">
            <el-form-item label="请求超时（秒）" prop="httpNodeTimeout">
              <el-input-number v-model="form.httpNodeTimeout" class="w-full" :min="1" :max="120" />
            </el-form-item>
            <el-form-item label="网络限制">
              <el-switch v-model="form.httpDenyPrivateNetwork" active-text="拒绝内网地址" inactive-text="允许内网地址" />
            </el-form-item>
            <el-form-item class="md:col-span-2" label="Host 白名单（每行一项）" prop="httpHostWhitelistText">
              <el-input v-model="form.httpHostWhitelistText" type="textarea" :rows="3" placeholder="api.example.com" />
            </el-form-item>
          </div>
        </section>

        <section class="border-b border-[var(--el-border-color-lighter)] py-5">
          <div class="mb-4 font-medium">超时策略</div>
          <div class="grid grid-cols-1 gap-x-5 md:grid-cols-2 xl:grid-cols-3">
            <el-form-item label="任务超时 Worker">
              <el-switch v-model="form.timeoutWorkerEnabled" active-text="启用" inactive-text="停用" />
            </el-form-item>
            <el-form-item label="催办最小间隔（分钟）" prop="remindIntervalMinutes">
              <el-input-number v-model="form.remindIntervalMinutes" class="w-full" :min="1" :max="10080" />
            </el-form-item>
            <el-form-item label="任务超时动作" prop="taskExpireAction">
              <el-select v-model="form.taskExpireAction" class="w-full">
                <el-option label="仅催办" value="remind" />
                <el-option label="自动同意" value="auto_approve" />
                <el-option label="自动驳回" value="auto_reject" />
              </el-select>
            </el-form-item>
          </div>
        </section>

        <section class="border-b border-[var(--el-border-color-lighter)] py-5">
          <div class="mb-4 font-medium">通知补偿</div>
          <div class="grid grid-cols-1 gap-x-5 md:grid-cols-2 xl:grid-cols-5">
            <el-form-item label="补偿任务">
              <el-switch v-model="form.notifyCompensationEnabled" active-text="启用" inactive-text="停用" />
            </el-form-item>
            <el-form-item label="兜底扫描周期（秒）" prop="notifyScanIntervalSeconds">
              <el-input-number v-model="form.notifyScanIntervalSeconds" class="w-full" :min="30" :max="3600" />
            </el-form-item>
            <el-form-item label="单批数量" prop="notifyBatchSize">
              <el-input-number v-model="form.notifyBatchSize" class="w-full" :min="1" :max="1000" />
            </el-form-item>
            <el-form-item label="最大尝试次数" prop="notifyMaxAttempts">
              <el-input-number v-model="form.notifyMaxAttempts" class="w-full" :min="1" :max="100" />
            </el-form-item>
            <el-form-item label="租约时长（秒）" prop="notifyLeaseSeconds">
              <el-input-number v-model="form.notifyLeaseSeconds" class="w-full" :min="5" :max="3600" />
            </el-form-item>
          </div>
        </section>

        <section class="pt-5">
          <div class="mb-4 font-medium">实例编号</div>
          <div class="grid grid-cols-1 gap-x-5 md:grid-cols-2 xl:grid-cols-4">
            <el-form-item label="编号前缀" prop="serialPrefix">
              <el-input v-model="form.serialPrefix" maxlength="32" />
            </el-form-item>
            <el-form-item label="日期格式" prop="serialDateFormat">
              <el-select v-model="form.serialDateFormat" class="w-full">
                <el-option label="年月日" value="yyyyMMdd" />
                <el-option label="年月" value="yyyyMM" />
                <el-option label="年" value="yyyy" />
              </el-select>
            </el-form-item>
            <el-form-item label="流水位数" prop="serialDigits">
              <el-input-number v-model="form.serialDigits" class="w-full" :min="3" :max="12" />
            </el-form-item>
            <el-form-item label="业务对象重复发起">
              <el-switch v-model="form.preventDuplicateBiz" active-text="阻止" inactive-text="允许" />
            </el-form-item>
          </div>
        </section>

        <div class="mt-6 flex justify-end">
          <el-button
            v-if="btnAuth.flowConfigUpdate"
            type="primary"
            :loading="saving"
            @click="save"
          >
            <svg-icon icon="lucide:save" class="mr-1 h-4 w-4" />
            保存配置
          </el-button>
        </div>
      </el-form>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useBtnAuth } from '@/utils/btnAuth'
import { getFlowConfig, updateFlowConfig } from '@/plugin/flow/api/config'
import { formatFlowTime } from '@/plugin/flow/utils/labels'
import {
  normalizeWhitelistText,
  validateHostWhitelist,
  validateRunnerWhitelist
} from '@/plugin/flow/utils/config-validation'

defineOptions({ name: 'FlowConfig' })

const btnAuth = useBtnAuth()
const formRef = ref()
const loading = ref(false)
const loaded = ref(false)
const saving = ref(false)
const error = ref('')
const original = ref({})
const form = reactive({
  version: 0,
  maxNodesPerGraph: 200,
  maxParallelBranches: 20,
  maxActiveWorksPerUser: 50,
  maxGrantsPerFlow: 100,
  scriptNodeEnabled: false,
  scriptRunnerWhitelistText: '',
  scriptTimeout: 10,
  httpNodeTimeout: 10,
  httpHostWhitelistText: '',
  httpDenyPrivateNetwork: true,
  remindIntervalMinutes: 240,
  taskExpireAction: 'remind',
  timeoutWorkerEnabled: true,
  notifyCompensationEnabled: true,
  notifyScanIntervalSeconds: 30,
  notifyBatchSize: 100,
  notifyMaxAttempts: 10,
  notifyLeaseSeconds: 60,
  serialPrefix: 'FLOW',
  serialDateFormat: 'yyyyMMdd',
  serialDigits: 5,
  preventDuplicateBiz: true
})

const numberRule = (min, max) => [{ type: 'number', required: true, min, max, message: `请输入 ${min} 到 ${max} 之间的数值`, trigger: 'change' }]
const runnerWhitelistRule = (_rule, value, callback) => {
  const message = validateRunnerWhitelist(value, form.scriptNodeEnabled)
  if (message) return callback(new Error(message))
  callback()
}
const hostWhitelistRule = (_rule, value, callback) => {
  const message = validateHostWhitelist(value)
  if (message) return callback(new Error(message))
  callback()
}
const rules = {
  maxNodesPerGraph: numberRule(2, 2000),
  maxParallelBranches: numberRule(2, 100),
  maxActiveWorksPerUser: numberRule(1, 10000),
  maxGrantsPerFlow: numberRule(1, 1000),
  scriptTimeout: numberRule(1, 300),
  httpNodeTimeout: numberRule(1, 120),
  remindIntervalMinutes: numberRule(1, 10080),
  notifyScanIntervalSeconds: numberRule(30, 3600),
  notifyBatchSize: numberRule(1, 1000),
  notifyMaxAttempts: numberRule(1, 100),
  notifyLeaseSeconds: numberRule(5, 3600),
  serialDigits: numberRule(3, 12),
  serialPrefix: [{ required: true, whitespace: true, message: '请输入编号前缀', trigger: 'blur' }],
  serialDateFormat: [{ required: true, message: '请选择日期格式', trigger: 'change' }],
  taskExpireAction: [{ required: true, message: '请选择任务超时动作', trigger: 'change' }],
  scriptRunnerWhitelistText: [{ validator: runnerWhitelistRule, trigger: 'blur' }],
  httpHostWhitelistText: [{ validator: hostWhitelistRule, trigger: 'blur' }]
}

const toList = (value) => {
  if (Array.isArray(value)) return value
  if (!value) return []
  try {
    const parsed = JSON.parse(value)
    return Array.isArray(parsed) ? parsed : []
  } catch (_) {
    return []
  }
}
const assignConfig = (value) => {
  Object.assign(form, value, {
    scriptRunnerWhitelistText: toList(value.scriptRunnerWhitelist).join('\n'),
    httpHostWhitelistText: toList(value.httpHostWhitelist).join('\n')
  })
  original.value = {
    scriptNodeEnabled: form.scriptNodeEnabled,
    httpDenyPrivateNetwork: form.httpDenyPrivateNetwork,
    taskExpireAction: form.taskExpireAction
  }
}

const load = async () => {
  loading.value = true
  error.value = ''
  try {
    const res = await getFlowConfig()
    if (res.code !== 0) {
      error.value = res.msg || '运行配置加载失败'
      return
    }
    assignConfig(res.data || {})
    loaded.value = true
  } catch (loadError) {
    error.value = loadError?.message || '运行配置加载失败'
  } finally {
    loading.value = false
  }
}

const requiresConfirmation = () => (
  (!original.value.scriptNodeEnabled && form.scriptNodeEnabled) ||
  (original.value.httpDenyPrivateNetwork && !form.httpDenyPrivateNetwork) ||
  (original.value.taskExpireAction !== form.taskExpireAction && form.taskExpireAction !== 'remind')
)

const save = async () => {
  if (saving.value) return
  try {
    await formRef.value?.validate()
    if (requiresConfirmation()) {
      await ElMessageBox.confirm(
        '当前修改会放宽自动执行或网络安全边界，请确认已完成运行环境评估。',
        '确认危险配置',
        { type: 'warning', confirmButtonText: '确认保存' }
      )
    }
  } catch (_) {
    return
  }
  saving.value = true
  try {
    const payload = {
      ...form,
      serialPrefix: form.serialPrefix.trim(),
      scriptRunnerWhitelist: normalizeWhitelistText(form.scriptRunnerWhitelistText),
      httpHostWhitelist: normalizeWhitelistText(form.httpHostWhitelistText)
    }
    delete payload.scriptRunnerWhitelistText
    delete payload.httpHostWhitelistText
    const res = await updateFlowConfig(payload)
    if (res.code !== 0) {
      if (`${res.msg || ''}`.includes('其他管理员')) await load()
      return
    }
    assignConfig(res.data || payload)
    ElMessage.success('运行配置已保存')
  } finally {
    saving.value = false
  }
}

load()
</script>
