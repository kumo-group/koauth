<template>
  <div>
    <div class="kma-search-box">
      <el-form :inline="true" :model="searchInfo" @keyup.enter="onSearch">
        <el-form-item label="关键词">
          <el-input
            v-model="searchInfo.keyword"
            clearable
            placeholder="通道名称或编码"
          />
        </el-form-item>
        <el-form-item label="类型">
          <el-select
            v-model="searchInfo.type"
            clearable
            class="w-36"
            placeholder="全部类型"
          >
            <el-option
              v-for="item in meta.channels"
              :key="item"
              :label="channelLabel(item)"
              :value="item"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="onSearch">
            <svg-icon icon="lucide:search" class="mr-1 h-4 w-4" />
            查询
          </el-button>
          <el-button @click="onReset">
            <svg-icon icon="lucide:rotate-ccw" class="mr-1 h-4 w-4" />
            重置
          </el-button>
        </el-form-item>
      </el-form>
    </div>

    <div class="kma-table-box">
      <div class="kma-btn-list">
        <el-button type="primary" @click="openEditor()">
          <svg-icon icon="lucide:plus" class="mr-1 h-4 w-4" />
          新建通道
        </el-button>
      </div>

      <el-table v-loading="loading" :data="tableData" row-key="ID">
        <el-table-column label="通道" min-width="200">
          <template #default="scope">
            <div class="flex items-center gap-2">
              <span class="font-medium">{{ scope.row.name }}</span>
              <el-tag v-if="scope.row.isDefault" type="warning" size="small"
                >默认</el-tag
              >
            </div>
            <div class="mt-1 text-xs text-muted-foreground">
              {{ scope.row.code }}
            </div>
          </template>
        </el-table-column>
        <el-table-column label="类型" width="110">
          <template #default="scope">
            <el-tag size="small">{{ channelLabel(scope.row.type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="厂商" width="110">
          <template #default="scope">
            {{ scope.row.provider ? providerLabel(scope.row.provider) : '-' }}
          </template>
        </el-table-column>
        <el-table-column label="地址 / 密钥" min-width="240">
          <template #default="scope">
            <div class="truncate text-xs">{{ scope.row.endpoint || '-' }}</div>
            <div class="mt-1 text-xs text-muted-foreground">
              密钥 {{ scope.row.secretMasked || '未配置' }}
            </div>
          </template>
        </el-table-column>
        <el-table-column label="连通性" width="150">
          <template #default="scope">
            <div v-if="scope.row.lastTestedAt">
              <el-tag
                :type="scope.row.lastTestSucceeded ? 'success' : 'danger'"
                size="small"
              >
                {{ scope.row.lastTestSucceeded ? '正常' : '失败' }}
              </el-tag>
              <div class="mt-1 text-xs text-muted-foreground">
                {{ formatDate(scope.row.lastTestedAt) }}
              </div>
            </div>
            <span v-else class="text-xs text-muted-foreground">未测试</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="scope">
            <el-tag :type="scope.row.enabled ? 'success' : 'info'" size="small">
              {{ scope.row.enabled ? '启用' : '停用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="scope">
            <el-button type="primary" link @click="openEditor(scope.row)"
              >编辑</el-button
            >
            <el-button type="primary" link @click="openTest(scope.row)"
              >测试</el-button
            >
            <el-button type="danger" link @click="onDelete(scope.row)"
              >删除</el-button
            >
          </template>
        </el-table-column>
      </el-table>

      <div class="kma-pagination">
        <el-pagination
          :current-page="page"
          :page-size="pageSize"
          :page-sizes="[10, 20, 30, 50]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @current-change="onPageChange"
          @size-change="onPageSizeChange"
        />
      </div>
    </div>

    <ChannelForm
      v-model="editorVisible"
      :record="current"
      :meta="meta"
      @saved="getTableData"
    />

    <el-dialog v-model="testVisible" title="通道连通性测试" width="520px">
      <el-form ref="testFormRef" :model="testForm" label-width="90px">
        <el-form-item label="通道">
          <span>{{ testTarget?.name }}</span>
        </el-form-item>
        <el-form-item
          :label="testTarget?.type === 'inapp' ? '通知人' : '接收人'"
          prop="receiver"
          :rules="receiverRules"
        >
          <el-select
            v-if="testTarget?.type === 'inapp'"
            v-model="testForm.receiver"
            class="w-full"
            clearable
            filterable
            :loading="usersLoading"
            placeholder="请选择通知人"
          >
            <el-option
              v-for="item in userOptions"
              :key="item.ID"
              :label="userLabel(item)"
              :value="String(item.ID)"
            />
          </el-select>
          <el-input
            v-else
            v-model="testForm.receiver"
            :placeholder="receiverPlaceholder"
          />
        </el-form-item>
        <el-form-item label="测试内容">
          <el-input
            v-model="testForm.content"
            type="textarea"
            :rows="3"
            placeholder="留空则发送默认测试文案"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="testVisible = false">取消</el-button>
        <el-button type="primary" :loading="testing" @click="onTest"
          >发送测试</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
  import { computed, onMounted, ref } from 'vue'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import { getUserList } from '@/api/user'
  import { formatDate } from '@/utils/format'
  import { getNotifyMeta } from '@/plugin/notify/api/inbox'
  import {
    deleteChannel,
    getChannelList,
    testChannel
  } from '@/plugin/notify/api/channel'
  import ChannelForm from '@/plugin/notify/form/channel.vue'
  import { channelLabel, providerLabel } from '@/plugin/notify/utils/labels'

  defineOptions({ name: 'NotifyChannel' })

  const loading = ref(false)
  const tableData = ref([])
  const total = ref(0)
  const page = ref(1)
  const pageSize = ref(10)
  const searchInfo = ref({ keyword: '', type: '' })
  const meta = ref({
    categories: [],
    channels: [],
    webhookProviders: [],
    smsProviders: []
  })

  const editorVisible = ref(false)
  const current = ref(null)

  const testVisible = ref(false)
  const testFormRef = ref(null)
  const testing = ref(false)
  const testTarget = ref(null)
  const testForm = ref({ receiver: '', content: '' })
  const usersLoading = ref(false)
  const userOptions = ref([])

  const receiverPlaceholder = computed(() => {
    switch (testTarget.value?.type) {
      case 'email':
        return '收件邮箱'
      case 'sms':
        return '手机号'
      case 'webhook':
        return '留空则使用通道配置的地址'
      default:
        return ''
    }
  })

  const receiverRules = computed(() => {
    if (testTarget.value?.type === 'webhook') return []
    return [
      {
        required: true,
        message:
          testTarget.value?.type === 'inapp'
            ? '请选择通知人'
            : `请填写${receiverPlaceholder.value}`,
        trigger: testTarget.value?.type === 'inapp' ? 'change' : 'blur'
      }
    ]
  })

  const userLabel = (user) => {
    const nickname = user.nickName || user.userName
    return user.userName && user.userName !== nickname
      ? `${nickname}（${user.userName}）`
      : nickname
  }

  const loadUserOptions = async () => {
    if (userOptions.value.length) return
    usersLoading.value = true
    try {
      const res = await getUserList({
        page: 1,
        pageSize: 100,
        orderKey: 'id'
      })
      if (res.code === 0) {
        userOptions.value = res.data.list || []
      }
    } finally {
      usersLoading.value = false
    }
  }

  const getTableData = async () => {
    loading.value = true
    try {
      const res = await getChannelList({
        page: page.value,
        pageSize: pageSize.value,
        ...searchInfo.value
      })
      if (res.code === 0) {
        tableData.value = res.data.list || []
        total.value = res.data.total || 0
      }
    } finally {
      loading.value = false
    }
  }

  const onSearch = async () => {
    page.value = 1
    await getTableData()
  }

  const onReset = async () => {
    searchInfo.value = { keyword: '', type: '' }
    await onSearch()
  }

  const onPageChange = async (value) => {
    page.value = value
    await getTableData()
  }

  const onPageSizeChange = async (value) => {
    pageSize.value = value
    await onSearch()
  }

  const openEditor = (row) => {
    current.value = row ? { ...row } : null
    editorVisible.value = true
  }

  const openTest = async (row) => {
    testTarget.value = row
    testForm.value = { receiver: '', content: '' }
    testVisible.value = true
    testFormRef.value?.clearValidate()
    if (row.type === 'inapp') {
      await loadUserOptions()
    }
  }

  const onTest = async () => {
    await testFormRef.value.validate()
    testing.value = true
    try {
      const res = await testChannel({
        code: testTarget.value.code,
        receiver: testForm.value.receiver,
        content: testForm.value.content
      })
      if (res.code === 0) {
        ElMessage.success('测试消息已发出')
        testVisible.value = false
        await getTableData()
      }
    } finally {
      testing.value = false
    }
  }

  const onDelete = async (row) => {
    await ElMessageBox.confirm(
      `删除通道「${row.name}」后，使用该通道的消息将无法投递，确定删除吗？`,
      '提示',
      { type: 'warning' }
    )
    const res = await deleteChannel({ ID: row.ID })
    if (res.code === 0) {
      ElMessage.success('删除成功')
      await getTableData()
    }
  }

  onMounted(async () => {
    const res = await getNotifyMeta()
    if (res.code === 0) {
      meta.value = res.data
    }
    await getTableData()
  })
</script>
