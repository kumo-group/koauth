<template>
  <div class="kma-form-box">
    <div class="mb-4 flex flex-wrap items-start justify-between gap-3">
      <div>
        <div class="text-lg font-semibold">
          {{ form.ID ? `设计表单 · ${form.name}` : '新建自定义表单' }}
        </div>
        <div v-if="form.ID" class="mt-1 text-sm text-muted-foreground">
          草稿 r{{ form.revision }}
          <span v-if="form.currentVersionNumber">
            · 当前发布 v{{ form.currentVersionNumber }}
          </span>
        </div>
      </div>
      <div class="flex flex-wrap gap-2">
        <el-button @click="back">
          <svg-icon icon="lucide:arrow-left" class="mr-1 h-4 w-4" />
          返回
        </el-button>
        <el-button :disabled="!form.ID" @click="openVersions">
          <svg-icon icon="lucide:history" class="mr-1 h-4 w-4" />
          版本
        </el-button>
        <el-button @click="openPreview">
          <svg-icon icon="lucide:eye" class="mr-1 h-4 w-4" />
          预览
        </el-button>
        <el-button type="primary" :loading="saving" @click="saveDraft">
          <svg-icon icon="lucide:save" class="mr-1 h-4 w-4" />
          保存草稿
        </el-button>
        <el-button
          type="success"
          :loading="publishing"
          @click="publishCurrent"
        >
          <svg-icon icon="lucide:send" class="mr-1 h-4 w-4" />
          保存并发布
        </el-button>
      </div>
    </div>

    <el-form
      ref="basicFormRef"
      :model="form"
      :rules="basicRules"
      label-position="top"
      class="mb-4"
    >
      <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
        <el-form-item label="表单名称" prop="name">
          <el-input
            v-model="form.name"
            maxlength="120"
            show-word-limit
            placeholder="例如：设备巡检登记"
          />
        </el-form-item>
        <el-form-item label="表单编码" prop="code">
          <el-input
            v-model="form.code"
            :disabled="Boolean(form.ID)"
            maxlength="64"
            placeholder="例如 device_inspection"
          />
        </el-form-item>
      </div>
      <el-form-item label="表单说明">
        <el-input
          v-model="form.description"
          type="textarea"
          :rows="2"
          maxlength="500"
          show-word-limit
          placeholder="说明填写目的和适用范围"
        />
      </el-form-item>
    </el-form>

    <fc-designer
      ref="designerRef"
      :config="designerConfig"
      height="calc(100vh - 350px)"
    />

    <el-dialog
      v-model="previewVisible"
      title="表单预览"
      width="min(760px, 92vw)"
      destroy-on-close
    >
      <form-create
        v-model:api="previewApi"
        :rule="previewRules"
        :option="previewOptions"
      />
    </el-dialog>

    <el-drawer
      v-model="versionsVisible"
      title="发布版本"
      size="560"
      destroy-on-close
    >
      <el-table v-loading="versionsLoading" :data="versions" row-key="ID">
        <el-table-column label="版本" width="90">
          <template #default="scope">v{{ scope.row.version }}</template>
        </el-table-column>
        <el-table-column label="来源草稿" width="110">
          <template #default="scope">r{{ scope.row.sourceRevision }}</template>
        </el-table-column>
        <el-table-column label="发布时间" min-width="170">
          <template #default="scope">{{ formatDate(scope.row.publishedAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="120">
          <template #default="scope">
            <el-tag
              v-if="scope.row.ID === form.currentVersionID"
              type="success"
              effect="plain"
            >
              当前版本
            </el-tag>
            <el-button
              v-else
              link
              type="primary"
              @click="activate(scope.row)"
            >
              切换到此版本
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-drawer>
  </div>
</template>

