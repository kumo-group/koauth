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
        <el-form-item label="分类">
          <el-select
            v-model="searchInfo.category"
            clearable
            class="w-36"
            placeholder="全部分类"
          >
            <el-option
              v-for="item in categoryOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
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
          @click="onMarkSelected"
        >
          <svg-icon icon="lucide:check" class="mr-1 h-4 w-4" />
          标记已读
        </el-button>
        <el-button @click="onMarkAll">
          <svg-icon icon="lucide:check-check" class="mr-1 h-4 w-4" />
          全部已读
        </el-button>
        <el-button
          type="danger"
          :disabled="selection.length === 0"
          @click="onRemove"
        >
          <svg-icon icon="lucide:trash-2" class="mr-1 h-4 w-4" />
          移除
        </el-button>
      </div>

      <div class="py-4">
        <el-tabs v-model="activeTab" @tab-change="onSearch">
          <el-tab-pane label="全部" name="all" />
          <el-tab-pane name="unread">
            <template #label>
              未读
              <el-badge
                v-if="unread.total > 0"
                :value="unread.total"
                class="ml-1"
              />
            </template>
          </el-tab-pane>
          <el-tab-pane label="已读" name="read" />
        </el-tabs>
      </div>

      <el-table
        ref="tableRef"
        v-loading="loading"
        :data="tableData"
        row-key="ID"
        @expand-change="onExpandChange"
        @selection-change="onSelectionChange"
      >
        <el-table-column
          type="expand"
          width="1"
          class-name="notify-expand-column"
          label-class-name="notify-expand-column"
        >
          <template #default="scope">
            <div class="px-12 py-3">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-sm font-medium">{{ scope.row.title }}</span>
                <el-tag size="small">
                  {{ categoryLabel(scope.row.category) }}
                </el-tag>
                <span class="text-xs text-muted-foreground">
                  {{ formatDate(scope.row.createdAt) }}
                </span>
              </div>
              <div
                class="mt-3 max-h-80 overflow-y-auto whitespace-pre-wrap break-words text-sm leading-6 text-foreground"
              >
                {{
                  scope.row.recalledAt
                    ? '该消息已被撤回'
                    : scope.row.body || '暂无正文'
                }}
              </div>
              <div
                v-if="scope.row.link && !scope.row.recalledAt"
                class="mt-3"
              >
                <el-button type="primary" plain @click="onOpen(scope.row)">
                  <svg-icon
                    icon="lucide:external-link"
                    class="mr-1 h-4 w-4"
                  />
                  前往相关页面
                </el-button>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column type="selection" width="50" />
        <el-table-column label="消息" min-width="320">
          <template #default="scope">
            <div class="flex items-center gap-2">
              <el-badge v-if="!scope.row.readAt" is-dot />
              <span
                :class="
                  scope.row.readAt ? 'text-muted-foreground' : 'font-medium'
                "
              >
                {{ scope.row.title }}
              </span>
              <el-tag
                v-if="scope.row.priority === 'high'"
                type="danger"
                size="small"
              >
                紧急
              </el-tag>
              <el-tag v-if="scope.row.recalledAt" type="info" size="small">
                已撤回
              </el-tag>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="分类" width="110">
          <template #default="scope">
            <el-tag size="small">{{
              categoryLabel(scope.row.category)
            }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="接收时间" width="180">
          <template #default="scope">
            {{ formatDate(scope.row.createdAt) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="250" fixed="right">
          <template #default="scope">
            <el-button type="primary" link @click="onToggleDetails(scope.row)">
              <svg-icon
                :icon="
                  isExpanded(scope.row)
                    ? 'lucide:chevron-up'
                    : 'lucide:chevron-down'
                "
                class="mr-1 h-4 w-4"
              />
              {{ isExpanded(scope.row) ? '收起' : '详情' }}
            </el-button>
            <el-button
              v-if="scope.row.link && !scope.row.recalledAt"
              type="primary"
              link
              @click="onOpen(scope.row)"
            >
              查看
            </el-button>
            <el-button
              v-if="!scope.row.readAt"
              type="primary"
              link
              @click="onMarkOne(scope.row)"
            >
              标记已读
            </el-button>
            <el-button type="danger" link @click="onRemoveOne(scope.row)">
              移除
            </el-button>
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
  import { useRouter } from 'vue-router'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import { formatDate } from '@/utils/format'
  import { emitter } from '@/utils/bus.js'
  import {
    getMyInboxList,
    getMyUnreadCount,
    getNotifyMeta,
    markAllInboxRead,
    markInboxRead,
    removeInbox
  } from '@/plugin/notify/api/inbox'
  import { useNotifyStream } from '@/plugin/notify/api/useNotifyStream'
  import { NOTIFY_UNREAD_CHANGED } from '@/plugin/notify/components/notify-bell-state.js'
  import { normalizeInboxLink } from '@/plugin/notify/utils/inbox-link.js'

  defineOptions({ name: 'NotifyInbox' })

  const router = useRouter()

  const CATEGORY_LABELS = {
    system: '系统通知',
    todo: '待办',
    announce: '公告',
    alert: '告警',
    report: '报表'
  }

  const tableRef = ref(null)
  const loading = ref(false)
  const tableData = ref([])
  const expandedIDs = ref(new Set())
  const selection = ref([])
  const total = ref(0)
  const page = ref(1)
  const pageSize = ref(10)
  const activeTab = ref('all')
  const searchInfo = ref({ keyword: '', category: '' })
  const unread = ref({ total: 0, categories: {} })
  const categoryOptions = ref([])

  const categoryLabel = (value) => CATEGORY_LABELS[value] || value

  const loadMeta = async () => {
    const res = await getNotifyMeta()
    if (res.code === 0) {
      categoryOptions.value = (res.data.categories || []).map((value) => ({
        value,
        label: categoryLabel(value)
      }))
    }
  }

  const loadUnread = async () => {
    const res = await getMyUnreadCount()
    if (res.code === 0) {
      unread.value = {
        total: res.data.total || 0,
        categories: res.data.categories || {}
      }
      emitter.emit(NOTIFY_UNREAD_CHANGED, unread.value.total)
    }
  }

  const getTableData = async () => {
    loading.value = true
    try {
      const params = {
        page: page.value,
        pageSize: pageSize.value,
        keyword: searchInfo.value.keyword,
        category: searchInfo.value.category
      }
      if (activeTab.value === 'unread') params.unread = true
      if (activeTab.value === 'read') params.unread = false

      const res = await getMyInboxList(params)
      if (res.code === 0) {
        tableData.value = res.data.list || []
        expandedIDs.value = new Set()
        total.value = res.data.total || 0
      }
    } finally {
      loading.value = false
    }
  }

  const refresh = async () => {
    await Promise.all([getTableData(), loadUnread()])
  }

  const onSearch = async () => {
    page.value = 1
    await refresh()
  }

  const onReset = async () => {
    searchInfo.value = { keyword: '', category: '' }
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

  const isExpanded = (row) => expandedIDs.value.has(row.ID)

  const onToggleDetails = (row) => {
    tableRef.value?.toggleRowExpansion(row, !isExpanded(row))
  }

  const onExpandChange = async (row, expandedRows) => {
    expandedIDs.value = new Set(expandedRows.map((item) => item.ID))
    if (!expandedIDs.value.has(row.ID) || row.readAt) return

    const res = await markInboxRead({ IDs: [row.ID] })
    if (res.code === 0) {
      row.readAt = new Date().toISOString()
      await loadUnread()
    }
  }

  const onMarkOne = async (row) => {
    const res = await markInboxRead({ IDs: [row.ID] })
    if (res.code === 0) {
      ElMessage.success('已标记为已读')
      await refresh()
    }
  }

  const onMarkSelected = async () => {
    const res = await markInboxRead({
      IDs: selection.value.map((item) => item.ID)
    })
    if (res.code === 0) {
      ElMessage.success(`已标记 ${res.data.affected} 条`)
      await refresh()
    }
  }

  const onMarkAll = async () => {
    const res = await markAllInboxRead({ category: searchInfo.value.category })
    if (res.code === 0) {
      ElMessage.success(`已标记 ${res.data.affected} 条`)
      await refresh()
    }
  }

  const onRemoveOne = async (row) => {
    await ElMessageBox.confirm('确定移除这条消息吗？', '提示', {
      type: 'warning'
    })
    const res = await removeInbox({ IDs: [row.ID] })
    if (res.code === 0) {
      ElMessage.success('已移除')
      await refresh()
    }
  }

  const onRemove = async () => {
    await ElMessageBox.confirm(
      `确定移除选中的 ${selection.value.length} 条消息吗？`,
      '提示',
      {
        type: 'warning'
      }
    )
    const res = await removeInbox({
      IDs: selection.value.map((item) => item.ID)
    })
    if (res.code === 0) {
      ElMessage.success(`已移除 ${res.data.affected} 条`)
      await refresh()
    }
  }

  const onOpen = async (row) => {
    if (!row.readAt) {
      await markInboxRead({ IDs: [row.ID] })
      await loadUnread()
    }
    const target = normalizeInboxLink(row.link)
    if (target.startsWith('http')) {
      window.open(target, '_blank', 'noopener')
      return
    }
    router.push(target)
  }

  // 在线推送只做加速：收到事件后重拉列表与未读数，保证与服务端状态一致
  useNotifyStream({
    onMessage: () => refresh(),
    onRecall: () => refresh()
  })

  onMounted(async () => {
    await loadMeta()
    await refresh()
  })
</script>

<style scoped>
  :deep(.notify-expand-column) {
    padding: 0 !important;
  }

  :deep(.notify-expand-column .cell) {
    display: none;
  }
</style>
