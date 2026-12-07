<template>
  <div>
    <div class="kma-search-box">
      <el-form
        ref="searchFormRef"
        :inline="true"
        :model="searchInfo"
        @keyup.enter="onSearch"
      >
        <el-form-item label="名称">
          <el-input
            v-model="searchInfo.name"
            clearable
            placeholder="数据集名称"
          />
        </el-form-item>
        <el-form-item label="Code">
          <el-input
            v-model="searchInfo.code"
            clearable
            placeholder="稳定引用标识"
          />
        </el-form-item>
        <el-form-item label="类型">
          <el-select
            v-model="searchInfo.type"
            clearable
            placeholder="全部类型"
            class="w-36"
          >
            <el-option label="Table" value="table" />
            <el-option label="SQL" value="sql" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select
            v-model="searchInfo.status"
            clearable
            placeholder="全部状态"
            class="w-36"
          >
            <el-option label="启用" value="enabled" />
            <el-option label="停用" value="disabled" />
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
          新增数据集
        </el-button>
      </div>

      <el-table v-loading="loading" :data="tableData" row-key="ID">
        <el-table-column label="名称" prop="name" min-width="160" />
        <el-table-column label="Code" prop="code" min-width="160">
          <template #default="scope">
            <span class="font-mono text-sm">{{ scope.row.code }}</span>
          </template>
        </el-table-column>
        <el-table-column label="类型" width="100">
          <template #default="scope">
            <el-tag effect="plain">
              {{ scope.row.draftRevision?.type?.toUpperCase() || '-' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="scope">
            <el-tag
              :type="scope.row.status === 'enabled' ? 'success' : 'info'"
              effect="plain"
            >
              {{ scope.row.status === 'enabled' ? '启用' : '停用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="版本" min-width="150">
          <template #default="scope">
            <div class="flex items-center gap-2">
              <span>草稿 v{{ scope.row.draftRevision?.revision || 1 }}</span>
              <el-tag
                v-if="scope.row.publishedRevision"
                type="success"
                effect="plain"
                size="small"
              >
                已发布 v{{ scope.row.publishedRevision.revision }}
              </el-tag>
              <el-tag v-else type="warning" effect="plain" size="small">
                未发布
              </el-tag>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="操作" fixed="right" width="300">
          <template #default="scope">
            <el-button link type="primary" @click="openEditor(scope.row.ID)">
              <svg-icon icon="lucide:pencil" class="mr-1 h-4 w-4" />
              编辑
            </el-button>
            <el-button link type="success" @click="publishRow(scope.row)">
              <svg-icon icon="lucide:send" class="mr-1 h-4 w-4" />
              发布
            </el-button>
            <el-button link @click="openLogs(scope.row)">
              <svg-icon icon="lucide:history" class="mr-1 h-4 w-4" />
              日志
            </el-button>
            <el-button link type="danger" @click="deleteRow(scope.row)">
              <svg-icon icon="lucide:trash-2" class="mr-1 h-4 w-4" />
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="kma-pagination">
        <el-pagination
          layout="total, sizes, prev, pager, next, jumper"
          :current-page="page"
          :page-size="pageSize"
          :page-sizes="[10, 30, 50, 100]"
          :total="total"
          @current-change="handleCurrentChange"
          @size-change="handleSizeChange"
        />
      </div>
    </div>

    <el-drawer v-model="logsVisible" title="查询日志" size="72%" destroy-on-close>
      <div class="mb-3 flex flex-wrap items-center gap-2">
        <span class="font-mono text-sm">{{ logsDatasetCode }}</span>
        <el-select v-model="logsSuccess" clearable placeholder="全部结果" class="w-32" @change="handleLogsFilterChange">
          <el-option label="成功" :value="true" />
          <el-option label="失败" :value="false" />
        </el-select>
        <el-button :loading="logsLoading" @click="loadLogs">
          <svg-icon icon="lucide:refresh-cw" class="mr-1 h-4 w-4" />
          刷新
        </el-button>
      </div>
      <el-table v-loading="logsLoading" :data="logs" border>
        <el-table-column label="时间" width="180">
          <template #default="scope">{{ formatDate(scope.row.CreatedAt) }}</template>
        </el-table-column>
        <el-table-column label="用户" prop="userID" width="90" />
        <el-table-column label="角色" prop="authorityID" width="90" />
        <el-table-column label="参数名" prop="parameterNames" min-width="160" show-overflow-tooltip />
        <el-table-column label="耗时" width="100">
          <template #default="scope">{{ scope.row.durationMS }}ms</template>
        </el-table-column>
        <el-table-column label="行数" prop="rows" width="90" />
        <el-table-column label="结果" width="90">
          <template #default="scope">
            <el-tag :type="scope.row.success ? 'success' : 'danger'" effect="plain">
              {{ scope.row.success ? '成功' : '失败' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="错误摘要" prop="errorSummary" min-width="200" show-overflow-tooltip />
      </el-table>
      <div class="kma-pagination">
        <el-pagination
          layout="total, prev, pager, next"
          :current-page="logsPage"
          :page-size="logsPageSize"
          :total="logsTotal"
          @current-change="handleLogsPageChange"
        />
      </div>
    </el-drawer>
  </div>
</template>

<script setup>
  import { onMounted, ref } from 'vue'
  import { useRouter } from 'vue-router'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import { formatDate } from '@/utils/format'
  import { datasetGuideLocation } from '@/plugin/dataset/utils/guide'
  import {
    deleteDataset,
    getDatasetList,
    getDatasetQueryLogs,
    publishDataset
  } from '@/plugin/dataset/api/dataset'

  defineOptions({
    name: 'Dataset'
  })

  const router = useRouter()
  const searchFormRef = ref()
  const loading = ref(false)
  const page = ref(1)
  const pageSize = ref(10)
  const total = ref(0)
  const tableData = ref([])
  const logsVisible = ref(false)
  const logsLoading = ref(false)
  const logsDatasetCode = ref('')
  const logsSuccess = ref()
  const logs = ref([])
  const logsPage = ref(1)
  const logsPageSize = ref(20)
  const logsTotal = ref(0)
  const searchInfo = ref({
    name: '',
    code: '',
    type: '',
    status: ''
  })

  const getTableData = async () => {
    loading.value = true
    try {
      const res = await getDatasetList({
        page: page.value,
        pageSize: pageSize.value,
        ...searchInfo.value
      })
      if (res.code === 0) {
        tableData.value = res.data.list || []
        total.value = res.data.total || 0
        page.value = res.data.page || page.value
        pageSize.value = res.data.pageSize || pageSize.value
      }
    } finally {
      loading.value = false
    }
  }

  const onSearch = () => {
    page.value = 1
    getTableData()
  }

  const onReset = () => {
    searchFormRef.value?.resetFields()
    searchInfo.value = { name: '', code: '', type: '', status: '' }
    page.value = 1
    getTableData()
  }

  const handleSizeChange = (value) => {
    pageSize.value = value
    page.value = 1
    getTableData()
  }

  const handleCurrentChange = (value) => {
    page.value = value
    getTableData()
  }

  const openEditor = (id) => {
    router.push({
      name: 'datasetEditor',
      query: id ? { id } : undefined
    })
  }

  const openGuide = () => router.push(datasetGuideLocation)

  const publishRow = async (row) => {
    await ElMessageBox.confirm(
      `发布后，Dashboard 和报表将读取 ${row.code} 的新版本。确认发布吗？`,
      '发布数据集',
      { type: 'warning' }
    )
    const res = await publishDataset({ ID: row.ID })
    if (res.code === 0) {
      ElMessage.success('发布成功')
      getTableData()
    }
  }

  const deleteRow = async (row) => {
    await ElMessageBox.confirm(
      `删除数据集 ${row.name} 后不可恢复，确认继续吗？`,
      '删除数据集',
      { type: 'warning' }
    )
    const res = await deleteDataset({ id: row.ID })
    if (res.code === 0) {
      ElMessage.success('删除成功')
      if (tableData.value.length === 1 && page.value > 1) page.value--
      getTableData()
    }
  }

  const loadLogs = async () => {
    logsLoading.value = true
    try {
      const params = {
        datasetCode: logsDatasetCode.value,
        page: logsPage.value,
        pageSize: logsPageSize.value
      }
      if (typeof logsSuccess.value === 'boolean') params.success = logsSuccess.value
      const res = await getDatasetQueryLogs(params)
      if (res.code === 0) {
        logs.value = res.data.list || []
        logsTotal.value = res.data.total || 0
      }
    } finally {
      logsLoading.value = false
    }
  }

  const openLogs = (row) => {
    logsDatasetCode.value = row.code
    logsSuccess.value = undefined
    logsPage.value = 1
    logsVisible.value = true
    loadLogs()
  }

  const handleLogsPageChange = (value) => {
    logsPage.value = value
    loadLogs()
  }

  const handleLogsFilterChange = () => {
    logsPage.value = 1
    loadLogs()
  }

  onMounted(getTableData)
</script>
