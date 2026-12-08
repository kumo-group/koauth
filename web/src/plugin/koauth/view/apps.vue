<script setup>
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import {
  createApp,
  createClient,
  disableApp,
  disableClient,
  enableApp,
  enableClient,
  listApps,
  listClients,
  listPermissions,
  registerPermission,
  updateApp,
  updateClient
} from '@/plugin/koauth/api/admin-app'

const GRANT_TYPES = ['authorization_code', 'refresh_token']

const keyword = ref('')
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const list = ref([])

const appOpen = ref(false)
const editingId = ref('')
const name = ref('')
const description = ref('')

const clientOpen = ref(false)
const currentApp = ref(null)
const clients = ref([])
const clientFormOpen = ref(false)
const editingClientId = ref('')
const confidential = ref(true)
const redirectText = ref('')
const grantTypes = ref(['authorization_code'])
const secretOpen = ref(false)
const secret = ref('')
const permissionOpen = ref(false)
const permissions = ref([])
const permissionCode = ref('')

const splitLines = (value) => {
  return value
    .split('\n')
    .map((item) => item.trim())
    .filter(Boolean)
}

const load = async () => {
  try {
    const result = await listApps({
      page: page.value,
      pageSize: pageSize.value,
      keyword: keyword.value
    })
    list.value = result?.list || []
    total.value = result?.total || 0
  } catch {
    list.value = []
  }
}

const search = () => {
  page.value = 1
  load()
}

const openCreate = () => {
  editingId.value = ''
  name.value = ''
  description.value = ''
  appOpen.value = true
}

const openEdit = (row) => {
  editingId.value = row.id
  name.value = row.name || ''
  description.value = row.description || ''
  appOpen.value = true
}

const saveApp = async () => {
  const data = {
    name: name.value,
    description: description.value
  }
  try {
    if (editingId.value) {
      await updateApp(editingId.value, data)
    } else {
      await createApp(data)
    }
    appOpen.value = false
    ElMessage.success('已保存')
    await load()
  } catch {
    // The client already shows the response message.
  }
}

const runEnable = async (row) => {
  try {
    await enableApp(row.id)
    await load()
  } catch {
    // The client already shows the response message.
  }
}

const runDisable = async (row) => {
  try {
    await disableApp(row.id)
    await load()
  } catch {
    // The client already shows the response message.
  }
}

const loadClients = async () => {
  if (!currentApp.value) {
    return
  }
  try {
    const result = await listClients(currentApp.value.id)
    clients.value = Array.isArray(result) ? result : []
  } catch {
    clients.value = []
  }
}

const openClients = async (row) => {
  currentApp.value = row
  clientOpen.value = true
  await loadClients()
}

const openClientCreate = () => {
  editingClientId.value = ''
  confidential.value = true
  redirectText.value = ''
  grantTypes.value = ['authorization_code']
  clientFormOpen.value = true
}

const openClientEdit = (row) => {
  editingClientId.value = row.client_id
  redirectText.value = Array.isArray(row.redirect_uris) ? row.redirect_uris.join('\n') : ''
  grantTypes.value = Array.isArray(row.grant_types) ? [...row.grant_types] : []
  clientFormOpen.value = true
}

const saveClient = async () => {
  if (!currentApp.value) {
    return
  }
  const data = {
    redirect_uris: splitLines(redirectText.value),
    grant_types: grantTypes.value
  }
  try {
    if (editingClientId.value) {
      await updateClient(currentApp.value.id, editingClientId.value, data)
      clientFormOpen.value = false
    } else {
      const created = await createClient(currentApp.value.id, {
        ...data,
        confidential: confidential.value
      })
      clientFormOpen.value = false
      secret.value = created?.client_secret || ''
      secretOpen.value = Boolean(secret.value)
    }
    await loadClients()
  } catch {
    // The client already shows the response message.
  }
}

const closeSecret = () => {
  secretOpen.value = false
  secret.value = ''
}

const loadPermissions = async () => {
  if (!currentApp.value) {
    return
  }
  try {
    const result = await listPermissions(currentApp.value.id)
    permissions.value = Array.isArray(result) ? result : []
  } catch {
    permissions.value = []
  }
}

const openPermissions = async (row) => {
  currentApp.value = row
  permissionCode.value = ''
  permissionOpen.value = true
  await loadPermissions()
}

const addPermission = async () => {
  if (!currentApp.value || !permissionCode.value.trim()) {
    return
  }
  try {
    await registerPermission(currentApp.value.id, {
      code: permissionCode.value.trim(),
      name: permissionCode.value.trim()
    })
    permissionCode.value = ''
    ElMessage.success('已登记')
    await loadPermissions()
  } catch {
    // The client already shows the response message.
  }
}

