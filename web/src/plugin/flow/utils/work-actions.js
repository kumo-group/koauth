const normalizedTaskID = (item) => {
  const taskID = Number(item?.taskID)
  return Number.isInteger(taskID) && taskID > 0 ? taskID : 0
}

export const groupWorkActions = (actions = []) => {
  const groups = []
  const groupByAction = new Map()
  const seenByAction = new Map()

  for (const item of actions) {
    const action = typeof item?.action === 'string' ? item.action.trim() : ''
    if (!action) continue

    let group = groupByAction.get(action)
    if (!group) {
      group = { action, items: [] }
      groupByAction.set(action, group)
      seenByAction.set(action, new Set())
      groups.push(group)
    }

    const taskID = normalizedTaskID(item)
    const itemKey = taskID ? `task:${taskID}` : 'work'
    const seen = seenByAction.get(action)
    if (seen.has(itemKey)) continue
    seen.add(itemKey)
    group.items.push(item)
  }

  return groups
}

export const workActionTargetLabel = (item, tasks = [], steps = []) => {
  const taskID = normalizedTaskID(item)
  const task = tasks.find((candidate) => candidate.ID === taskID)
  const step = steps.find((candidate) => candidate.ID === task?.stepID)
  const title = step?.nodeTitle || task?.nodeID
  const round = task?.round || step?.round

  if (title && round) return `${title} · 第 ${round} 轮`
  if (title) return title
  return taskID ? `任务 #${taskID}` : '当前实例'
}
