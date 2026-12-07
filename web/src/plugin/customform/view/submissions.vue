<template>
  <div>
    <div class="kma-search-box">
      <div class="flex flex-wrap items-start justify-between gap-3 pb-4">
        <div>
          <div class="text-lg font-semibold">{{ definition.name || '提交记录' }}</div>
          <div class="mt-1 font-mono text-sm text-muted-foreground">
            {{ definition.code }}
          </div>
        </div>
        <div class="flex gap-2">
          <el-button @click="back">
            <svg-icon icon="lucide:arrow-left" class="mr-1 h-4 w-4" />
            返回
          </el-button>
          <el-button :loading="exporting" @click="downloadCSV">
            <svg-icon icon="lucide:download" class="mr-1 h-4 w-4" />
            导出 CSV
          </el-button>
          <el-button
            type="primary"
            :disabled="!definition.currentVersionID || definition.status === 'archived'"
            @click="openFill"
          >
            <svg-icon icon="lucide:clipboard-pen-line" class="mr-1 h-4 w-4" />
            填写表单
          </el-button>
        </div>
      </div>
    </div>

    <div class="kma-table-box">
      <el-table v-loading="loading" :data="tableData" row-key="ID">
        <el-table-column label="提交ID" prop="ID" width="100" />
        <el-table-column label="版本" width="90">
          <template #default="scope">v{{ scope.row.versionNumber }}</template>
        </el-table-column>
        <el-table-column label="提交内容" min-width="300" show-overflow-tooltip>
          <template #default="scope">{{ submissionSummary(scope.row.data) }}</template>
        </el-table-column>
        <el-table-column label="提交人ID" prop="createdBy" width="110" />
        <el-table-column label="提交时间" width="180">
          <template #default="scope">{{ formatDate(scope.row.CreatedAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="scope">
            <el-button link type="primary" @click="openDetail(scope.row)">
              <svg-icon icon="lucide:eye" class="mr-1 h-4 w-4" />
              详情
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

    <el-drawer
      v-model="detailVisible"
      title="提交详情"
      size="560"
      destroy-on-close
    >
      <el-descriptions :column="1" border>
        <el-descriptions-item label="提交ID">{{ detail.ID }}</el-descriptions-item>
        <el-descriptions-item label="版本">v{{ detail.versionNumber }}</el-descriptions-item>
        <el-descriptions-item label="提交人ID">{{ detail.createdBy }}</el-descriptions-item>
        <el-descriptions-item label="提交时间">{{ formatDate(detail.CreatedAt) }}</el-descriptions-item>
      </el-descriptions>
      <el-table :data="detailFields" class="mt-4" border>
        <el-table-column label="字段" prop="key" min-width="160" />
        <el-table-column label="值" min-width="240">
          <template #default="scope">{{ formatSubmissionValue(scope.row.value) }}</template>
        </el-table-column>
      </el-table>
    </el-drawer>
  </div>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { formatDate } from '@/utils/format'
import {
  exportSubmissions,
  getDefinition,
  getSubmission,
  getSubmissionList
} from '@/plugin/customform/api/form'
import {
  formatSubmissionValue,
  parseSchemaValue
} from '@/plugin/customform/utils/schema'

defineOptions({
  name: 'CustomFormSubmissions'
})

const route = useRoute()
const router = useRouter()
const formID = Number(route.query.ID)
const definition = reactive({})
const loading = ref(false)
const exporting = ref(false)
const tableData = ref([])
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const detailVisible = ref(false)
const detail = reactive({})
const detailFields = computed(() => Object.entries(parseSchemaValue(detail.data, {})).map(([key, value]) => ({ key, value })))

const loadDefinition = async () => {
  const res = await getDefinition({ ID: formID })
  if (res.code === 0) {
    Object.assign(definition, res.data)
  }
}

const loadData = async () => {
  loading.value = true
  try {
    const res = await getSubmissionList({
      formID,
      page: page.value,
      pageSize: pageSize.value
    })
    if (res.code === 0) {
      tableData.value = res.data.list || []
      total.value = res.data.total || 0
    }
  } finally {
    loading.value = false
  }
}

const submissionSummary = (data) => {
  const values = Object.values(parseSchemaValue(data, {}))
  if (values.length === 0) {
    return '空提交'
  }
  return values.slice(0, 4).map(formatSubmissionValue).join(' · ')
}

const openDetail = async (row) => {
  const res = await getSubmission({
    ID: row.ID,
    formID
  })
  if (res.code === 0) {
    Object.keys(detail).forEach((key) => delete detail[key])
    Object.assign(detail, res.data)
    detailVisible.value = true
  }
}

const downloadCSV = async () => {
  exporting.value = true
  try {
    const response = await exportSubmissions({ ID: formID })
    const blob = response.data instanceof Blob
      ? response.data
      : new Blob([response.data], { type: 'text/csv;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const anchor = document.createElement('a')
    anchor.href = url
    anchor.download = `${definition.code || 'form'}-submissions.csv`
    document.body.appendChild(anchor)
    anchor.click()
    anchor.remove()
    window.setTimeout(() => URL.revokeObjectURL(url), 0)
    ElMessage.success('导出完成')
  } finally {
    exporting.value = false
  }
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

const openFill = () => router.push({ name: 'customFormFill', query: { ID: formID } })
const back = () => router.push({ name: 'customFormList' })

loadDefinition()
loadData()
</script>
