<template>
  <div class="kma-table-box">
    <div class="flex flex-wrap items-start justify-between gap-4 border-b border-border pb-5">
      <div class="max-w-3xl">
        <div class="flex items-center gap-2">
          <svg-icon icon="lucide:book-open" class="h-6 w-6 text-primary" />
          <h1 class="text-xl font-semibold text-base-text">Dataset 数据集使用说明</h1>
        </div>
        <p class="mt-2 leading-6 text-muted-foreground">
          Dataset 是 Dashboard、报表和导出能力的统一数据访问层，负责把数据库表或只读 SQL 转换为稳定、可授权、可审计的数据契约。
        </p>
      </div>
      <div class="flex flex-wrap gap-2">
        <el-button @click="openDatasetList">
          <svg-icon icon="lucide:list" class="mr-1 h-4 w-4" />
          数据集列表
        </el-button>
        <el-button type="primary" @click="createDataset">
          <svg-icon icon="lucide:plus" class="mr-1 h-4 w-4" />
          新建数据集
        </el-button>
      </div>
    </div>

    <div class="py-5">
      <el-alert type="info" :closable="false" show-icon>
        <template #title>
          Dataset 复用 KMA 已初始化的 GORM 连接，不维护数据库地址、账号、密码或连接池。
        </template>
      </el-alert>
    </div>

    <el-tabs v-model="activeTab">
      <el-tab-pane label="操作流程" name="workflow">
        <div class="pt-4">
          <div class="mb-4">
            <h2 class="text-lg font-semibold text-base-text">从草稿到发布</h2>
            <p class="mt-1 text-muted-foreground">按顺序完成配置和验证，发布后的版本才会对消费者可见。</p>
          </div>
          <ol class="overflow-hidden rounded border border-border">
            <li
              v-for="(step, index) in workflowSteps"
              :key="step.key"
              class="grid gap-3 border-b border-border p-4 last:border-b-0 md:grid-cols-[3rem_12rem_1fr_15rem] md:items-center"
            >
              <div class="flex h-9 w-9 items-center justify-center rounded-full bg-primary text-sm font-semibold text-white">
                {{ index + 1 }}
              </div>
              <div class="font-medium text-base-text">{{ step.title }}</div>
              <div class="leading-6 text-muted-foreground">{{ step.description }}</div>
              <div class="flex items-start gap-2 text-sm text-base-text">
                <svg-icon icon="lucide:check-circle-2" class="mt-0.5 h-4 w-4 shrink-0 text-success" />
                <span>{{ step.result }}</span>
              </div>
            </li>
          </ol>
        </div>
      </el-tab-pane>

      <el-tab-pane label="类型与能力" name="types">
        <div class="space-y-6 pt-4">
          <section>
            <h2 class="mb-3 text-lg font-semibold text-base-text">如何选择类型</h2>
            <el-table :data="datasetTypes" border>
              <el-table-column label="类型" prop="name" min-width="150" />
              <el-table-column label="适用场景" min-width="220">
                <template #default="scope">
                  <div class="flex flex-wrap gap-2">
                    <el-tag v-for="item in scope.row.bestFor" :key="item" effect="plain">{{ item }}</el-tag>
                  </div>
                </template>
              </el-table-column>
              <el-table-column label="主要配置" prop="configuration" min-width="220" />
              <el-table-column label="当前限制" min-width="280">
                <template #default="scope">
                  <ul class="space-y-1">
                    <li v-for="item in scope.row.limitations" :key="item" class="flex gap-2">
                      <span class="text-warning">•</span>
                      <span>{{ item }}</span>
                    </li>
                  </ul>
                </template>
              </el-table-column>
            </el-table>
          </section>

          <section>
            <h2 class="mb-3 text-lg font-semibold text-base-text">第一阶段能力矩阵</h2>
            <el-table :data="capabilityMatrix" border>
              <el-table-column label="类型" prop="type" min-width="100" />
              <el-table-column v-for="column in capabilityColumns" :key="column.key" :label="column.label" min-width="110" align="center">
                <template #default="scope">
                  <svg-icon
                    :icon="scope.row[column.key] ? 'lucide:check' : 'lucide:minus'"
                    :class="scope.row[column.key] ? 'h-4 w-4 text-success' : 'h-4 w-4 text-muted-foreground'"
                  />
                </template>
              </el-table-column>
            </el-table>
            <p class="mt-3 text-sm text-muted-foreground">
              SQL 的分页、过滤、排序和聚合应直接写入数据集 SQL；上层消费者必须以 Describe 返回的 capabilities 为准。
            </p>
          </section>
        </div>
      </el-tab-pane>

      <el-tab-pane label="消费方式" name="consumers">
        <div class="space-y-6 pt-4">
          <section>
            <h2 class="mb-3 text-lg font-semibold text-base-text">标准调用顺序</h2>
            <el-steps :active="4" finish-status="success" simple>
              <el-step title="选择 Dataset Code" />
              <el-step title="Describe 获取契约" />
              <el-step title="按能力构建查询" />
              <el-step title="Execute 获取结果" />
            </el-steps>
          </section>

          <section>
            <h2 class="mb-3 text-lg font-semibold text-base-text">下游模块职责</h2>
            <el-table :data="consumerModules" border>
              <el-table-column label="消费者" prop="name" min-width="130" />
              <el-table-column label="用途" prop="purpose" min-width="260" />
              <el-table-column label="接入约定" prop="binding" min-width="320" />
            </el-table>
          </section>

          <el-alert type="success" :closable="false" show-icon>
            <template #title>
              Dashboard、报表和导出只依赖 Dataset Contract，不应直接查询 GORM、来源表或 Dataset 持久化模型。
            </template>
          </el-alert>
        </div>
      </el-tab-pane>

      <el-tab-pane label="安全边界" name="security">
        <div class="pt-4">
          <h2 class="mb-3 text-lg font-semibold text-base-text">必须遵守的边界</h2>
          <ul class="overflow-hidden rounded border border-border">
            <li
              v-for="(rule, index) in safetyRules"
              :key="rule"
              class="flex gap-3 border-b border-border p-4 last:border-b-0"
            >
              <div class="flex h-7 w-7 shrink-0 items-center justify-center rounded bg-muted text-sm font-semibold text-base-text">
                {{ index + 1 }}
              </div>
              <span class="leading-7 text-base-text">{{ rule }}</span>
            </li>
          </ul>
        </div>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup>
  import { ref } from 'vue'
  import { useRouter } from 'vue-router'
  import {
    capabilityMatrix,
    consumerModules,
    datasetTypes,
    safetyRules,
    workflowSteps
  } from '@/plugin/dataset/utils/guide'

  defineOptions({ name: 'DatasetGuide' })

  const router = useRouter()
  const activeTab = ref('workflow')
  const capabilityColumns = [
    { key: 'detail', label: '明细' },
    { key: 'parameters', label: '参数' },
    { key: 'pagination', label: '分页' },
    { key: 'filter', label: '过滤' },
    { key: 'sort', label: '排序' },
    { key: 'aggregate', label: '聚合' },
    { key: 'dataScope', label: 'DataScope' }
  ]

  const openDatasetList = () => router.push({ name: 'dataset' })
  const createDataset = () => router.push({ name: 'datasetEditor' })
</script>
