<template>
  <div class="flex h-[calc(100vh-130px)] min-h-[640px] flex-col">
    <div class="kma-search-box mb-3 pb-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex min-w-0 items-center gap-3">
          <el-button title="返回定义详情" circle @click="goBack">
            <svg-icon icon="lucide:arrow-left" class="h-4 w-4" />
          </el-button>
          <div class="min-w-0">
            <div class="truncate text-base font-medium">{{ flow.name || '流程设计' }}</div>
            <div class="mt-1 truncate text-xs text-[var(--el-text-color-secondary)]">{{ flow.uuid || route.params.uuid }}</div>
          </div>
        </div>
        <el-tag type="warning" effect="plain">当前编辑草稿</el-tag>
      </div>
      <el-alert
        v-if="route.query.focusNode"
        class="mt-3"
        type="warning"
        :closable="false"
        :title="`已定位发布校验问题节点：${route.query.focusNode}`"
      />
    </div>
    <el-skeleton v-if="loading" :rows="10" animated />
    <el-result
      v-else-if="!canEditDefinition"
      icon="warning"
      title="无权编辑该流程"
      :sub-title="error || '当前角色只有查看权限，不能修改流程草稿'"
    >
      <template #extra>
        <el-button type="primary" @click="goBack">返回定义详情</el-button>
      </template>
    </el-result>
    <div v-else class="min-h-0 flex-1">
      <FlowGraph
        v-if="canEditDefinition"
        :flowUUID="route.params.uuid"
        :template-key="templateKey"
        :focus-node="focusNode"
      />
    </div>
  </div>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useBtnAuth } from '@/utils/btnAuth'
import { findFlow } from '@/plugin/flow/api/flow'
import FlowGraph from '@/plugin/flow/view/components/graph.vue'

defineOptions({ name: 'FlowDefinitionDesigner' })

const route = useRoute()
const router = useRouter()
const btnAuth = useBtnAuth()
const flow = ref({})
const permissions = reactive({ canStart: false, canView: false, canEdit: false, canManage: false })
const loading = ref(true)
const error = ref('')
const templateKey = computed(() => typeof route.query.template === 'string' ? route.query.template : '')
const focusNode = computed(() => typeof route.query.focusNode === 'string' ? route.query.focusNode : '')
const canEditDefinition = computed(() => Boolean(btnAuth.flowEdit && permissions.canEdit))

const load = async () => {
  try {
    const res = await findFlow({ uuid: route.params.uuid })
    if (res.code !== 0) {
      error.value = res.msg || '无权编辑该流程'
      return
    }
    flow.value = res.data?.reflow || {}
    Object.assign(permissions, res.data?.permissions || {})
  } finally {
    loading.value = false
  }
}
const goBack = () => router.push({
  name: 'flowDefinitionDetail',
  params: { uuid: route.params.uuid },
  state: { flowDefinitionTab: 'design' }
})

load()
</script>
