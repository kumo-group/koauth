<template>
  <div>
    <div class="kma-search-box pb-4">
      <el-form :inline="true" :model="filters" @keyup.enter="applyFilters">
        <el-form-item label="关键字">
          <el-input v-model="filters.keyword" clearable placeholder="名称、编码或说明" />
        </el-form-item>
        <el-form-item label="分类">
          <el-select v-model="filters.category" class="w-44" clearable>
            <el-option v-for="category in categories" :key="category" :label="category" :value="category" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="applyFilters">
            <svg-icon icon="lucide:search" class="mr-1 h-4 w-4" />
            查询
          </el-button>
          <el-button @click="reset">
            <svg-icon icon="lucide:rotate-ccw" class="mr-1 h-4 w-4" />
            重置
          </el-button>
        </el-form-item>
      </el-form>
    </div>

    <div class="kma-table-box">
      <div class="mb-4 flex items-center justify-between gap-3">
        <div>
          <div class="text-base font-medium text-[var(--el-text-color-primary)]">可发起流程</div>
          <div class="mt-1 text-sm text-[var(--el-text-color-secondary)]">仅展示当前角色已获发起授权且已启用的发布版本</div>
        </div>
        <el-button :loading="loading" title="刷新" circle @click="load">
          <svg-icon icon="lucide:refresh-cw" class="h-4 w-4" />
        </el-button>
      </div>
      <el-alert v-if="error" class="mb-4" type="error" :closable="false" :title="error" />
      <el-skeleton v-if="loading && !loaded" :rows="7" animated />
      <el-empty v-else-if="!filtered.length" description="没有可发起的流程" />
      <el-table v-else :data="filtered" row-key="uuid">
        <el-table-column label="流程" min-width="220">
          <template #default="{ row }">
            <div class="font-medium">{{ row.name }}</div>
            <div class="mt-1 text-xs text-[var(--el-text-color-secondary)]">{{ row.code || row.uuid }}</div>
          </template>
        </el-table-column>
        <el-table-column label="分类" prop="category" width="150">
          <template #default="{ row }">{{ row.category || '未分类' }}</template>
        </el-table-column>
        <el-table-column label="说明" prop="description" min-width="280" show-overflow-tooltip>
          <template #default="{ row }">{{ row.description || '暂无说明' }}</template>
        </el-table-column>
        <el-table-column label="发布版本" width="110" align="center">
          <template #default="{ row }">v{{ row.versionNumber }}</template>
        </el-table-column>
        <el-table-column label="默认处理时限" width="130" align="center">
          <template #default="{ row }">{{ formatTimeout(row.defaultTimeoutMinutes) }}</template>
        </el-table-column>
        <el-table-column label="最近发布时间" width="180">
          <template #default="{ row }">{{ formatFlowTime(row.publishedAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" fixed="right" width="110" align="right">
          <template #default="{ row }">
            <el-button type="primary" @click="startRef.open(row)">
              <svg-icon icon="lucide:play" class="mr-1 h-4 w-4" />
              发起
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <StartWork ref="startRef" @started="handleStarted" />
  </div>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { getStartableList } from '@/plugin/flow/api/work'
import { formatFlowTime } from '@/plugin/flow/utils/labels'
import StartWork from '@/plugin/flow/form/startWork.vue'

defineOptions({ name: 'FlowStart' })

const router = useRouter()
const startRef = ref()
const loading = ref(false)
const loaded = ref(false)
const error = ref('')
const list = ref([])
const filters = reactive({ keyword: '', category: '' })

const categories = computed(() => Array.from(new Set(
  list.value.map((item) => item.category || '未分类')
)).sort((a, b) => a.localeCompare(b, 'zh-CN')))

const filtered = computed(() => {
  const keyword = filters.keyword.trim().toLowerCase()
  return list.value.filter((item) => {
    const category = item.category || '未分类'
    if (filters.category && category !== filters.category) return false
    if (!keyword) return true
    return `${item.name} ${item.code} ${item.description}`.toLowerCase().includes(keyword)
  })
})

const load = async () => {
  loading.value = true
  error.value = ''
  try {
    const res = await getStartableList()
    if (res.code !== 0) {
      error.value = res.msg || '可发起流程加载失败'
      return
    }
    list.value = res.data || []
    loaded.value = true
  } catch (loadError) {
    error.value = loadError?.message || '可发起流程加载失败'
  } finally {
    loading.value = false
  }
}

const applyFilters = () => {}
const reset = () => Object.assign(filters, { keyword: '', category: '' })
const formatTimeout = (value) => {
  const minutes = Number(value)
  if (!Number.isFinite(minutes) || minutes <= 0) return '未设置'
  if (minutes % 1440 === 0) return `${minutes / 1440} 天`
  if (minutes % 60 === 0) return `${minutes / 60} 小时`
  return `${minutes} 分钟`
}
const handleStarted = (work) => {
  router.push({ name: 'flowWorkDetail', params: { workUUID: work.workUUID } })
}

load()
</script>
