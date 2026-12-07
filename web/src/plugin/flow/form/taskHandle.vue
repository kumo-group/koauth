<template>
  <el-drawer v-model="visible" :title="title" size="min(680px, 100%)" destroy-on-close>
    <el-skeleton v-if="loading" :rows="7" animated />
    <el-form v-else label-position="top">
      <template v-if="mode === 'complete'">
        <el-form-item label="办理结果">
          <el-radio-group v-model="completeForm.action">
            <el-radio-button value="approve">同意</el-radio-button>
            <el-radio-button value="reject">驳回</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <RuntimeFields
          v-if="completeForm.action === 'approve'"
          ref="fieldsRef"
          v-model="completeForm.attr"
          :runtime-form="runtimeForm"
        />
        <el-form-item label="办理意见">
          <el-input v-model="completeForm.comment" type="textarea" :rows="3" maxlength="1000" show-word-limit />
        </el-form-item>
      </template>

      <template v-else-if="mode === 'transfer'">
        <el-form-item label="转办给" required>
          <el-select v-model="transferForm.assigneeID" class="w-full" filterable>
            <el-option v-for="user in users" :key="user.ID" :label="user.nickName || user.userName" :value="user.ID" />
          </el-select>
        </el-form-item>
        <el-form-item label="说明">
          <el-input v-model="transferForm.comment" type="textarea" :rows="3" maxlength="1000" />
        </el-form-item>
      </template>

      <template v-else-if="mode === 'addSign'">
        <el-form-item label="加签位置">
          <el-radio-group v-model="addSignForm.position">
            <el-radio-button value="before">前加签</el-radio-button>
            <el-radio-button value="after">后加签</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="加签人员" required>
          <el-select v-model="addSignForm.assigneeIDs" class="w-full" multiple filterable>
            <el-option v-for="user in users" :key="user.ID" :label="user.nickName || user.userName" :value="user.ID" />
          </el-select>
        </el-form-item>
        <el-form-item label="说明">
          <el-input v-model="addSignForm.comment" type="textarea" :rows="3" maxlength="1000" />
        </el-form-item>
      </template>

      <el-form-item v-else label="留言" required>
        <el-input v-model="ccComment" type="textarea" :rows="4" maxlength="1000" show-word-limit />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="submit">确认</el-button>
    </template>
  </el-drawer>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { getUserList } from '@/api/user'
import { getWorkDetail } from '@/plugin/flow/api/work'
import { addSignTask, commentCc, completeTask, transferTask } from '@/plugin/flow/api/task'
import { operationKey } from '@/plugin/flow/utils/labels'
import RuntimeFields from './runtimeFields.vue'

const emit = defineEmits(['saved'])
const visible = ref(false)
const loading = ref(false)
const submitting = ref(false)
const mode = ref('complete')
const task = ref()
const runtimeForm = ref({})
const users = ref([])
const fieldsRef = ref()
const ccComment = ref('')
const completeForm = reactive({ action: 'approve', comment: '', attr: {} })
const transferForm = reactive({ assigneeID: undefined, comment: '' })
const addSignForm = reactive({ assigneeIDs: [], position: 'before', comment: '' })
const title = computed(() => ({ complete: '办理任务', transfer: '转办任务', addSign: '任务加签', commentCc: '抄送留言' }[mode.value]))

const loadUsers = async () => {
  if (users.value.length) return
  const res = await getUserList({ page: 1, pageSize: 100 })
  if (res.code === 0) users.value = res.data?.list || []
}

const open = async (item, action = 'complete') => {
  task.value = item?.task || item
  mode.value = action
  runtimeForm.value = {}
  ccComment.value = ''
  Object.assign(completeForm, { action: 'approve', comment: '', attr: {} })
  Object.assign(transferForm, { assigneeID: undefined, comment: '' })
  Object.assign(addSignForm, { assigneeIDs: [], position: 'before', comment: '' })
  visible.value = true
  loading.value = true
  try {
    if (action === 'transfer' || action === 'addSign') await loadUsers()
    if (action === 'complete' && task.value?.workUUID) {
      const res = await getWorkDetail({ workUUID: task.value.workUUID })
      if (res.code === 0) {
        // 办理表单从空白开始：不回填历史步骤的表单内容，
        // 只把本节点实际填写的数据作为本次提交内容。
        runtimeForm.value = res.data?.runtimeForms?.[task.value.stepID] || {}
        completeForm.attr = {}
      }
    }
  } finally {
    loading.value = false
  }
}

const submit = async () => {
  if (submitting.value) return
  if (!task.value?.ID) return
  let request
  if (mode.value === 'complete') {
    const fieldError = completeForm.action === 'approve' ? await fieldsRef.value?.validate?.() : ''
    if (fieldError) {
      ElMessage.warning(fieldError)
      return
    }
    request = completeTask({ taskID: task.value.ID, ...completeForm })
  } else if (mode.value === 'transfer') {
    if (!transferForm.assigneeID) {
      ElMessage.warning('请选择转办人')
      return
    }
    request = transferTask({ taskID: task.value.ID, ...transferForm, operationKey: operationKey('flow-transfer') })
  } else if (mode.value === 'addSign') {
    if (!addSignForm.assigneeIDs.length) {
      ElMessage.warning('请选择加签人员')
      return
    }
    request = addSignTask({ taskID: task.value.ID, ...addSignForm, operationKey: operationKey('flow-add-sign') })
  } else {
    if (!ccComment.value.trim()) {
      ElMessage.warning('请输入留言')
      return
    }
    request = commentCc({ taskID: task.value.ID, comment: ccComment.value.trim() })
  }
  submitting.value = true
  try {
    const res = await request
    if (res.code !== 0) return
    ElMessage.success('操作成功')
    visible.value = false
    emit('saved')
  } finally {
    submitting.value = false
  }
}

defineExpose({ open })
</script>
