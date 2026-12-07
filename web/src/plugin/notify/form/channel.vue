<template>
  <el-drawer
    v-model="visible"
    :title="isEdit ? '编辑通知通道' : '新建通知通道'"
    size="560px"
    destroy-on-close
  >
    <el-form ref="formRef" :model="form" :rules="rules" label-width="110px">
      <el-form-item label="通道编码" prop="code">
        <el-input
          v-model="form.code"
          placeholder="稳定标识，如 wecom_ops_group"
        />
      </el-form-item>
      <el-form-item label="通道名称" prop="name">
        <el-input v-model="form.name" placeholder="给运营看的名称" />
      </el-form-item>
      <el-form-item label="通道类型" prop="type">
        <el-select v-model="form.type" class="w-full" @change="onTypeChange">
          <el-option
            v-for="item in meta.channels"
            :key="item"
            :label="channelLabel(item)"
            :value="item"
          />
        </el-select>
      </el-form-item>

      <el-form-item
        v-if="providerOptions.length > 0"
        label="厂商"
        prop="provider"
      >
        <el-select v-model="form.provider" class="w-full">
          <el-option
            v-for="item in providerOptions"
            :key="item"
            :label="providerLabel(item)"
            :value="item"
          />
        </el-select>
      </el-form-item>

      <el-form-item v-if="form.type !== 'sms'" :label="endpointLabel">
        <el-input v-model="form.endpoint" :placeholder="endpointPlaceholder" />
      </el-form-item>

      <template v-if="form.type === 'webhook'">
        <el-form-item label="加签密钥">
          <el-input
            v-model="form.secret"
            type="password"
            show-password
            :placeholder="secretPlaceholder"
          />
          <div class="mt-1 text-xs text-muted-foreground">
            钉钉与飞书的加签密钥。企业微信不需要，留空即可。
          </div>
        </el-form-item>
      </template>

      <template v-if="form.type === 'sms'">
        <el-form-item label="AccessKeyID">
          <el-input
            v-model="form.accessKeyID"
            :placeholder="secretPlaceholder"
          />
        </el-form-item>
        <el-form-item label="AccessKeySecret">
          <el-input
            v-model="form.accessKeySecret"
            type="password"
            show-password
            :placeholder="secretPlaceholder"
          />
        </el-form-item>
        <el-form-item label="短信签名" prop="signName">
          <el-input
            v-model="form.signName"
            placeholder="已在厂商侧审核通过的签名"
          />
        </el-form-item>
        <el-form-item label="短信模板ID" prop="templateID">
          <el-input
            v-model="form.templateID"
            placeholder="厂商侧的模板 ID / Code"
          />
        </el-form-item>
        <el-form-item label="地域">
          <el-input
            v-model="form.region"
            :placeholder="
              form.provider === 'tencent' ? 'ap-guangzhou' : 'cn-hangzhou'
            "
          />
        </el-form-item>
        <el-form-item v-if="form.provider === 'tencent'" label="SDKAppID">
          <el-input v-model="form.sdkAppID" placeholder="腾讯云短信应用 ID" />
        </el-form-item>
      </template>

      <template v-if="form.type === 'email'">
        <el-form-item label="发件邮箱">
          <el-input
            v-model="form.accessKeyID"
            placeholder="留空则使用系统邮件配置"
          />
        </el-form-item>
        <el-form-item label="邮箱密钥">
          <el-input
            v-model="form.accessKeySecret"
            type="password"
            show-password
            :placeholder="secretPlaceholder"
          />
        </el-form-item>
        <el-form-item label="发件昵称">
          <el-input
            v-model="form.signName"
            placeholder="留空则使用系统邮件配置"
          />
        </el-form-item>
      </template>

      <el-form-item label="每分钟上限">
        <el-input-number v-model="form.rateLimitPerMin" :min="0" />
        <span class="ml-2 text-xs text-muted-foreground">0 表示不限制</span>
      </el-form-item>
      <el-form-item label="设为默认">
        <el-switch v-model="form.isDefault" />
        <span class="ml-2 text-xs text-muted-foreground">
          同类型只会有一个默认通道，未指定通道的消息走它
        </span>
      </el-form-item>
      <el-form-item label="启用">
        <el-switch v-model="form.enabled" />
      </el-form-item>
      <el-form-item label="备注">
        <el-input
          v-model="form.remark"
          placeholder="这个通道发给谁、用在什么场景"
        />
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" :loading="saving" @click="onSubmit"
        >保存</el-button
      >
    </template>
  </el-drawer>
