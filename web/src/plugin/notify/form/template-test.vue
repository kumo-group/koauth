<template>
  <el-dialog
    v-model="visible"
    title="测试消息模板"
    width="min(560px, calc(100vw - 32px))"
    destroy-on-close
  >
    <el-form
      ref="formRef"
      v-loading="loading"
      :model="form"
      label-width="120px"
    >
      <el-form-item label="模板">
        <span class="break-all font-medium">{{ definition.name }}</span>
      </el-form-item>

      <template v-if="!loading && !definition.channels.length">
        <el-alert
          title="当前模板没有已配置且启用的通道，暂时无法测试"
          type="warning"
          show-icon
          :closable="false"
        />
        <div class="mt-4 flex justify-end">
          <el-button type="primary" plain @click="goToChannelConfig">
            <svg-icon icon="lucide:settings" class="mr-1 h-4 w-4" />
            去配置通道
          </el-button>
        </div>
      </template>

      <el-form-item
        v-if="definition.channels.length"
        label="发送通道"
        prop="channelCode"
        :rules="[
          { required: true, message: '请选择发送通道', trigger: 'change' }
        ]"
      >
        <el-select
          v-model="form.channelCode"
          class="w-full"
          placeholder="请选择发送通道"
          @change="onChannelChange"
        >
          <el-option
            v-for="item in definition.channels"
            :key="item.code"
            :label="channelOptionLabel(item)"
            :value="item.code"
          />
        </el-select>
      </el-form-item>

      <el-form-item v-if="selectedChannelType === 'inapp'" label="接收人">
        <span>当前登录用户</span>
      </el-form-item>
      <el-form-item
        v-else-if="selectedChannelType === 'webhook'"
        label="发送地址"
      >
        <span class="break-all text-muted-foreground">
          使用「{{ selectedChannel?.name }}」配置的 Webhook 地址
        </span>
      </el-form-item>
      <el-form-item
        v-else-if="['email', 'sms'].includes(selectedChannelType)"
        :label="receiverLabel"
        prop="receiver"
        :rules="receiverRules"
      >
        <el-input
          v-model="form.receiver"
          clearable
          :placeholder="receiverPlaceholder"
        />
      </el-form-item>

      <el-form-item
        v-for="item in definition.channels.length ? definition.vars : []"
        :key="item.name"
        :label="item.label || item.name"
        :prop="`vars.${item.name}`"
        :rules="fieldRules(item)"
      >
        <el-switch
          v-if="isBooleanType(item.type)"
          v-model="form.vars[item.name]"
        />
        <el-input-number
          v-else-if="isNumberType(item.type)"
          v-model="form.vars[item.name]"
          class="!w-full"
          controls-position="right"
        />
        <el-input
          v-else
          v-model="form.vars[item.name]"
          clearable
          :placeholder="item.example ? `例如：${item.example}` : '请输入参数值'"
        />
      </el-form-item>

      <el-form-item
        v-if="definition.channels.length && !definition.vars.length"
        label="模板参数"
      >
        <span class="text-muted-foreground">无需填写</span>
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button
        type="primary"
        :loading="sending"
        :disabled="loading || !form.channelCode || !definition.channels.length"
        @click="onSubmit"
      >
        发送测试
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup>
  import { computed, ref, watch } from 'vue'
  import { ElMessage } from 'element-plus'
  import { useRouter } from 'vue-router'
  import {
    getTemplateTestForm,
    testTemplate
  } from '@/plugin/notify/api/template'
  import {
    channelLabel,
    providerLabel
  } from '@/plugin/notify/utils/labels'

  defineOptions({ name: 'NotifyTemplateTestForm' })

  const props = defineProps({
    record: {
      type: Object,
      default: null
    }
  })

  const visible = defineModel({ type: Boolean, default: false })
  const router = useRouter()

  const formRef = ref(null)
  const loading = ref(false)
  const sending = ref(false)
  const definition = ref({
    ID: 0,
    name: '',
    channelCode: '',
    channel: '',
    channels: [],
    vars: []
  })
  const form = ref({
    channelCode: '',
    receiver: '',
    vars: {}
  })

  const BOOLEAN_TYPES = ['bool', 'boolean']
  const NUMBER_TYPES = ['int', 'integer', 'number', 'float', 'float64']

  const isBooleanType = (type) => BOOLEAN_TYPES.includes(type)
  const isNumberType = (type) => NUMBER_TYPES.includes(type)

  const selectedChannel = computed(() =>
    definition.value.channels.find(
      (item) => item.code === form.value.channelCode
    )
  )
  const selectedChannelType = computed(
    () => selectedChannel.value?.type || definition.value.channel || ''
  )

  const receiverLabel = computed(() => {
    switch (selectedChannelType.value) {
      case 'email':
        return '收件邮箱'
      case 'sms':
        return '接收手机号'
      default:
        return 'Webhook 地址'
    }
  })

  const receiverPlaceholder = computed(() => {
    switch (selectedChannelType.value) {
      case 'email':
        return '请输入收件邮箱'
      case 'sms':
        return '请输入接收手机号'
      default:
        return ''
    }
  })

  const receiverRules = computed(() => {
    if (!['email', 'sms'].includes(selectedChannelType.value)) return []
    return [
      {
        required: true,
        message: `请填写${receiverLabel.value}`,
        trigger: 'blur'
      }
    ]
  })

  const fieldRules = (field) => {
    if (!field.required) return []
    return [
      {
        required: true,
        message: `请填写${field.label || field.name}`,
        trigger: isBooleanType(field.type) ? 'change' : 'blur'
      }
    ]
  }

  const defaultFieldValue = (field) => {
    if (isBooleanType(field.type)) {
      return String(field.example).toLowerCase() === 'true'
    }
    if (isNumberType(field.type)) {
      const value = Number(field.example)
      return Number.isFinite(value) ? value : undefined
    }
    return field.example || ''
  }

  const applyDefinition = (data, previousVars = {}) => {
    const channels = Array.isArray(data.channels)
      ? data.channels.filter(
          (item) =>
            item &&
            typeof item === 'object' &&
            item.code &&
            item.name &&
            item.type
        )
      : []
    const selected = channels.find((item) => item.code === data.channelCode)
    definition.value = {
      ID: data.ID,
      name: data.name,
      channelCode: selected?.code || '',
      channel: selected?.type || '',
      channels,
      vars: data.vars || []
    }
    const vars = {}
    definition.value.vars.forEach((field) => {
      vars[field.name] = Object.prototype.hasOwnProperty.call(
        previousVars,
        field.name
      )
        ? previousVars[field.name]
        : defaultFieldValue(field)
    })
    form.value.channelCode = definition.value.channelCode
    form.value.vars = vars
  }

  const loadDefinition = async (channelCode = '') => {
    if (!props.record?.ID) return
    loading.value = true
    try {
      const res = await getTemplateTestForm({
        ID: props.record.ID,
        channelCode
      })
      if (res.code === 0) {
        applyDefinition(res.data, form.value.vars)
      }
    } finally {
      loading.value = false
    }
  }

  const onChannelChange = async (channelCode) => {
    form.value.receiver = ''
    await loadDefinition(channelCode)
    formRef.value?.clearValidate()
  }

  const channelOptionLabel = (item) => {
    const details = [channelLabel(item.type)]
    if (item.provider) details.push(providerLabel(item.provider))
    return `${item.name}（${details.join(' / ')}）`
  }

  const goToChannelConfig = async () => {
    visible.value = false
    await router.push({ name: 'notifyChannel' })
  }

  const onSubmit = async () => {
    await formRef.value.validate()
    sending.value = true
    try {
      const res = await testTemplate({
        ID: definition.value.ID,
        channelCode: form.value.channelCode,
        receiver: form.value.receiver,
        vars: form.value.vars
      })
      if (res.code === 0) {
        ElMessage.success('测试消息已提交')
        visible.value = false
      }
    } finally {
      sending.value = false
    }
  }

  watch(visible, async (opened) => {
    if (!opened) return
    definition.value = {
      ID: props.record?.ID || 0,
      name: props.record?.name || '',
      channelCode: '',
      channel: '',
      channels: [],
      vars: []
    }
    form.value = { channelCode: '', receiver: '', vars: {} }
    await loadDefinition()
  })
</script>
