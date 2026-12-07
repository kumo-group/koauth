<template>
  <div>
    <div class="kma-search-box">
      <el-form :inline="true" :model="searchInfo" @keyup.enter="onSearch">
        <el-form-item label="关键词">
          <el-input
            v-model="searchInfo.keyword"
            clearable
            placeholder="模板名称或编码"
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
              v-for="item in meta.categories"
              :key="item"
              :label="categoryLabel(item)"
              :value="item"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="通道">
          <el-select
            v-model="searchInfo.channel"
            clearable
            class="w-36"
            placeholder="全部通道"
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
          新建模板
        </el-button>
      </div>

      <el-table v-loading="loading" :data="tableData" row-key="ID">
        <el-table-column label="模板" min-width="220">
          <template #default="scope">
            <div class="font-medium">{{ scope.row.name }}</div>
            <div class="mt-1 text-xs text-muted-foreground">
              {{ scope.row.code }}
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
        <el-table-column label="通道" min-width="180">
          <template #default="scope">
            <el-tag
              v-for="item in parseChannels(scope.row.channels)"
              :key="item"
              class="mr-1"
              size="small"
              type="info"
            >
              {{ channelLabel(item) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column
          label="标题模板"
          prop="titleTpl"
          min-width="200"
          show-overflow-tooltip
        />
        <el-table-column label="状态" width="90">
          <template #default="scope">
            <el-tag :type="scope.row.enabled ? 'success' : 'info'" size="small">
              {{ scope.row.enabled ? '启用' : '停用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="230" fixed="right">
          <template #default="scope">
            <el-button type="primary" link @click="openEditor(scope.row)">
              编辑
            </el-button>
            <el-button type="primary" link @click="openPreview(scope.row)">
              预览
            </el-button>
            <el-button type="primary" link @click="openTest(scope.row)">
              测试
            </el-button>
            <el-button type="danger" link @click="onDelete(scope.row)">
              删除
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

    <TemplateForm
      v-model="editorVisible"
      :record="current"
      :meta="meta"
      @saved="getTableData"
    />

    <TemplateTestForm v-model="testVisible" :record="testRecord" />

    <el-dialog v-model="previewVisible" title="模板渲染预览" width="640px">
      <el-form label-width="80px">
        <el-form-item label="通道">
          <el-select v-model="previewChannel" class="w-40" @change="runPreview">
            <el-option
              v-for="item in meta.channels"
              :key="item"
              :label="channelLabel(item)"
              :value="item"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="标题">
          <div class="w-full break-all font-medium">{{ preview.title }}</div>
        </el-form-item>
        <el-form-item label="正文">
          <div class="w-full whitespace-pre-line break-all text-sm">
            {{ preview.body }}
          </div>
        </el-form-item>
      </el-form>
    </el-dialog>
  </div>
</template>

<script setup>
  import { onMounted, ref } from 'vue'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import { getNotifyMeta } from '@/plugin/notify/api/inbox'
  import {
    deleteTemplate,
    getTemplateList,
    previewTemplate
  } from '@/plugin/notify/api/template'
  import TemplateForm from '@/plugin/notify/form/template.vue'
  import TemplateTestForm from '@/plugin/notify/form/template-test.vue'
  import {
    categoryLabel,
    channelLabel,
    parseChannels
  } from '@/plugin/notify/utils/labels'

  defineOptions({ name: 'NotifyTemplate' })

  const loading = ref(false)
  const tableData = ref([])
  const total = ref(0)
  const page = ref(1)
  const pageSize = ref(10)
  const searchInfo = ref({ keyword: '', category: '', channel: '' })
  const meta = ref({
    categories: [],
    channels: [],
    webhookProviders: [],
    smsProviders: []
  })

  const editorVisible = ref(false)
  const current = ref(null)

  const testVisible = ref(false)
  const testRecord = ref(null)

  const previewVisible = ref(false)
  const previewChannel = ref('inapp')
  const previewCode = ref('')
  const preview = ref({ title: '', body: '' })

  const getTableData = async () => {
    loading.value = true
    try {
      const res = await getTemplateList({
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
    searchInfo.value = { keyword: '', category: '', channel: '' }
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

  const openTest = (row) => {
    testRecord.value = { ...row }
    testVisible.value = true
  }

  const runPreview = async () => {
    const res = await previewTemplate({
      code: previewCode.value,
      channel: previewChannel.value
    })
    if (res.code === 0) {
      preview.value = res.data
    }
  }

  const openPreview = async (row) => {
    previewCode.value = row.code
    previewChannel.value = parseChannels(row.channels)[0] || 'inapp'
    previewVisible.value = true
    await runPreview()
  }

  const onDelete = async (row) => {
    await ElMessageBox.confirm(
      `删除模板「${row.name}」后，引用该模板的业务将无法再发送消息，确定删除吗？`,
      '提示',
      { type: 'warning' }
    )
    const res = await deleteTemplate({ ID: row.ID })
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
