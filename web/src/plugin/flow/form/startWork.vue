<template>
  <el-drawer v-model="visible" :title="flow?.name || '发起流程'" size="min(640px, 100%)" destroy-on-close>
    <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
      <div class="grid grid-cols-2 gap-x-4 max-md:grid-cols-1">
        <el-form-item label="实例标题" prop="title">
          <el-input v-model="form.title" maxlength="255" />
        </el-form-item>
        <el-form-item label="紧急程度">
          <el-select v-model="form.urgency" class="w-full">
            <el-option label="普通" value="normal" />
            <el-option label="紧急" value="high" />
            <el-option label="特急" value="urgent" />
          </el-select>
        </el-form-item>
        <el-form-item label="业务类型">
          <el-input v-model="form.bizType" maxlength="100" />
        </el-form-item>
        <el-form-item label="业务编号">
          <el-input v-model="form.bizID" maxlength="191" />
        </el-form-item>
      </div>
      <div class="mb-3 border-b border-[var(--el-border-color-light)] pb-2 text-sm font-medium">
        申请信息
      </div>
      <RuntimeFields ref="fieldsRef" v-model="form.attr" :runtime-form="flow?.startForm" />
      <template v-if="flow?.operatorNodes?.length">
        <div class="mb-3 mt-5 border-b border-[var(--el-border-color-light)] pb-2 text-sm font-medium">
          办理人
        </div>
        <el-form-item
          v-for="node in flow.operatorNodes"
          :key="node.nodeID"
          :label="node.title"
          :required="node.required"
        >
          <AssigneePicker
            v-model="operatorScopes[node.nodeID]"
            user-only
            :user-placeholder="`选择${node.title}办理人`"
          />
        </el-form-item>
      </template>
    </el-form>
    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="submit">发起</el-button>
    </template>
  </el-drawer>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { startWork } from '@/plugin/flow/api/work'
import { operationKey } from '@/plugin/flow/utils/labels'
import RuntimeFields from './runtimeFields.vue'
import AssigneePicker from '../view/components/assigneePicker.vue'

const emit = defineEmits(['started'])
const visible = ref(false)
const submitting = ref(false)
const flow = ref()
const formRef = ref()
const fieldsRef = ref()
const form = reactive({ title: '', urgency: 'normal', bizType: '', bizID: '', attr: {} })
const operatorScopes = reactive({})
const rules = { title: [{ required: true, message: '请输入实例标题', trigger: 'blur' }] }

const resetOperatorScopes = (nodes = []) => {
  Object.keys(operatorScopes).forEach((nodeID) => delete operatorScopes[nodeID])
  nodes.forEach((node) => {
    operatorScopes[node.nodeID] = { type: 'user', ids: [] }
  })
}

const buildNodeOperators = () => Object.fromEntries(
  Object.entries(operatorScopes)
    .map(([nodeID, scope]) => [nodeID, [...new Set(scope?.ids || [])].filter((id) => Number(id) > 0)])
    .filter(([, ids]) => ids.length > 0)
)

const validateNodeOperators = () => {
  const missing = (flow.value?.operatorNodes || []).find((node) => (
    node.required && !(operatorScopes[node.nodeID]?.ids || []).length
  ))
  if (!missing) return true
  ElMessage.warning(`请选择${missing.title}办理人`)
  return false
}

const open = (item) => {
  flow.value = item
  Object.assign(form, {
    title: item?.name || '', urgency: 'normal', bizType: '', bizID: '', attr: {}
  })
  resetOperatorScopes(item?.operatorNodes)
  visible.value = true
}

const submit = async () => {
  if (submitting.value) return
  try {
    await formRef.value?.validate()
  } catch (_) {
    return
  }
  const fieldError = await fieldsRef.value?.validate?.()
  if (fieldError) {
    ElMessage.warning(fieldError)
    return
  }
  if (!validateNodeOperators()) return
  if (Boolean(form.bizType) !== Boolean(form.bizID)) {
    ElMessage.warning('业务类型和业务编号需要同时填写')
    return
  }
  submitting.value = true
  try {
    const res = await startWork({
      flowUUID: flow.value.uuid,
      versionID: flow.value.versionID,
      title: form.title,
      urgency: form.urgency,
      bizType: form.bizType,
      bizID: form.bizID,
      attr: form.attr,
      nodeOperators: buildNodeOperators(),
      operationKey: operationKey('flow-start')
    })
    if (res.code !== 0) return
    ElMessage.success('流程已发起')
    visible.value = false
    emit('started', res.data)
  } finally {
    submitting.value = false
  }
}

defineExpose({ open })
</script>
