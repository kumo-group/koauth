import { buildEdgeLabels } from '../view/components/edge-label.js'

const REJECT_RETURN_PRESENTATION = 'reject-return'

export const buildFlowEdgeConfig = (data = {}) => ({
  router: 'manhattan',
  connector: {
    name: 'rounded',
    args: { radius: 8 }
  },
  attrs: {
    line: {
      stroke: '#1890ff',
      strokeDasharray: '6 4',
      targetMarker: {
        name: 'classic',
        size: 8
      },
      style: {
        animation: 'ant-line 45s infinite linear'
      }
    }
  },
  labels: buildEdgeLabels(data),
  zIndex: 0
})

const buildRejectReturnLabels = (data) => buildEdgeLabels(data).map((label) => ({
  ...label,
  position: 0.5,
  attrs: {
    ...label.attrs,
    body: {
      ...label.attrs?.body,
      fill: '#fef0f0',
      stroke: '#fab6b6'
    },
    label: {
      ...label.attrs?.label,
      fill: '#c45656'
    }
  }
}))

export const buildRejectReturnEdgeConfig = (data = {}, index = 0) => ({
  router: {
    name: 'manhattan',
    args: {
      padding: 28 + index * 18,
      startDirections: ['bottom'],
      endDirections: ['bottom']
    }
  },
  connector: {
    name: 'rounded',
    args: { radius: 10 }
  },
  attrs: {
    line: {
      stroke: '#f56c6c',
      strokeWidth: 1.5,
      strokeDasharray: '8 5',
      targetMarker: {
        name: 'classic',
        size: 8
      },
      pointerEvents: 'none'
    },
    wrapper: {
      pointerEvents: 'none'
    }
  },
  labels: buildRejectReturnLabels(data),
  zIndex: -1,
  selectable: false
})

// 驳回分支统一往纵向通道走，并按同侧通道序号递增 padding，
// 让多条回退线各占一条水平线，而不是叠在同一条线上。
export const buildRejectBranchEdgeConfig = (data = {}, lane = 'bottom', targetSide = lane, laneIndex = 0) => ({
  ...buildFlowEdgeConfig(data),
  router: {
    name: 'manhattan',
    args: {
      padding: 36 + laneIndex * 22,
      startDirections: [lane],
      endDirections: [targetSide]
    }
  }
})

const endpointCellID = (endpoint) => {
  if (typeof endpoint === 'string') return endpoint
  return `${endpoint?.cell || ''}`
}

export const isRejectReturnEdge = (edge) => {
  const data = typeof edge?.getData === 'function' ? edge.getData() : edge?.data
  return data?.presentationOnly === REJECT_RETURN_PRESENTATION
}

const findFirstArtificialNodeID = (nodes, edges) => {
  const nodeMap = new Map(nodes.map((node) => [`${node.id || ''}`, node]))
  const startNode = nodes.find((node) => node.shape === 'start-node')
  if (!startNode?.id) return ''

  const outgoing = new Map()
  edges.filter((edge) => !isRejectReturnEdge(edge)).forEach((edge) => {
    const sourceID = endpointCellID(edge.source)
    const targetID = endpointCellID(edge.target)
    if (!sourceID || !targetID) return
    const targets = outgoing.get(sourceID) || []
    targets.push(targetID)
    outgoing.set(sourceID, targets)
  })

  const queue = [...(outgoing.get(`${startNode.id}`) || [])]
  const visited = new Set([`${startNode.id}`])
  while (queue.length > 0) {
    const nodeID = queue.shift()
    if (!nodeID || visited.has(nodeID)) continue
    visited.add(nodeID)
    const node = nodeMap.get(nodeID)
    if (node?.shape === 'event-node') return nodeID
    queue.push(...(outgoing.get(nodeID) || []))
  }
  return ''
}

