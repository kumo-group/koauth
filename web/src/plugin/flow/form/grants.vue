<template>
  <el-drawer v-model="visible" title="对象授权" size="min(720px, 100%)" destroy-on-close>
    <el-skeleton v-if="loading" :rows="6" animated />
    <template v-else>
      <div class="mb-3 flex items-center gap-2">
        <el-select v-model="selectedAuthority" class="flex-1" filterable clearable placeholder="选择角色">
          <el-option
            v-for="authority in availableAuthorities"
            :key="authority.id"
            :label="`${authority.name} (#${authority.id})`"
            :value="authority.id"
          />
        </el-select>
        <el-button :disabled="!selectedAuthority" @click="addGrant">
          <svg-icon icon="lucide:plus" class="mr-1 h-4 w-4" />
          添加角色
        </el-button>
      </div>
      <el-table :data="grants" row-key="authorityID">
        <el-table-column label="角色" min-width="180">
          <template #default="{ row }">{{ authorityName(row.authorityID) }}</template>
        </el-table-column>
        <el-table-column label="发起" width="90" align="center">
          <template #default="{ row }"><el-checkbox v-model="row.canStart" /></template>
        </el-table-column>
        <el-table-column label="查看" width="90" align="center">
          <template #default="{ row }"><el-checkbox v-model="row.canView" :disabled="row.canEdit || row.canManage" /></template>
        </el-table-column>
        <el-table-column label="编辑" width="90" align="center">
          <template #default="{ row }"><el-checkbox v-model="row.canEdit" :disabled="row.canManage" @change="normalize(row)" /></template>
        </el-table-column>
        <el-table-column label="管理" width="90" align="center">
          <template #default="{ row }"><el-checkbox v-model="row.canManage" @change="normalize(row)" /></template>
        </el-table-column>
        <el-table-column label="操作" width="72" align="center">
          <template #default="{ $index }">
            <el-button text type="danger" title="移除角色" @click="grants.splice($index, 1)">
              <svg-icon icon="lucide:trash-2" class="h-4 w-4" />
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </template>
    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" :loading="saving" @click="save">保存授权</el-button>
    </template>
  </el-drawer>
</template>

<script setup>
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { getAuthorityList } from '@/api/authority'
import { getGrants, setGrants } from '@/plugin/flow/api/grant'

const emit = defineEmits(['saved'])
const visible = ref(false)
const loading = ref(false)
const saving = ref(false)
const flowUUID = ref('')
const grants = ref([])
const authorities = ref([])
const selectedAuthority = ref()

const flatten = (items, target = []) => {
  for (const item of items || []) {
    const id = Number(item.authorityId || item.ID || item.id)
    if (id) target.push({ id, name: item.authorityName || item.name || `角色 #${id}` })
    flatten(item.children, target)
  }
  return target
}

const authorityName = (id) => authorities.value.find((item) => item.id === Number(id))?.name || `角色 #${id}`
const availableAuthorities = computed(() => authorities.value.filter(
  (item) => !grants.value.some((grant) => Number(grant.authorityID) === item.id)
))

const normalize = (grant) => {
  if (grant.canManage) {
    grant.canStart = true
    grant.canView = true
    grant.canEdit = true
  } else if (grant.canEdit) {
    grant.canView = true
  }
}

const addGrant = () => {
  const id = Number(selectedAuthority.value)
  if (!id) return
  grants.value.push({ authorityID: id, canStart: false, canView: true, canEdit: false, canManage: false })
  selectedAuthority.value = undefined
}

const open = async (flow) => {
  flowUUID.value = flow.uuid
  visible.value = true
  loading.value = true
  try {
    const [roleRes, grantRes] = await Promise.all([
      getAuthorityList({}),
      getGrants({ flowUUID: flow.uuid })
    ])
    if (roleRes.code === 0) authorities.value = flatten(roleRes.data)
    if (grantRes.code === 0) grants.value = (grantRes.data || []).map((item) => ({ ...item }))
  } finally {
    loading.value = false
  }
}

const save = async () => {
  if (saving.value) return
  saving.value = true
  try {
    grants.value.forEach(normalize)
    const res = await setGrants({ flowUUID: flowUUID.value, grants: grants.value })
    if (res.code !== 0) return
    ElMessage.success('授权已保存')
    visible.value = false
    emit('saved')
  } finally {
    saving.value = false
  }
}

defineExpose({ open })
</script>
