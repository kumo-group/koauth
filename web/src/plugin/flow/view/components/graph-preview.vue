<template>
  <div ref="viewportRef" class="h-[480px] min-h-[320px] w-full overflow-hidden border border-solid border-[var(--el-border-color-light)]">
    <div ref="containerRef" class="h-full w-full" />
  </div>
</template>

<script setup>
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Graph } from '@antv/x6'
import '@/plugin/flow/view/components/node'
import { buildEdgeLabels } from '@/plugin/flow/view/components/edge-label'
import { restoreFlowEdges, syncRejectReturnEdges } from '@/plugin/flow/utils/graph-edge'

defineOptions({ name: 'FlowGraphPreview' })

const props = defineProps({
  graph: { type: Object, default: () => ({}) }
})

const viewportRef = ref()
const containerRef = ref()
let graphInstance
let resizeObserver

const resizeGraph = () => {
  const width = viewportRef.value?.clientWidth || 0
  const height = viewportRef.value?.clientHeight || 0
  if (!graphInstance || width <= 0 || height <= 0) return false
  graphInstance.resize(width, height)
  return true
}

const fitGraph = () => {
  if (!resizeGraph()) return
  graphInstance.zoomToFit({ padding: 32, maxScale: 1 })
  graphInstance.centerContent()
}

const renderGraph = async () => {
  if (!graphInstance) return
  graphInstance.clearCells()
  const nodes = Array.isArray(props.graph?.nodes) ? props.graph.nodes : []
  const edges = Array.isArray(props.graph?.edges) ? props.graph.edges : []
  if (!nodes.length) return

  graphInstance.fromJSON({
    cells: [
      ...edges.map((edge) => ({
        ...edge,
        labels: buildEdgeLabels(edge.data || {})
      })),
      ...nodes
    ]
  })
  restoreFlowEdges(graphInstance)
  syncRejectReturnEdges(graphInstance)
  await nextTick()
  fitGraph()
}

onMounted(() => {
  graphInstance = new Graph({
    container: containerRef.value,
    background: { color: 'var(--el-bg-color)' },
    grid: { visible: true, size: 10 },
    interacting: false,
    panning: true,
    mousewheel: { enabled: true, modifiers: ['ctrl', 'meta'], minScale: 0.35, maxScale: 1.5 }
  })
  resizeObserver = new ResizeObserver(() => {
    if (Array.isArray(props.graph?.nodes) && props.graph.nodes.length) fitGraph()
    else resizeGraph()
  })
  resizeObserver.observe(viewportRef.value)
  renderGraph()
})

watch(() => props.graph, renderGraph, { deep: true })

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  graphInstance?.dispose()
})
</script>