export const findUpstreamArtificialNodes = (nodes = [], edges = [], currentNodeID = '') => {
  const normalizedCurrentID = `${currentNodeID || ''}`
  if (!normalizedCurrentID) return []

  const incoming = new Map()
  edges.filter((edge) => !isRejectReturnEdge(edge)).forEach((edge) => {
    const sourceID = endpointCellID(edge.source)
    const targetID = endpointCellID(edge.target)
    if (!sourceID || !targetID) return
    const sources = incoming.get(targetID) || []
    sources.push(sourceID)
    incoming.set(targetID, sources)
  })

  const upstreamIDs = new Set()
  const queue = [...(incoming.get(normalizedCurrentID) || [])]
  while (queue.length > 0) {
    const nodeID = queue.shift()
    if (!nodeID || nodeID === normalizedCurrentID || upstreamIDs.has(nodeID)) continue
    upstreamIDs.add(nodeID)
    queue.push(...(incoming.get(nodeID) || []))
  }

  return nodes.filter((node) => (
    node?.shape === 'event-node'
    && upstreamIDs.has(`${node.id || ''}`)
  ))
}

// decisionOwnsRejectBranch 判断人工节点的唯一后继决策节点是否配置了 reject 分支。
// 命中后驳回走向由该分支决定，节点自身 rejectPolicy 不再参与运行。
const decisionOwnsRejectBranch = (sourceID, nodeMap, runtimeEdges) => {
  const successors = runtimeEdges
    .filter((edge) => endpointCellID(edge.source) === sourceID)
    .map((edge) => nodeMap.get(endpointCellID(edge.target)))
    .filter((node) => node?.shape === 'decision-node')
  if (successors.length !== 1) return false
  const decisionID = `${successors[0].id || ''}`
  return runtimeEdges.some((edge) => (
    endpointCellID(edge.source) === decisionID
    && `${edge.data?.logic || ''}`.trim().toLowerCase() === 'reject'
  ))
}

export const buildRejectReturnEdgeSpecs = (nodes = [], edges = []) => {
  const firstArtificialNodeID = findFirstArtificialNodeID(nodes, edges)
  const nodeMap = new Map(nodes.map((node) => [`${node.id || ''}`, node]))
  const runtimeEdges = edges.filter((edge) => !isRejectReturnEdge(edge))
  const specs = []

  nodes.forEach((node) => {
    if (node.shape !== 'event-node') return
    const sourceID = `${node.id || ''}`
    if (decisionOwnsRejectBranch(sourceID, nodeMap, runtimeEdges)) return
    const policy = `${node.data?.rejectPolicy || ''}`.trim().toLowerCase()
    let targetID = ''
    let title = ''
    if (policy === 'to_start') {
      targetID = firstArtificialNodeID
      title = '驳回后重新填写'
    } else if (policy === 'to_node') {
      targetID = `${node.data?.rejectTargetNodeId || ''}`.trim()
      const targetNode = nodeMap.get(targetID)
      const isUpstream = findUpstreamArtificialNodes(nodes, edges, sourceID)
        .some((candidate) => `${candidate.id || ''}` === targetID)
      if (!targetNode || targetNode.shape !== 'event-node' || !isUpstream) return
      title = `驳回至：${targetNode.data?.title || targetID}`
    } else {
      return
    }
    if (!targetID || sourceID === targetID) return

    const edgeID = `__reject-return__${sourceID}__${targetID}`
    const data = {
      edgeId: edgeID,
      name: 'reject-return',
      title,
      description: '该连线只展示节点的驳回策略，不参与流程运行',
      logic: '',
      expression: '',
      presentationOnly: REJECT_RETURN_PRESENTATION
    }
    specs.push({
      id: edgeID,
      shape: 'edge',
      source: { cell: sourceID },
      target: { cell: targetID },
      data,
      ...buildRejectReturnEdgeConfig(data, specs.length)
    })
  })
  return specs
}

export const getPortIdByGroup = (node, group) => {
  if (!node || typeof node.getPorts !== 'function') return ''
  const ports = node.getPorts() || []
  return ports.find((item) => item.group === group)?.id || ports[0]?.id || ''
}

const centerOf = ({ position = {}, size = {} } = {}) => ({
  x: Number(position.x || 0) + Number(size.width || 0) / 2,
  y: Number(position.y || 0) + Number(size.height || 0) / 2
})

export const preferredPortGroups = (source, target) => {
  const sourceCenter = centerOf(source)
  const targetCenter = centerOf(target)
  const deltaX = targetCenter.x - sourceCenter.x
  const deltaY = targetCenter.y - sourceCenter.y

  if (Math.abs(deltaX) >= Math.abs(deltaY)) {
    return deltaX >= 0
      ? { source: 'right', target: 'left' }
      : { source: 'left', target: 'right' }
  }
  return deltaY >= 0
    ? { source: 'bottom', target: 'top' }
    : { source: 'top', target: 'bottom' }
}

