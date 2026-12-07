<template>
  <div v-loading="loading" class="report-canvas" :class="pageClass" :style="pageStyle">
    <header v-if="definition.header" class="report-page-header">
      {{ definition.header }}
    </header>
    <h1>{{ title || '未命名报表' }}</h1>
    <div class="report-block-grid">
      <section
        v-for="block in definition.blocks || []"
        :key="block.key"
        :data-report-block-key="block.key"
        class="report-block"
        :class="{ 'page-break': block.pageBreak, selected: block.key === selectedKey }"
        :style="blockStyle(block)"
        @click="$emit('select', block.key)"
      >
        <div class="block-title">{{ block.title }}</div>
        <div v-if="block.type === 'text'" class="text-block">
          {{ block.content }}
        </div>
        <img v-else-if="block.type === 'image'" :src="block.content" class="image-block" alt="" />
        <div
          v-else-if="block.type === 'stat' || block.type === 'chart'"
          class="visual-block"
          :style="visualStyle(block)"
        >
          <ChartRenderer
            :panel="chartPanel(block)"
            :panel-result="chartResult(block)"
            :loading="loading"
          />
        </div>
        <div v-else-if="resultFor(block).error" class="block-error">
          {{ resultFor(block).error }}
        </div>
        <div v-else class="report-table-wrap">
          <table>
            <thead>
              <tr>
                <th
                  v-for="column in columnsFor(block)"
                  :key="column.field"
                  :style="columnStyle(column)"
                >
                  {{ column.label }}
                </th>
              </tr>
            </thead>
            <tbody>
              <template v-for="(group, groupIndex) in groupsFor(block)" :key="group.key">
                <tr v-if="block.type === 'group_table'" class="group-row">
                  <td :colspan="columnsFor(block).length">
                    {{ group.label }}
                  </td>
                </tr>
                <tr v-for="(row, rowIndex) in group.rows" :key="`${groupIndex}-${rowIndex}`">
                  <td
                    v-for="column in columnsFor(block)"
                    :key="column.field"
                    :style="columnStyle(column)"
                  >
                    {{ formatValue(row[column.field], column.format) }}
                  </td>
                </tr>
                <tr v-if="block.type === 'group_table' && group.rows.length" class="subtotal-row">
                  <td v-for="(column, columnIndex) in columnsFor(block)" :key="column.field">
                    {{ columnIndex === 0 ? '小计' : subtotal(group.rows, column) }}
                  </td>
                </tr>
              </template>
              <tr v-if="!rowsFor(block).length">
                <td :colspan="Math.max(1, columnsFor(block).length)" class="empty-cell">
                  暂无数据
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </div>
    <footer v-if="definition.footer" class="report-page-footer">
      {{ definition.footer }}
    </footer>
  </div>
</template>

<script setup>
  import { computed } from 'vue'
  import ChartRenderer from '@/plugin/dashboard/components/chartRenderer.vue'

  const props = defineProps({
    title: {
      type: String,
      default: ''
    },
    definition: {
      type: Object,
      required: true
    },
    results: {
      type: Array,
      default: () => []
    },
    loading: {
      type: Boolean,
      default: false
    },
    selectedKey: {
      type: String,
      default: ''
    }
  })
  defineEmits(['select'])

  const resultMap = computed(() =>
    Object.fromEntries((props.results || []).map((item) => [item.key, item]))
  )
  const resultFor = (block) => resultMap.value[block.key] || {}
  const rowsFor = (block) => resultFor(block).result?.rows || []
  const columnsFor = (block) =>
    block.columns?.length
      ? block.columns
      : (resultFor(block).result?.columns || []).map((item) => ({
          field: item.name,
          label: item.label || item.name,
          width: 140,
          align: ['integer', 'number'].includes(item.type) ? 'right' : 'left',
          format: item.format || ''
        }))
  const groupsFor = (block) => {
    const rows = rowsFor(block)
    if (block.type !== 'group_table' || !block.groupBy?.length) {
      return [{ key: 'all', label: '', rows }]
    }
    const groups = new Map()
    for (const row of rows) {
      const values = block.groupBy.map((field) => row[field] ?? '')
      const key = JSON.stringify(values)
      if (!groups.has(key)) {
        groups.set(key, { label: values.join(' / '), rows: [] })
      }
      groups.get(key).rows.push(row)
    }
    return [...groups.entries()].map(([key, group]) => ({
      key,
      label: group.label || '未分组',
      rows: group.rows
    }))
  }
  const subtotal = (rows, column) => {
    if (!column.aggregate) {
      return ''
    }
    if (column.aggregate === 'count') {
      return rows.filter((row) => row[column.field] !== null && row[column.field] !== undefined)
        .length
    }
    const values = rows.map((row) => Number(row[column.field])).filter(Number.isFinite)
    if (!values.length) {
      return ''
    }
    if (column.aggregate === 'avg') {
      return formatValue(values.reduce((a, b) => a + b, 0) / values.length, column.format)
    }
    return formatValue(
      values.reduce((a, b) => a + b, 0),
      column.format
    )
  }
  const formatValue = (value, format) => {
    if (value === null || value === undefined) {
      return '-'
    }
    const number = Number(value)
    if (format === 'currency' && Number.isFinite(number)) {
      return new Intl.NumberFormat('zh-CN', {
        style: 'currency',
        currency: 'CNY'
      }).format(number)
    }
    if (format === 'percent' && Number.isFinite(number)) {
      return `${(number * 100).toFixed(2)}%`
    }
    if (format === 'number' && Number.isFinite(number)) {
      return new Intl.NumberFormat('zh-CN', {
        maximumFractionDigits: 4
      }).format(number)
    }
    return String(value)
  }
  const blockStyle = (block) => ({
    '--report-block-span': Math.min(24, Math.max(8, block.span || 24))
  })
  const visualStyle = (block) => ({
    '--report-visual-height': `${Math.min(1200, Math.max(180, block.height || 360))}px`
  })
  const columnStyle = (column) => ({
    '--report-column-width': `${column.width || 140}px`,
    '--report-column-align': column.align || 'left'
  })
  const chartPanel = (block) => ({
    chartType: block.type === 'stat' ? 'stat' : block.chartType,
    chart: block.chart
  })
  const chartResult = (block) => ({
    ...resultFor(block),
    chart: block.chart
  })
  const pageClass = computed(() => [
    `page-${props.definition.page?.size || 'A4'}`,
    props.definition.page?.orientation || 'portrait'
  ])
  const pageStyle = computed(() => ({
    '--report-page-padding': `${props.definition.page?.marginTop ?? 12}mm ${props.definition.page?.marginRight ?? 12}mm ${props.definition.page?.marginBottom ?? 12}mm ${props.definition.page?.marginLeft ?? 12}mm`
  }))
