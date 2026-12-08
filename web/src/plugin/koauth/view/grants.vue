<script setup>
import { ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listApps } from '@/plugin/koauth/api/admin-app'
import { listGrants, revokeGrant, setGrant } from '@/plugin/koauth/api/admin-grant'
import { listUsers } from '@/plugin/koauth/api/admin-user'

const userKeyword = ref('')
const users = ref([])
const userId = ref('')
const appKeyword = ref('')
const apps = ref([])
const appId = ref('')
const grants = ref([])

const formOpen = ref(false)
const permissionsText = ref('')
const attributesText = ref('')
const quotaText = ref('')
const expiresAt = ref('')

const searchUsers = async () => {
  try {
    const result = await listUsers({
      page: 1,
      pageSize: 20,
      keyword: userKeyword.value
    })
    users.value = result?.list || []
  } catch {
    users.value = []
  }
}

const searchApps = async () => {
  try {
    const result = await listApps({
      page: 1,
      pageSize: 20,
      keyword: appKeyword.value
    })
    apps.value = result?.list || []
  } catch {
    apps.value = []
  }
}

const loadGrants = async () => {
  if (!userId.value) {
    grants.value = []
    return
  }
  try {
    const result = await listGrants(userId.value)
    grants.value = Array.isArray(result) ? result : []
  } catch {
    grants.value = []
  }
}

const parseObject = (text, label) => {
  const raw = text.trim()
  if (!raw) {
    return {}
  }
  const value = JSON.parse(raw)
  if (!value || Array.isArray(value) || typeof value !== 'object') {
    throw new Error(label)
  }
  return value
}

const openForm = (row) => {
  appId.value = row?.app_id || appId.value
  permissionsText.value = Array.isArray(row?.permissions) ? row.permissions.join('\n') : ''
  attributesText.value = row?.attributes ? JSON.stringify(row.attributes, null, 2) : ''
  quotaText.value = row?.quota ? JSON.stringify(row.quota, null, 2) : ''
  expiresAt.value = row?.expires_at || ''
  formOpen.value = true
}

const save = async () => {
  if (!userId.value || !appId.value) {
    ElMessage.warning('请选择用户和应用')
    return
  }
  let attributes = {}
  let quota = {}
  try {
    attributes = parseObject(attributesText.value, '属性')
    quota = parseObject(quotaText.value, '配额')
  } catch {
    ElMessage.warning('属性和配额需要是 JSON 对象')
    return
  }
  try {
    await setGrant(userId.value, appId.value, {
      permissions: permissionsText.value.split('\n').map((item) => item.trim()).filter(Boolean),
      attributes,
      quota,
      expires_at: expiresAt.value || null
    })
    formOpen.value = false
    ElMessage.success('已保存')
    await loadGrants()
  } catch {
    // The client already shows the response message.
  }
}

const revoke = async (row) => {
  try {
    await ElMessageBox.confirm('撤销后授权状态变为 revoked。', '撤销授权')
  } catch {
    return
  }
  try {
    await revokeGrant(userId.value, row.app_id)
    ElMessage.success('已撤销')
    await loadGrants()
  } catch {
    // The client already shows the response message.
  }
}
</script>

<template>
  <div>
    <div class="kma-search-box">
      <el-form :inline="true">
        <el-form-item label="用户">
          <el-input v-model="userKeyword" clearable placeholder="邮箱或显示名" />
        </el-form-item>
        <el-form-item>
          <el-button @click="searchUsers">
            查用户
          </el-button>
        </el-form-item>
        <el-form-item>
          <el-select v-model="userId" class="w-64" placeholder="选择用户" @change="loadGrants">
            <el-option
              v-for="item in users"
              :key="item.id"
              :label="item.email"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="应用">
          <el-input v-model="appKeyword" clearable placeholder="应用名称" />
        </el-form-item>
        <el-form-item>
          <el-button @click="searchApps">
            查应用
          </el-button>
        </el-form-item>
        <el-form-item>
          <el-select v-model="appId" class="w-64" placeholder="选择应用">
            <el-option
              v-for="item in apps"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="openForm()">
            设置授权
          </el-button>
        </el-form-item>
      </el-form>
    </div>
    <div class="kma-table-box">
      <el-table :data="grants">
        <el-table-column prop="app_id" label="应用" min-width="220" />
        <el-table-column prop="status" label="状态" width="100" />
        <el-table-column label="权限" min-width="180">
          <template #default="{ row }">
            {{ Array.isArray(row.permissions) ? row.permissions.join(' ') : '' }}
          </template>
        </el-table-column>
        <el-table-column prop="expires_at" label="过期时间" min-width="180" />
        <el-table-column prop="updated_at" label="更新时间" min-width="180" />
        <el-table-column label="操作" width="160">
          <template #default="{ row }">
            <el-button link @click="openForm(row)">
              替换
            </el-button>
            <el-button v-if="row.status === 'active'" link @click="revoke(row)">
              撤销
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>
    <el-dialog v-model="formOpen" title="设置授权" width="560px">
      <el-form label-position="top">
        <el-form-item label="权限码">
          <el-input v-model="permissionsText" type="textarea" placeholder="每行一个" />
        </el-form-item>
        <el-form-item label="属性">
          <el-input v-model="attributesText" type="textarea" placeholder="{}" />
        </el-form-item>
        <el-form-item label="配额">
          <el-input v-model="quotaText" type="textarea" placeholder="{}" />
        </el-form-item>
        <el-form-item label="过期时间">
          <el-date-picker
            v-model="expiresAt"
            type="datetime"
            value-format="YYYY-MM-DDTHH:mm:ssZ"
            placeholder="可空"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button type="primary" @click="save">
          保存
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>