const endpointPortExists = (node, endpoint) => {
  if (!endpoint?.port || typeof node?.getPorts !== 'function') return false
  return (node.getPorts() || []).some((port) => port.id === endpoint.port)
}

const edgeLogic = (edge) => {
  const data = typeof edge?.getData === 'function' ? edge.getData() : edge?.data
  return `${data?.logic || ''}`.trim().toLowerCase()
}

// 驳回分支按决策节点从左到右的顺序交替走上/下两条回退通道：
// 前一个从下方回退，后一个就从上方回退，避免相邻两条回退线叠在一起。
const decisionBranchLane = (graph, node) => {
  const decisionNodes = (graph?.getNodes?.() || [])
    .filter((item) => item.shape === 'decision-node')
    .sort((left, right) => {
      const leftPosition = left.getPosition?.() || {}
      const rightPosition = right.getPosition?.() || {}
      const deltaX = Number(leftPosition.x || 0) - Number(rightPosition.x || 0)
      return deltaX || Number(leftPosition.y || 0) - Number(rightPosition.y || 0)
    })
  const index = decisionNodes.findIndex((item) => item.id === node?.id)
  return index >= 0 && index % 2 === 1 ? 'top' : 'bottom'
}

const REJECT_ROW_TOLERANCE = 40

// 驳回分支的出入口方向：同一行的节点之间走交替的上下回退通道；
// 跨行的节点之间直接走两行之间的空隙，避免绕行穿过节点。
const rejectBranchRoute = (source, target, lane) => {
  const deltaY = centerOf(target).y - centerOf(source).y
  if (Math.abs(deltaY) <= REJECT_ROW_TOLERANCE) {
    return { lane, source: lane, target: lane }
  }
  return deltaY > 0
    ? { lane: 'between', source: 'bottom', target: 'top' }
    : { lane: 'between', source: 'top', target: 'bottom' }
}

// 决策节点的默认分支（通过）固定走右侧，驳回分支固定走纵向回退通道。
// 不能按几何方位自动分配端口：横向排列后下一个节点仍在右侧，但自动分配
// 只看相对方位，会把通过和驳回都挤到同一侧。显式的自定义分支逻辑保持原有端口。
const decisionPortGroups = (source, target, logic, lane) => {
  if (logic === 'reject') {
    const route = rejectBranchRoute(source, target, lane)
    return {
      source: route.source,
      target: route.target
    }
  }
  if (logic === '') {
    return {
      source: 'right',
      target: 'left'
    }
  }
  return null
}

export const repairFlowEdgePorts = (graph, edge) => {
  const sourceID = edge?.getSourceCellId?.() || ''
  const targetID = edge?.getTargetCellId?.() || ''
  if (!sourceID || !targetID) return

  const sourceNode = graph?.getCellById?.(sourceID)
  const targetNode = graph?.getCellById?.(targetID)
  if (!sourceNode || !targetNode) return

  const sourcePlacement = { position: sourceNode.getPosition?.(), size: sourceNode.getSize?.() }
  const targetPlacement = { position: targetNode.getPosition?.(), size: targetNode.getSize?.() }
  const decisionGroups = sourceNode.shape === 'decision-node'
    ? decisionPortGroups(
        sourcePlacement,
        targetPlacement,
        edgeLogic(edge),
        decisionBranchLane(graph, sourceNode)
      )
    : null
  const enforceDecisionPorts = decisionGroups !== null
  const groups = decisionGroups || preferredPortGroups(sourcePlacement, targetPlacement)
  const source = edge.getSource?.() || {}
  const target = edge.getTarget?.() || {}

  // 决策分支的端口约定是固定的，已有端口也要纠正；其余连线只补缺失端口。
  if (enforceDecisionPorts || !endpointPortExists(sourceNode, source)) {
    const port = getPortIdByGroup(sourceNode, groups.source)
    if (port) edge.setSource?.({ cell: sourceID, port })
  }
  if (enforceDecisionPorts || !endpointPortExists(targetNode, target)) {
    const port = getPortIdByGroup(targetNode, groups.target)
    if (port) edge.setTarget?.({ cell: targetID, port })
  }
}

