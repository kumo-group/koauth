<template>
  <div>
    <div class="kma-search-box">
      <el-form :inline="true" :model="searchInfo" @keyup.enter="onSearch">
        <el-form-item label="关键词">
          <el-input
            v-model="searchInfo.keyword"
            clearable
            placeholder="消息标题"
          />
        </el-form-item>
        <el-form-item label="接收人">
          <el-input
            v-model="searchInfo.receiver"
            clearable
            placeholder="邮箱 / 手机号 / 地址"
          />
        </el-form-item>
        <el-form-item label="通道">
          <el-select
            v-model="searchInfo.channel"
            clearable
            class="w-32"
            placeholder="全部"
          >
            <el-option
              v-for="item in meta.channels"
              :key="item"
              :label="channelLabel(item)"
              :value="item"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select
            v-model="searchInfo.status"
            clearable
            class="w-32"
            placeholder="全部"
          >
            <el-option
              v-for="item in statusOptions"
              :key="item"
              :label="deliveryStatusLabel(item)"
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
        <el-button
          type="primary"
          :disabled="selection.length === 0"
          @click="onResend"
        >
          <svg-icon icon="lucide:refresh-cw" class="mr-1 h-4 w-4" />
          重发
        </el-button>
        <span class="ml-2 text-xs text-muted-foreground">
          只有失败或被抑制、且未撤回的外发投递可以重发
        </span>
      </div>

      <el-table
        v-loading="loading"
        :data="tableData"
        row-key="ID"
        @selection-change="onSelectionChange"
      >
        <el-table-column type="selection" width="50" />
        <el-table-column label="消息" min-width="220">
          <template #default="scope">
            <div class="font-medium">{{ scope.row.title }}</div>
            <div class="mt-1 text-xs text-muted-foreground">
              {{ scope.row.templateCode }}
            </div>
          </template>
        </el-table-column>
        <el-table-column label="通道" width="100">
          <template #default="scope">
            <el-tag size="small">{{ channelLabel(scope.row.channel) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="接收人" min-width="180">
          <template #default="scope">
            {{ deliveryReceiverLabel(scope.row) }}
          </template>
        </el-table-column>
        <el-table-column label="状态" width="110">
          <template #default="scope">
            <el-tag :type="deliveryStatusType(scope.row.status)" size="small">
              {{ deliveryStatusLabel(scope.row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="重试" width="80" prop="attempt" />
        <el-table-column label="时间" width="180">
          <template #default="scope">
            <div class="text-xs">
              创建 {{ formatDate(scope.row.CreatedAt) }}
            </div>
            <div v-if="scope.row.sentAt" class="text-xs text-muted-foreground">
              送达 {{ formatDate(scope.row.sentAt) }}
            </div>
          </template>
        </el-table-column>
        <el-table-column label="失败原因" min-width="200">
          <template #default="scope">
            <span class="text-xs text-muted-foreground">{{
              scope.row.error || '-'
            }}</span>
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
  </div>
</template>

<script setup>
  import { onMounted, ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import { formatDate } from '@/utils/format'
  import { getNotifyMeta } from '@/plugin/notify/api/inbox'
  import { getDeliveryList, resendDelivery } from '@/plugin/notify/api/delivery'
  import {
    channelLabel,
    deliveryReceiverLabel,
    deliveryStatusLabel,
    deliveryStatusType
  } from '@/plugin/notify/utils/labels'

  defineOptions({ name: 'NotifyDelivery' })

  const statusOptions = ['queued', 'running', 'success', 'failed', 'suppressed']

  const loading = ref(false)
  const tableData = ref([])
  const selection = ref([])
  const total = ref(0)
  const page = ref(1)
  const pageSize = ref(10)
  const searchInfo = ref({ keyword: '', receiver: '', channel: '', status: '' })
  const meta = ref({ channels: [] })

  const getTableData = async () => {
    loading.value = true
    try {
      const res = await getDeliveryList({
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
    searchInfo.value = { keyword: '', receiver: '', channel: '', status: '' }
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

  const onSelectionChange = (rows) => {
    selection.value = rows
  }

  const onResend = async () => {
    const res = await resendDelivery({
      IDs: selection.value.map((item) => item.ID)
    })
    if (res.code === 0) {
      ElMessage.success(`已重新入队 ${res.data.affected} 条`)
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