const runClientEnable = async (row) => {
  try {
    await enableClient(currentApp.value.id, row.client_id)
    await loadClients()
  } catch {
    // The client already shows the response message.
  }
}

const runClientDisable = async (row) => {
  try {
    await disableClient(currentApp.value.id, row.client_id)
    await loadClients()
  } catch {
    // The client already shows the response message.
  }
}

onMounted(load)
</script>

<template>
  <div>
    <div class="kma-search-box">
      <el-form :inline="true" @submit.prevent="search">
        <el-form-item label="关键词">
          <el-input v-model="keyword" clearable placeholder="应用名称" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" native-type="submit">
            查询
          </el-button>
          <el-button @click="openCreate">
            新建
          </el-button>
        </el-form-item>
      </el-form>
    </div>
    <div class="kma-table-box">
      <el-table :data="list">
        <el-table-column prop="name" label="名称" min-width="140" />
        <el-table-column prop="app_key" label="App Key" min-width="180" />
        <el-table-column prop="status" label="状态" width="100" />
        <el-table-column prop="created_at" label="创建时间" min-width="180" />
        <el-table-column label="操作" width="260">
          <template #default="{ row }">
            <el-button link @click="openEdit(row)">
              编辑
            </el-button>
            <el-button link @click="openClients(row)">
              客户端
            </el-button>
            <el-button link @click="openPermissions(row)">
              权限
            </el-button>
            <el-button v-if="row.status === 'disabled'" link @click="runEnable(row)">
              启用
            </el-button>
            <el-button v-if="row.status === 'active'" link @click="runDisable(row)">
              停用
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="flex justify-end pt-4">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          layout="total, prev, pager, next"
          @current-change="load"
        />
      </div>
    </div>

    <el-dialog v-model="appOpen" :title="editingId ? '编辑应用' : '新建应用'" width="480px">
      <el-form label-position="top">
        <el-form-item label="名称">
          <el-input v-model="name" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="description" type="textarea" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button type="primary" @click="saveApp">
          保存
        </el-button>
      </template>
    </el-dialog>

    <el-drawer v-model="clientOpen" title="客户端" size="640px">
      <el-button class="mb-4" @click="openClientCreate">
        新建客户端
      </el-button>
      <el-table :data="clients">
        <el-table-column prop="client_id" label="Client ID" min-width="180" />
        <el-table-column prop="status" label="状态" width="100" />
        <el-table-column label="回调地址" min-width="180">
          <template #default="{ row }">
            {{ Array.isArray(row.redirect_uris) ? row.redirect_uris.join(', ') : '' }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180">
          <template #default="{ row }">
            <el-button link @click="openClientEdit(row)">
              编辑
            </el-button>
            <el-button v-if="row.status === 'disabled'" link @click="runClientEnable(row)">
              启用
            </el-button>
            <el-button v-if="row.status === 'active'" link @click="runClientDisable(row)">
              停用
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-drawer>

    <el-dialog v-model="clientFormOpen" :title="editingClientId ? '编辑客户端' : '新建客户端'" width="520px">
      <el-form label-position="top">
        <el-form-item v-if="!editingClientId" label="类型">
          <el-checkbox v-model="confidential">
            机密客户端
          </el-checkbox>
        </el-form-item>
        <el-form-item label="回调地址">
          <el-input v-model="redirectText" type="textarea" placeholder="每行一个" />
        </el-form-item>
        <el-form-item label="授权类型">
          <el-checkbox-group v-model="grantTypes">
            <el-checkbox v-for="item in GRANT_TYPES" :key="item" :value="item">
              {{ item }}
            </el-checkbox>
          </el-checkbox-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button type="primary" @click="saveClient">
          保存
        </el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="secretOpen" title="客户端密钥" width="520px" @closed="closeSecret">
      <p class="break-all">
        {{ secret }}
      </p>
      <p class="mt-2">
        密钥只显示这一次。
      </p>
    </el-dialog>

    <el-drawer v-model="permissionOpen" title="权限" size="480px">
      <el-form :inline="true" @submit.prevent="addPermission">
        <el-form-item label="权限码">
          <el-input v-model="permissionCode" placeholder="crawl:write" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" native-type="submit">
            登记
          </el-button>
        </el-form-item>
      </el-form>
      <el-table :data="permissions">
        <el-table-column prop="code" label="权限码" min-width="160" />
        <el-table-column prop="status" label="状态" width="100" />
      </el-table>
    </el-drawer>
  </div>
</template>
