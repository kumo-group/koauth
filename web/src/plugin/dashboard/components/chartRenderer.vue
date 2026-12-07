<template>
  <div class="chart-renderer">
    <el-skeleton v-if="loading" :rows="5" animated />
    <div v-else-if="error" class="chart-state chart-error">
      <svg-icon icon="lucide:circle-alert" class="h-8 w-8" />
      <span>{{ error }}</span>
    </div>
    <el-empty v-else-if="!rows.length" description="暂无数据" :image-size="64" />
    <div v-else-if="panel.chartType === 'stat'" class="stat-value">
      <span class="stat-number">{{ statValue }}</span>
      <span class="stat-label">{{ statLabel }}</span>
    </div>
    <el-table
      v-else-if="panel.chartType === 'table'"
      :data="rows"
      :max-height="tableHeight"
      stripe
    >
      <el-table-column
        v-for="column in tableColumns"
        :key="column.name"
        :prop="column.name"
        :label="column.label || column.name"
        :fixed="column.fixed"
        :width="column.width"
        :min-width="column.minWidth"
        show-overflow-tooltip
      />
    </el-table>
    <VChart v-else class="chart-canvas" :option="options" autoresize />
  </div>
</template>

<script setup>
  import { computed } from 'vue'
  import VChart from 'vue-echarts'
  import { use } from 'echarts/core'
  import { CanvasRenderer } from 'echarts/renderers'
  import { BarChart, LineChart, PieChart, ScatterChart } from 'echarts/charts'
  import {
    DatasetComponent,
    GridComponent,
    LegendComponent,
    TitleComponent,
    TooltipComponent,
    TransformComponent
  } from 'echarts/components'
  import { useThemeStore } from '@/pinia/modules/theme'
  import { buildChartOptions } from '@/plugin/dashboard/utils/chartOptions'
  import { formatMetric } from '@/plugin/dashboard/utils/dashboard'
  import { resolveTableColumns } from '@/plugin/dashboard/utils/table'

  use([
    CanvasRenderer,
    BarChart,
    LineChart,
    PieChart,
    ScatterChart,
    DatasetComponent,
    GridComponent,
    LegendComponent,
    TitleComponent,
    TooltipComponent,
    TransformComponent
  ])

  const props = defineProps({
    panel: { type: Object, required: true },
    panelResult: { type: Object, default: () => ({}) },
    loading: { type: Boolean, default: false }
  })

  const themeStore = useThemeStore()
  const result = computed(() => props.panelResult?.result || {})
  const rows = computed(() => result.value.rows || [])
  const columns = computed(() => result.value.columns || [])
  const tableColumns = computed(() => resolveTableColumns(props.panel, result.value))
  const error = computed(() => props.panelResult?.error || '')
  const statField = computed(() => props.panel.chart?.valueFields?.[0] || columns.value.find((item) => item.role === 'measure')?.name || columns.value[0]?.name)
  const statColumn = computed(() => columns.value.find((item) => item.name === statField.value) || {})
  const statValue = computed(() => formatMetric(rows.value[0]?.[statField.value], statColumn.value))
  const statLabel = computed(() => statColumn.value.label || statField.value || '')
  const tableHeight = computed(() => Math.max(160, (props.panel.layout?.height || 360) - 76))
  const options = computed(() => buildChartOptions(props.panel, result.value, themeStore.isDark))
</script>

<style scoped>
  .chart-renderer {
    width: 100%;
    height: 100%;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }

  .chart-canvas {
    width: 100%;
    height: 100%;
  }

  .chart-state,
  .stat-value {
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .chart-error {
    flex-direction: column;
    gap: 10px;
    padding: 20px;
    color: var(--el-color-danger);
    text-align: center;
  }

  .stat-value {
    flex-direction: column;
    gap: 8px;
  }

  .stat-number {
    max-width: 100%;
    color: var(--el-text-color-primary);
    font-size: 42px;
    font-weight: 650;
    line-height: 1.15;
    overflow-wrap: anywhere;
  }

  .stat-label {
    color: var(--el-text-color-secondary);
    font-size: 14px;
  }
</style>
