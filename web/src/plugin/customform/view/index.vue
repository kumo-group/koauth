<template>
  <div>
    <div class="kma-search-box">
      <el-form
        :inline="true"
        :model="searchInfo"
        @keyup.enter="onSearch"
      >
        <el-form-item label="关键词">
          <el-input
            v-model="searchInfo.keyword"
            clearable
            placeholder="名称或表单编码"
          />
        </el-form-item>
        <el-form-item label="状态">
          <el-select
            v-model="searchInfo.status"
            clearable
            class="w-36"
            placeholder="全部状态"
          >
            <el-option label="草稿" value="draft" />
            <el-option label="已发布" value="published" />
            <el-option label="已归档" value="archived" />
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
          新建表单
        </el-button>
      </div>

      <el-table
        v-loading="loading"
        :data="tableData"
        row-key="ID"
      >
        <el-table-column label="表单名称" prop="name" min-width="180">
          <template #default="scope">
            <div class="font-medium text-base-text">{{ scope.row.name }}</div>
            <div class="mt-1 line-clamp-1 text-xs text-muted-foreground">
              {{ scope.row.description || '暂无说明' }}
            </div>
          </template>
        </el-table-column>
        <el-table-column label="编码" prop="code" min-width="150">
          <template #default="scope">
            <span class="font-mono text-sm">{{ scope.row.code }}</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="scope">
            <el-tag :type="statusMeta[scope.row.status]?.type" effect="plain">
              {{ statusMeta[scope.row.status]?.label || scope.row.status }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="版本" min-width="150">
          <template #default="scope">
            <div class="flex flex-wrap items-center gap-2">
              <span>草稿 r{{ scope.row.revision }}</span>
              <el-tag
                v-if="scope.row.currentVersionNumber"
                type="success"
                effect="plain"
                size="small"
              >
                发布 v{{ scope.row.currentVersionNumber }}
              </el-tag>
              <el-tag v-else type="warning" effect="plain" size="small">
                未发布
              </el-tag>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="更新时间" width="180">
          <template #default="scope">
            {{ formatDate(scope.row.UpdatedAt) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" fixed="right" min-width="420">
          <template #default="scope">
            <el-button
              link
              type="primary"
              :disabled="scope.row.status === 'archived'"
              @click="openEditor(scope.row.ID)"
            >
              <svg-icon icon="lucide:pencil" class="mr-1 h-4 w-4" />
              设计
            </el-button>
            <el-button
              link
              type="success"
              :disabled="scope.row.status === 'archived'"
              @click="publishRow(scope.row)"
            >
              <svg-icon icon="lucide:send" class="mr-1 h-4 w-4" />
              发布
            </el-button>
            <el-button
              link
              :disabled="!scope.row.currentVersionID || scope.row.status === 'archived'"
              @click="openFill(scope.row.ID)"
            >
              <svg-icon icon="lucide:clipboard-pen-line" class="mr-1 h-4 w-4" />
              填写
            </el-button>
            <el-button link @click="openSubmissions(scope.row.ID)">
              <svg-icon icon="lucide:list" class="mr-1 h-4 w-4" />
              记录
            </el-button>
            <el-button
              link
              type="danger"
              :disabled="scope.row.status === 'archived'"
              @click="archiveRow(scope.row)"
            >
              <svg-icon icon="lucide:archive" class="mr-1 h-4 w-4" />
              归档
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
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { formatDate } from '@/utils/format'
import {
  archiveDefinition,
  getDefinitionList,
  publishDefinition
} from '@/plugin/customform/api/form'

defineOptions({
  name: 'CustomFormList'
})

const router = useRouter()
const loading = ref(false)
const tableData = ref([])
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const searchInfo = reactive({
  keyword: '',
  status: ''
})

const statusMeta = {
  draft: { label: '草稿', type: 'warning' },
  published: { label: '已发布', type: 'success' },
  archived: { label: '已归档', type: 'info' }
}

const loadData = async () => {
  loading.value = true
  try {
    const res = await getDefinitionList({
      page: page.value,
      pageSize: pageSize.value,
      keyword: searchInfo.keyword,
      status: searchInfo.status
    })
    if (res.code === 0) {
      tableData.value = res.data.list || []
      total.value = res.data.total || 0
    }
  } finally {
    loading.value = false
  }
}

const onSearch = () => {
  page.value = 1
  loadData()
}

const onReset = () => {
  searchInfo.keyword = ''
  searchInfo.status = ''
  onSearch()
}

const handleCurrentChange = (value) => {
  page.value = value
  loadData()
}

const handleSizeChange = (value) => {
  pageSize.value = value
  page.value = 1
  loadData()
}

const openEditor = (ID) => {
  router.push({
    name: 'customFormEditor',
    query: ID ? { ID } : {}
  })
}

const openFill = (ID) => {
  router.push({
    name: 'customFormFill',
    query: { ID }
  })
}

const openSubmissions = (ID) => {
  router.push({
    name: 'customFormSubmissions',
    query: { ID }
  })
}

const publishRow = async (row) => {
  await ElMessageBox.confirm(
    `将当前草稿 r${row.revision} 发布为新版本，是否继续？`,
    '发布表单',
    { type: 'warning' }
  )
  const res = await publishDefinition({
    ID: row.ID,
    revision: row.revision
  })
  if (res.code === 0) {
    ElMessage.success(`已发布 v${res.data.version}`)
    loadData()
  }
}

const archiveRow = async (row) => {
  await ElMessageBox.confirm(
    '归档后将不能继续编辑或填写，历史提交仍会保留。',
    '归档表单',
    { type: 'warning' }
  )
  const res = await archiveDefinition({
    ID: row.ID,
    revision: row.revision
  })
  if (res.code === 0) {
    ElMessage.success('表单已归档')
    loadData()
  }
}

loadData()
</script>