<script setup>
import { nextTick, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import FcDesigner from '@form-create/designer'
import { formatDate } from '@/utils/format'
import {
  activateVersion,
  createDefinition,
  getDefinition,
  getVersionList,
  publishDefinition,
  updateDefinition
} from '@/plugin/customform/api/form'
import { cloneSchemaValue } from '@/plugin/customform/utils/schema'

defineOptions({
  name: 'CustomFormEditor'
})

const route = useRoute()
const router = useRouter()
const basicFormRef = ref()
const designerRef = ref()
const saving = ref(false)
const publishing = ref(false)
const previewVisible = ref(false)
const previewRules = ref([])
const previewOptions = ref({})
const previewApi = ref()
const versionsVisible = ref(false)
const versionsLoading = ref(false)
const versions = ref([])

const form = reactive({
  ID: 0,
  name: '',
  code: '',
  description: '',
  revision: 0,
  status: 'draft',
  currentVersionID: 0,
  currentVersionNumber: 0
})

const basicRules = {
  name: [
    { required: true, message: '请输入表单名称', trigger: 'blur' },
    { min: 1, max: 120, message: '表单名称不能超过120个字符', trigger: 'blur' }
  ],
  code: [
    { required: true, message: '请输入表单编码', trigger: 'blur' },
    {
      pattern: /^[a-z][a-z0-9_-]{1,63}$/,
      message: '以小写字母开头，只能包含小写字母、数字、下划线和短横线',
      trigger: 'blur'
    }
  ]
}

const designerConfig = {
  fieldReadonly: false,
  useTemplate: false
}

const designerSnapshot = () => ({
  schema: cloneSchemaValue(designerRef.value?.getRule?.() || [], []),
  options: cloneSchemaValue(designerRef.value?.getOption?.() || {}, {})
})

const applyDefinition = async (definition) => {
  Object.assign(form, {
    ID: definition.ID,
    name: definition.name,
    code: definition.code,
    description: definition.description || '',
    revision: definition.revision,
    status: definition.status,
    currentVersionID: definition.currentVersionID,
    currentVersionNumber: definition.currentVersionNumber
  })
  await nextTick()
  designerRef.value?.setRule?.(cloneSchemaValue(definition.draftSchema, []))
  designerRef.value?.setOption?.(cloneSchemaValue(definition.draftOptions, {}))
}

const loadDefinition = async () => {
  const ID = Number(route.query.ID)
  if (!ID) {
    return
  }
  const res = await getDefinition({ ID })
  if (res.code === 0) {
    await applyDefinition(res.data)
  }
}

const saveDraft = async ({ silent = false } = {}) => {
  await basicFormRef.value.validate()
  const snapshot = designerSnapshot()
  saving.value = true
  try {
    const payload = {
      ID: form.ID,
      revision: form.revision,
      name: form.name,
      code: form.code,
      description: form.description,
      schema: snapshot.schema,
      options: snapshot.options
    }
    const res = form.ID
      ? await updateDefinition(payload)
      : await createDefinition(payload)
    if (res.code !== 0) {
      return false
    }
    await applyDefinition(res.data)
    if (!route.query.ID) {
      await router.replace({
        name: 'customFormEditor',
        query: { ID: form.ID }
      })
    }
    if (!silent) {
      ElMessage.success('草稿已保存')
    }
    return true
  } finally {
    saving.value = false
  }
}

const publishCurrent = async () => {
  publishing.value = true
  try {
    const saved = await saveDraft({ silent: true })
    if (!saved) {
      return
    }
    await ElMessageBox.confirm(
      `将草稿 r${form.revision} 发布为不可变版本，是否继续？`,
      '发布表单',
      { type: 'warning' }
    )
    const res = await publishDefinition({
      ID: form.ID,
      revision: form.revision
    })
    if (res.code === 0) {
      ElMessage.success(`已发布 v${res.data.version}`)
      await loadDefinition()
    }
  } finally {
    publishing.value = false
  }
}

const openPreview = () => {
  const snapshot = designerSnapshot()
  previewRules.value = snapshot.schema
  previewOptions.value = {
    ...snapshot.options,
    submitBtn: false,
    resetBtn: false
  }
  previewVisible.value = true
}

const openVersions = async () => {
  versionsVisible.value = true
  versionsLoading.value = true
  try {
    const res = await getVersionList({ ID: form.ID })
    if (res.code === 0) {
      versions.value = res.data || []
    }
  } finally {
    versionsLoading.value = false
  }
}

const activate = async (version) => {
  await ElMessageBox.confirm(
    `将当前填写版本切换为 v${version.version}，历史提交不会改变。`,
    '切换版本',
    { type: 'warning' }
  )
  const res = await activateVersion({
    ID: form.ID,
    versionID: version.ID
  })
  if (res.code === 0) {
    ElMessage.success(`已切换到 v${version.version}`)
    await applyDefinition(res.data)
    await openVersions()
  }
}

const back = () => router.push({ name: 'customFormList' })

loadDefinition()
</script>