</template>

<script setup>
  import { computed, ref, watch } from 'vue'
  import { ElMessage } from 'element-plus'
  import { createChannel, updateChannel } from '@/plugin/notify/api/channel'
  import { channelLabel, providerLabel } from '@/plugin/notify/utils/labels'

  defineOptions({ name: 'NotifyChannelForm' })

  const props = defineProps({
    record: {
      type: Object,
      default: null
    },
    meta: {
      type: Object,
      default: () => ({ channels: [], webhookProviders: [], smsProviders: [] })
    }
  })
  const emit = defineEmits(['saved'])

  const visible = defineModel({ type: Boolean, default: false })

  const formRef = ref(null)
  const saving = ref(false)

  const emptyForm = () => ({
    ID: 0,
    code: '',
    name: '',
    type: 'webhook',
    provider: 'dingtalk',
    endpoint: '',
    secret: '',
    accessKeyID: '',
    accessKeySecret: '',
    signName: '',
    templateID: '',
    region: '',
    sdkAppID: '',
    enabled: true,
    rateLimitPerMin: 0,
    isDefault: false,
    remark: ''
  })

  const form = ref(emptyForm())

  const isEdit = computed(() => form.value.ID > 0)

  // 编辑时密钥是脱敏回显的，留空表示保持原值，避免把星号写回数据库
  const secretPlaceholder = computed(() =>
    isEdit.value ? '留空表示不修改' : '请填写'
  )

  const providerOptions = computed(() => {
    if (form.value.type === 'webhook') return props.meta.webhookProviders || []
    if (form.value.type === 'sms') return props.meta.smsProviders || []
    return []
  })

  const endpointLabel = computed(() =>
    form.value.type === 'email' ? '邮件服务器' : '地址'
  )

  const endpointPlaceholder = computed(() => {
    switch (form.value.type) {
      case 'webhook':
        return '完整 webhook 地址，需在运行配置的出网白名单内'
      case 'email':
        return '形如 smtp.example.com:465，留空则使用系统邮件配置'
      default:
        return '留空即可'
    }
  })

  const rules = computed(() => {
    const base = {
      code: [{ required: true, message: '请填写通道编码', trigger: 'blur' }],
      name: [{ required: true, message: '请填写通道名称', trigger: 'blur' }],
      type: [{ required: true, message: '请选择通道类型', trigger: 'change' }]
    }
    if (form.value.type === 'sms') {
      base.provider = [
        { required: true, message: '请选择短信厂商', trigger: 'change' }
      ]
      base.signName = [
        { required: true, message: '请填写短信签名', trigger: 'blur' }
      ]
      base.templateID = [
        { required: true, message: '请填写短信模板ID', trigger: 'blur' }
      ]
    }
    return base
  })

  const onTypeChange = () => {
    const options = providerOptions.value
    form.value.provider = options.length > 0 ? options[0] : ''
  }

  watch(visible, (opened) => {
    if (!opened) return
    if (props.record) {
      // 密钥字段不回填：接口只返回脱敏值，留空提交表示保持原值
      form.value = {
        ...emptyForm(),
        ...props.record,
        secret: '',
        accessKeyID: props.record.type === 'email' ? '' : '',
        accessKeySecret: ''
      }
      return
    }
    form.value = emptyForm()
  })

  const onSubmit = async () => {
    await formRef.value.validate()
    saving.value = true
    try {
      const res = isEdit.value
        ? await updateChannel(form.value)
        : await createChannel(form.value)
      if (res.code === 0) {
        ElMessage.success('保存成功')
        visible.value = false
        emit('saved')
      }
    } finally {
      saving.value = false
    }
  }
</script>
