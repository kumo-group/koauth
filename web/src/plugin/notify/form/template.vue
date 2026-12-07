<template>
  <el-drawer
    v-model="visible"
    :title="isEdit ? '编辑消息模板' : '新建消息模板'"
    size="640px"
    destroy-on-close
  >
    <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
      <el-form-item label="模板编码" prop="code">
        <el-input
          v-model="form.code"
          :disabled="isEdit"
          placeholder="业务方引用的稳定标识，如 flow_task_assigned"
        />
      </el-form-item>
      <el-form-item label="模板名称" prop="name">
        <el-input v-model="form.name" placeholder="给运营看的名称" />
      </el-form-item>
      <el-form-item label="消息分类" prop="category">
        <el-select v-model="form.category" class="w-full">
          <el-option
            v-for="item in meta.categories"
            :key="item"
            :label="categoryLabel(item)"
            :value="item"
          />
        </el-select>
      </el-form-item>
      <el-form-item label="允许通道" prop="channels">
        <el-select
          v-model="form.channels"
          multiple
          class="w-full"
          placeholder="不选则默认只走站内信"
        >
          <el-option
            v-for="item in meta.channels"
            :key="item"
            :label="channelLabel(item)"
            :value="item"
          />
        </el-select>
      </el-form-item>
      <el-form-item label="标题模板" prop="titleTpl">
        <el-input
          v-model="form.titleTpl"
          placeholder="支持 {{.varName}} 变量"
        />
      </el-form-item>
      <el-form-item label="正文模板">
        <el-input
          v-model="form.bodyTpl"
          type="textarea"
          :rows="5"
          placeholder="支持 {{.varName}} 变量。邮件通道会按 HTML 渲染并自动转义变量"
        />
      </el-form-item>

      <el-form-item label="变量声明">
        <div class="w-full">
          <div
            v-for="(item, index) in form.vars"
            :key="index"
            class="mb-2 flex items-center gap-2"
          >
            <el-input v-model="item.name" class="w-32" placeholder="变量名" />
            <el-input v-model="item.label" class="w-32" placeholder="说明" />
            <el-input
              v-model="item.example"
              class="flex-1"
              placeholder="示例值"
            />
            <el-checkbox v-model="item.required">必填</el-checkbox>
            <el-button type="danger" link @click="removeVar(index)">
              <svg-icon icon="lucide:trash-2" class="h-4 w-4" />
            </el-button>
          </div>
          <el-button @click="addVar">
            <svg-icon icon="lucide:plus" class="mr-1 h-4 w-4" />
            添加变量
          </el-button>
          <div class="mt-2 text-xs text-muted-foreground">
            标记为必填的变量在发送时缺失会直接报错，而不是渲染出空洞正文。
          </div>
        </div>
      </el-form-item>

      <el-form-item label="模板说明">
        <el-input
          v-model="form.description"
          placeholder="这个模板用在什么场景"
        />
      </el-form-item>
      <el-form-item label="启用">
        <el-switch v-model="form.enabled" />
      </el-form-item>

      <el-form-item label="渲染预览">
        <div class="w-full">
          <el-button @click="onPreview">
            <svg-icon icon="lucide:eye" class="mr-1 h-4 w-4" />
            用示例值预览
          </el-button>
          <div
            v-if="preview.title"
            class="mt-3 rounded border border-gray-200 p-3"
          >
            <div class="font-medium">{{ preview.title }}</div>
            <div
              class="mt-2 whitespace-pre-line break-all text-sm text-muted-foreground"
            >
              {{ preview.body }}
            </div>
          </div>
        </div>
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" :loading="saving" @click="onSubmit"
        >保存</el-button
      >
    </template>
  </el-drawer>
</template>

<script setup>
  import { computed, ref, watch } from 'vue'
  import { ElMessage } from 'element-plus'
  import {
    createTemplate,
    previewTemplate,
    updateTemplate
  } from '@/plugin/notify/api/template'
  import {
    categoryLabel,
    channelLabel,
    parseChannels
  } from '@/plugin/notify/utils/labels'

  defineOptions({ name: 'NotifyTemplateForm' })

  const props = defineProps({
    record: {
      type: Object,
      default: null
    },
    meta: {
      type: Object,
      default: () => ({ categories: [], channels: [] })
    }
  })
  const emit = defineEmits(['saved'])

  const visible = defineModel({ type: Boolean, default: false })

  const formRef = ref(null)
  const saving = ref(false)
  const preview = ref({ title: '', body: '' })

  const emptyForm = () => ({
    ID: 0,
    code: '',
    name: '',
    category: 'system',
    channels: ['inapp'],
    titleTpl: '',
    bodyTpl: '',
    vars: [],
    description: '',
    enabled: true,
    version: 0
  })

  const form = ref(emptyForm())

  const isEdit = computed(() => form.value.ID > 0)

  const rules = {
    code: [{ required: true, message: '请填写模板编码', trigger: 'blur' }],
    name: [{ required: true, message: '请填写模板名称', trigger: 'blur' }],
    category: [
      { required: true, message: '请选择消息分类', trigger: 'change' }
    ],
    titleTpl: [{ required: true, message: '请填写标题模板', trigger: 'blur' }]
  }

  const parseVars = (value) => {
    if (Array.isArray(value)) return value.map((item) => ({ ...item }))
    if (typeof value !== 'string' || value.trim() === '') return []
    try {
      const parsed = JSON.parse(value)
      return Array.isArray(parsed) ? parsed : []
    } catch {
      return []
    }
  }

  watch(visible, (opened) => {
    if (!opened) return
    preview.value = { title: '', body: '' }
    if (props.record) {
      form.value = {
        ...emptyForm(),
        ...props.record,
        channels: parseChannels(props.record.channels),
        vars: parseVars(props.record.vars)
      }
      return
    }
    form.value = emptyForm()
  })

  const addVar = () => {
    form.value.vars.push({
      name: '',
      label: '',
      type: 'string',
      required: false,
      example: ''
    })
  }

  const removeVar = (index) => {
    form.value.vars.splice(index, 1)
  }

  const exampleVars = () => {
    const result = {}
    form.value.vars.forEach((item) => {
      if (!item.name) return
      result[item.name] = item.example || `{${item.name}}`
    })
    return result
  }

  const onPreview = async () => {
    const res = await previewTemplate({
      titleTpl: form.value.titleTpl,
      bodyTpl: form.value.bodyTpl,
      channel: form.value.channels[0] || 'inapp',
      vars: exampleVars()
    })
    if (res.code === 0) {
      preview.value = res.data
    }
  }

  const onSubmit = async () => {
    await formRef.value.validate()
    saving.value = true
    try {
      const payload = {
        ...form.value,
        vars: form.value.vars.filter((item) => item.name)
      }
      const res = isEdit.value
        ? await updateTemplate(payload)
        : await createTemplate(payload)
      if (res.code === 0) {
        ElMessage.success('保存成功')
        visible.value = false
        emit('saved')
      }
    } finally {
      saving.value = false
    }
  }
</script>
