<template>
  <el-drawer v-model="visible" :title="form.ID ? '编辑委托' : '新增委托'" size="min(560px, 100%)" destroy-on-close>
    <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
      <el-form-item label="受托人" prop="delegateUserID">
        <el-select v-model="form.delegateUserID" class="w-full" filterable>
          <el-option v-for="user in users" :key="user.ID" :label="user.nickName || user.userName" :value="user.ID" />
        </el-select>
      </el-form-item>
      <el-form-item label="适用流程">
        <el-select v-model="form.flowUUID" class="w-full" clearable filterable placeholder="全部流程">
          <el-option v-for="flow in flows" :key="flow.uuid" :label="flow.name" :value="flow.uuid" />
        </el-select>
      </el-form-item>
      <el-form-item label="生效时间" prop="timeRange">
        <el-date-picker
          v-model="form.timeRange"
          class="w-full"
          type="datetimerange"
          value-format="YYYY-MM-DDTHH:mm:ssZ"
          range-separator="至"
          start-placeholder="开始时间"
          end-placeholder="结束时间"
        />
      </el-form-item>
      <el-form-item label="状态">
        <el-switch v-model="form.enabled" active-text="启用" inactive-text="停用" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" :loading="saving" @click="save">保存</el-button>
    </template>
  </el-drawer>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { getUserList } from '@/api/user'
import { createDelegation, updateDelegation } from '@/plugin/flow/api/delegation'

defineProps({ flows: { type: Array, default: () => [] } })
const emit = defineEmits(['saved'])
const visible = ref(false)
const saving = ref(false)
const formRef = ref()
const users = ref([])
const form = reactive({ ID: 0, delegateUserID: undefined, flowUUID: '', timeRange: [], enabled: true })
const rules = {
  delegateUserID: [{ required: true, message: '请选择受托人', trigger: 'change' }],
  timeRange: [{ type: 'array', required: true, len: 2, message: '请选择完整生效时间', trigger: 'change' }]
}

const loadUsers = async () => {
  if (users.value.length) return
  const res = await getUserList({ page: 1, pageSize: 100 })
  if (res.code === 0) users.value = res.data?.list || []
}

const open = async (item) => {
  await loadUsers()
  Object.assign(form, {
    ID: item?.ID || 0,
    delegateUserID: item?.delegateUserID,
    flowUUID: item?.flowUUID || '',
    timeRange: item ? [item.startAt, item.endAt] : [],
    enabled: item?.enabled ?? true
  })
  visible.value = true
}

const save = async () => {
  if (saving.value) return
  try {
    await formRef.value?.validate()
  } catch (_) {
    return
  }
  saving.value = true
  try {
    const payload = {
      ID: form.ID,
      delegateUserID: form.delegateUserID,
      flowUUID: form.flowUUID || null,
      startAt: form.timeRange[0],
      endAt: form.timeRange[1],
      enabled: form.enabled
    }
    const res = form.ID ? await updateDelegation(payload) : await createDelegation(payload)
    if (res.code !== 0) return
    ElMessage.success('委托规则已保存')
    visible.value = false
    emit('saved')
  } finally {
    saving.value = false
  }
}

defineExpose({ open })
</script>
