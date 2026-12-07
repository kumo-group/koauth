<template>
  <div>
    <div class="kma-table-box">
      <el-form
        ref="formRef"
        :model="form"
        label-width="180px"
        class="max-w-3xl"
      >
        <el-divider content-position="left">投递</el-divider>
        <el-form-item label="单条消息接收人上限">
          <el-input-number
            v-model="form.maxReceiversPerMessage"
            :min="1"
            :max="10000"
          />
        </el-form-item>
        <el-form-item label="最大重试次数">
          <el-input-number v-model="form.maxAttempts" :min="1" :max="20" />
        </el-form-item>
        <el-form-item label="租约时长(秒)">
          <el-input-number v-model="form.leaseSeconds" :min="10" :max="3600" />
          <span class="ml-2 text-xs text-muted-foreground">
            Worker 中断后，超过该时长的任务会被回收重投
          </span>
        </el-form-item>
        <el-form-item label="单次投递超时(秒)">
          <el-input-number v-model="form.deliveryTimeout" :min="1" :max="300" />
        </el-form-item>
        <el-form-item label="投递 Worker">
          <el-switch
            v-model="form.deliveryWorkerEnabled"
            active-text="启用"
            inactive-text="停用"
          />
        </el-form-item>
        <el-form-item label="投递并发数">
          <el-input-number
            v-model="form.workerConcurrency"
            :min="1"
            :max="64"
          />
          <span class="ml-2 text-xs text-muted-foreground">保存后立即生效</span>
        </el-form-item>

        <el-divider content-position="left">站内信与抑制</el-divider>
        <el-form-item label="站内信保留天数">
          <el-input-number
            v-model="form.inboxRetentionDays"
            :min="1"
            :max="3650"
          />
        </el-form-item>
        <el-form-item label="抑制窗口(分钟)">
          <el-input-number
            v-model="form.suppressWindowMinutes"
            :min="1"
            :max="1440"
          />
          <span class="ml-2 text-xs text-muted-foreground">
            同模板对同一接收人在窗口内只外发一次；站内信不受抑制
          </span>
        </el-form-item>

        <el-divider content-position="left">默认免打扰</el-divider>
        <el-form-item label="默认免打扰时段">
          <el-time-picker
            v-model="quietRange"
            is-range
            format="HH:mm"
            value-format="HH:mm"
            range-separator="至"
            start-placeholder="开始"
            end-placeholder="结束"
          />
          <span class="ml-2 text-xs text-muted-foreground"
            >用户未单独设置时的兜底</span
          >
        </el-form-item>
        <el-form-item label="默认时区">
          <el-input
            v-model="form.defaultTimezone"
            class="w-60"
            placeholder="Asia/Shanghai"
          />
        </el-form-item>

        <el-divider content-position="left">出网安全</el-divider>
        <el-form-item label="Webhook 出网白名单">
          <el-input
            v-model="form.webhookHostWhitelist"
            type="textarea"
            :rows="3"
            placeholder="逗号分隔，支持通配符，如 oapi.dingtalk.com,*.feishu.cn,qyapi.weixin.qq.com"
          />
          <div class="mt-1 text-xs text-muted-foreground">
            留空表示禁止一切出网请求，Webhook 与短信都会被拒绝。
          </div>
        </el-form-item>
        <el-form-item label="拒绝内网地址">
          <el-switch v-model="form.webhookDenyPrivateNetwork" />
          <span class="ml-2 text-xs text-muted-foreground">
            关闭后 Webhook 可访问内网与云元数据地址，存在 SSRF
            风险，除非确有需要否则保持开启
          </span>
        </el-form-item>

        <el-form-item>
          <el-button type="primary" :loading="saving" @click="onSubmit"
            >保存</el-button
          >
          <el-button @click="load">重置</el-button>
        </el-form-item>
      </el-form>
    </div>
  </div>
</template>

<script setup>
  import { computed, onMounted, ref } from 'vue'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import {
    getNotifyConfig,
    updateNotifyConfig
  } from '@/plugin/notify/api/config'

  defineOptions({ name: 'NotifyConfig' })

  const saving = ref(false)
  const form = ref({
    maxReceiversPerMessage: 500,
    maxAttempts: 5,
    leaseSeconds: 120,
    deliveryTimeout: 30,
    workerConcurrency: 4,
    deliveryWorkerEnabled: true,
    inboxRetentionDays: 90,
    suppressWindowMinutes: 5,
    defaultQuietStart: '',
    defaultQuietEnd: '',
    defaultTimezone: 'Asia/Shanghai',
    webhookHostWhitelist: '',
    webhookDenyPrivateNetwork: true
  })

  const quietRange = computed({
    get: () => {
      if (!form.value.defaultQuietStart && !form.value.defaultQuietEnd)
        return null
      return [form.value.defaultQuietStart, form.value.defaultQuietEnd]
    },
    set: (value) => {
      form.value.defaultQuietStart = value?.[0] || ''
      form.value.defaultQuietEnd = value?.[1] || ''
    }
  })

  const load = async () => {
    const res = await getNotifyConfig()
    if (res.code === 0) {
      form.value = { ...form.value, ...res.data }
    }
  }

  const onSubmit = async () => {
    if (!form.value.webhookDenyPrivateNetwork) {
      await ElMessageBox.confirm(
        '关闭内网地址拦截后，任何有通道配置权限的人都能让服务端向内网发请求，存在 SSRF 风险。确定关闭吗？',
        '安全确认',
        { type: 'warning' }
      )
    }
    saving.value = true
    try {
      const res = await updateNotifyConfig(form.value)
      if (res.code === 0) {
        ElMessage.success('保存成功')
        await load()
      }
    } finally {
      saving.value = false
    }
  }

  onMounted(load)
</script>
