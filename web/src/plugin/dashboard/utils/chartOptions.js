export const SERIES_COLOR_PRESETS = ['#2563eb', '#16a34a', '#ea580c', '#0891b2', '#dc2626', '#7c3aed', '#ca8a04', '#475569']

const colorPattern = /^#[0-9a-f]{6}$/i

const fieldLabel = (columns, name) => columns.find((item) => item.name === name)?.label || name

const numericFields = (columns = []) => columns
  .filter((column) => column.role === 'measure' || column.type === 'number' || column.type === 'integer')
  .map((column) => column.name)

const resolveFields = (panel, result) => {
  const columns = result?.columns || []
  const rows = result?.rows || []
  const category = panel.chart?.categoryField || columns.find((item) => item.role !== 'measure')?.name || columns[0]?.name || ''
  const configured = panel.chart?.valueFields || []
  const values = configured.length ? configured : numericFields(columns).filter((field) => field !== category)
  return { columns, rows, category, values }
}

export const normalizeSeriesColors = (colors = {}) => Object.fromEntries(
  Object.entries(colors || {}).flatMap(([key, value]) => {
    const normalizedKey = String(key).trim()
    const normalizedValue = String(value || '').trim()
    return normalizedKey && colorPattern.test(normalizedValue)
      ? [[normalizedKey, normalizedValue]]
      : []
  })
)

const configuredSeriesColor = (panel, key) => normalizeSeriesColors(panel.chart?.seriesColors)[String(key)]

const uniqueRowValues = (rows, field) => [
  ...new Set(rows.map((row) => String(row[field] ?? '-')))
]

const dynamicSeriesValues = (panel, rows, field) => [
  ...new Set([
    ...uniqueRowValues(rows, field),
    ...Object.keys(normalizeSeriesColors(panel.chart?.seriesColors))
  ])
]

export const resolveSeriesColorTargets = (panel, result) => {
  if (panel.chartType === 'table' || panel.chartType === 'stat') return []
  const { columns, rows, category, values } = resolveFields(panel, result)
  if (panel.chartType === 'pie' || panel.chartType === 'donut') {
    return dynamicSeriesValues(panel, rows, category).map((value) => ({ key: value, label: value }))
  }
  if (panel.chart?.seriesField && values[0]) {
    return dynamicSeriesValues(panel, rows, panel.chart.seriesField).map((value) => ({ key: value, label: value }))
  }
  return values.map((field) => ({ key: field, label: fieldLabel(columns, field) }))
}

const axisStyle = (dark) => ({
  axisLine: { lineStyle: { color: dark ? '#475569' : '#cbd5e1' } },
  axisTick: { show: false },
  axisLabel: { color: dark ? '#cbd5e1' : '#475569' },
  splitLine: { lineStyle: { color: dark ? '#334155' : '#e2e8f0', type: 'dashed' } }
})

const cartesianSeries = (panel, result) => {
  const { columns, rows, category, values } = resolveFields(panel, result)
  const chartType = panel.chartType === 'bar' ? 'bar' : panel.chartType === 'scatter' ? 'scatter' : 'line'
  const stack = panel.chart?.stacked ? 'total' : undefined
  const seriesField = panel.chart?.seriesField
  if (seriesField && values[0]) {
    const groups = [...new Set(rows.map((row) => String(row[seriesField] ?? '-')))]
    const categories = [...new Set(rows.map((row) => row[category]))]
    return {
      categories,
      series: groups.map((group) => {
        const color = configuredSeriesColor(panel, group)
        return {
          name: group,
          type: chartType,
          smooth: panel.chart?.smooth,
          stack,
          areaStyle: panel.chartType === 'area' ? { opacity: 0.22, ...(color ? { color } : {}) } : undefined,
          itemStyle: color ? { color } : undefined,
          lineStyle: color && chartType === 'line' ? { color } : undefined,
          data: categories.map((categoryValue) => {
            const row = rows.find((item) => item[category] === categoryValue && String(item[seriesField] ?? '-') === group)
            return row?.[values[0]] ?? null
          })
        }
      })
    }
  }
  return {
    categories: rows.map((row) => row[category]),
    series: values.map((field) => {
      const color = configuredSeriesColor(panel, field)
      return {
        name: fieldLabel(columns, field),
        type: chartType,
        smooth: panel.chart?.smooth,
        stack,
        areaStyle: panel.chartType === 'area' ? { opacity: 0.22, ...(color ? { color } : {}) } : undefined,
        itemStyle: color ? { color } : undefined,
        lineStyle: color && chartType === 'line' ? { color } : undefined,
        data: panel.chartType === 'scatter'
          ? rows.map((row) => [Number(row[category]), Number(row[field])])
          : rows.map((row) => row[field])
      }
    })
  }
}

export const buildChartOptions = (panel, result, dark = false) => {
  const { columns, rows, category, values } = resolveFields(panel, result)
  const textColor = dark ? '#e2e8f0' : '#334155'
  const base = {
    animationDuration: 350,
    color: SERIES_COLOR_PRESETS,
    textStyle: { color: textColor, fontFamily: 'inherit' },
    tooltip: { trigger: 'axis', confine: true },
    legend: {
      show: panel.chart?.showLegend !== false,
      type: 'scroll',
      bottom: 0,
      textStyle: { color: textColor }
    }
  }

  if (panel.chartType === 'pie' || panel.chartType === 'donut') {
    const valueField = values[0]
    return {
      ...base,
      tooltip: { trigger: 'item', confine: true },
      series: [{
        type: 'pie',
        radius: panel.chartType === 'donut' ? ['46%', '70%'] : ['0%', '70%'],
        center: ['50%', '45%'],
        avoidLabelOverlap: true,
        label: { color: textColor, formatter: '{b}: {d}%' },
        data: rows.map((row) => {
          const name = String(row[category] ?? '-')
          const color = configuredSeriesColor(panel, name)
          return {
            name,
            value: Number(row[valueField] ?? 0),
            itemStyle: color ? { color } : undefined
          }
        })
      }]
    }
  }

  const cartesian = cartesianSeries(panel, result)
  return {
    ...base,
    grid: { left: 16, right: 18, top: 18, bottom: panel.chart?.showLegend === false ? 26 : 48, containLabel: true },
    xAxis: panel.chartType === 'scatter'
      ? { type: 'value', name: fieldLabel(columns, category), ...axisStyle(dark) }
      : { type: 'category', data: cartesian.categories, boundaryGap: panel.chartType === 'bar', ...axisStyle(dark) },
    yAxis: { type: 'value', ...axisStyle(dark) },
    series: cartesian.series
  }
}