</script>

<style scoped>
  .report-canvas {
    width: min(100%, 1120px);
    min-height: 900px;
    margin: 0 auto;
    padding: var(--report-page-padding);
    background: var(--el-bg-color);
    color: var(--el-text-color-primary);
    box-shadow: 0 1px 5px rgba(0, 0, 0, 0.12);
  }

  .page-A4.portrait {
    max-width: 794px;
  }

  .page-A4.landscape,
  .page-A3.portrait {
    max-width: 1123px;
  }

  .page-A3.landscape {
    max-width: 1587px;
  }

  h1 {
    margin: 0 0 24px;
    text-align: center;
    font-size: 24px;
    letter-spacing: 0;
  }

  .report-page-header,
  .report-page-footer {
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }

  .report-page-header {
    margin-bottom: 14px;
    border-bottom: 1px solid var(--el-border-color-lighter);
    padding-bottom: 8px;
  }

  .report-page-footer {
    margin-top: 18px;
    border-top: 1px solid var(--el-border-color-lighter);
    padding-top: 8px;
    text-align: center;
  }

  .report-block-grid {
    display: grid;
    grid-template-columns: repeat(24, minmax(0, 1fr));
    gap: 14px;
  }

  .report-block {
    grid-column: span var(--report-block-span);
    min-width: 0;
    min-height: 90px;
    padding: 12px;
    border: 1px solid transparent;
    break-inside: avoid;
  }

  .report-block.selected {
    border-color: var(--el-color-primary);
  }

  .block-title {
    margin-bottom: 9px;
    font-size: 14px;
    font-weight: 650;
  }

  .text-block {
    white-space: pre-wrap;
    line-height: 1.7;
  }

  .image-block {
    max-width: 100%;
    max-height: 420px;
    object-fit: contain;
  }

  .visual-block {
    width: 100%;
    min-height: 180px;
    height: var(--report-visual-height);
  }

  .report-table-wrap {
    overflow-x: auto;
  }

  table {
    width: 100%;
    min-width: 560px;
    border-collapse: collapse;
    table-layout: fixed;
    font-size: 12px;
  }

  th,
  td {
    width: var(--report-column-width);
    padding: 7px 9px;
    border: 1px solid var(--el-border-color-light);
    text-align: var(--report-column-align);
    overflow-wrap: anywhere;
  }

  th {
    background: var(--el-fill-color-light);
    font-weight: 650;
  }

  .group-row td {
    background: var(--el-fill-color-lighter);
    font-weight: 650;
  }

  .subtotal-row td {
    background: var(--el-fill-color-extra-light);
    font-weight: 650;
    text-align: right;
  }

  .empty-cell {
    height: 80px;
    text-align: center;
    color: var(--el-text-color-placeholder);
  }

  .block-error {
    min-height: 100px;
    display: grid;
    place-items: center;
    color: var(--el-color-danger);
  }

  @media print {
    .report-canvas {
      width: auto;
      max-width: none;
      min-height: 0;
      box-shadow: none;
    }

    .page-break {
      break-after: page;
    }
  }

  @media (max-width: 760px) {
    .report-block {
      grid-column: span 24 !important;
    }

    .report-canvas {
      padding: 16px !important;
    }
  }
</style>