// 为每条驳回分支计算走线通道：同一侧通道按从左到右的顺序编号，
// 每条线拿到不同的 padding，让回退线各占一条水平线而不是叠在一起。
const collectRejectBranchSettings = (graph, edges) => {
  const settings = new Map()
  const laneCounts = { top: 0, bottom: 0 }
  const sourceX = (edge) => {
    const node = graph?.getCellById?.(edge.getSourceCellId?.() || '')
    return Number(node?.getPosition?.()?.x || 0)
  }
  const rejectEdges = edges
    .filter((edge) => edgeLogic(edge) === 'reject')
    .sort((left, right) => sourceX(left) - sourceX(right))
  rejectEdges.forEach((edge) => {
    const sourceNode = graph?.getCellById?.(edge.getSourceCellId?.() || '')
    const targetNode = graph?.getCellById?.(edge.getTargetCellId?.() || '')
    if (sourceNode?.shape !== 'decision-node' || !targetNode) return
    const sourcePlacement = { position: sourceNode.getPosition?.(), size: sourceNode.getSize?.() }
    const targetPlacement = { position: targetNode.getPosition?.(), size: targetNode.getSize?.() }
    const route = rejectBranchRoute(
      sourcePlacement,
      targetPlacement,
      decisionBranchLane(graph, sourceNode)
    )
    // 跨行回退走的是两行之间的空隙，不需要通道编号；只有同一侧的多条回退线需要错开。
    const laneIndex = route.lane === 'between' ? 0 : (laneCounts[route.lane] || 0)
    if (route.lane !== 'between') {
      laneCounts[route.lane] = laneIndex + 1
    }
    settings.set(edge, {
      lane: route.source,
      targetSide: route.target,
      laneIndex
    })
  })
  return settings
}

export const applyFlowEdgePresentation = (edge, rejectSettings = null) => {
  if (!edge) return
  const data = edge.getData?.() || {}
  let config
  if (isRejectReturnEdge(edge)) {
    config = buildRejectReturnEdgeConfig(data)
  } else if (rejectSettings) {
    config = buildRejectBranchEdgeConfig(
      data,
      rejectSettings.lane,
      rejectSettings.targetSide,
      rejectSettings.laneIndex
    )
  } else {
    config = buildFlowEdgeConfig(data)
  }
  edge.setRouter?.(config.router)
  edge.setConnector?.(config.connector)
  edge.setAttrs?.(config.attrs)
  edge.setLabels?.(config.labels)
  edge.setZIndex?.(config.zIndex)
}

export const restoreFlowEdges = (graph) => {
  const edges = graph?.getEdges?.() || []
  const rejectSettings = collectRejectBranchSettings(graph, edges)
  for (const edge of edges) {
    applyFlowEdgePresentation(edge, rejectSettings.get(edge))
    repairFlowEdgePorts(graph, edge)
  }
}

export const syncRejectReturnEdges = (graph) => {
  if (!graph) return
  const nodes = (graph.getNodes?.() || []).map((node) => node.toJSON?.() || node)
  const currentEdges = graph.getEdges?.() || []
  const presentationEdges = currentEdges.filter(isRejectReturnEdge)
  const runtimeEdges = currentEdges
    .filter((edge) => !isRejectReturnEdge(edge))
    .map((edge) => edge.toJSON?.() || edge)
  if (presentationEdges.length > 0) {
    graph.removeCells?.(presentationEdges)
  }

  buildRejectReturnEdgeSpecs(nodes, runtimeEdges).forEach((spec) => {
    const sourceNode = graph.getCellById?.(spec.source.cell)
    const targetNode = graph.getCellById?.(spec.target.cell)
    const sourcePort = getPortIdByGroup(sourceNode, 'bottom')
    const targetPort = getPortIdByGroup(targetNode, 'bottom')
    graph.addEdge?.({
      ...spec,
      source: sourcePort ? { ...spec.source, port: sourcePort } : spec.source,
      target: targetPort ? { ...spec.target, port: targetPort } : spec.target
    })
  })
}
