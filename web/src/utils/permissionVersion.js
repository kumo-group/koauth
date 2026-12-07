/** 按角色隔离版本基线，角色切换不会误触发刷新。 */
export const createPermissionVersionTracker = () => {
  let authorityId
  let observed
  let acknowledged
  let notified
  const isOlder = (next, previous) => {
    if (!/^\d+$/.test(next) || !/^\d+$/.test(previous)) return false
    const before = previous.replace(/^0+/, '') || '0'
    const after = next.replace(/^0+/, '') || '0'
    return after.length < before.length || after.length === before.length && after < before
  }
  return {
    observe(nextAuthorityId, nextVersion, { allowRetry = true } = {}) {
      if (!nextAuthorityId || nextVersion === undefined || nextVersion === null || nextVersion === '') return false
      const value = String(nextVersion)
      if (authorityId !== nextAuthorityId) {
        authorityId = nextAuthorityId
        observed = value
        acknowledged = value
        notified = undefined
        return false
      }
      // 并发旧请求可能晚返回，不得把当前版本退回导致重复刷新。
      if (isOlder(value, observed)) return false
      const changed = observed !== value
      observed = value
      if (value === acknowledged || value === notified || !changed && !allowRetry) return false
      notified = value
      return true
    },
    latest(id) {
      return id === authorityId ? observed : undefined
    },
    acknowledge(id, nextVersion) {
      if (id !== authorityId || nextVersion === undefined || nextVersion === '') return
      const value = String(nextVersion)
      if (!isOlder(value, acknowledged)) acknowledged = value
      if (acknowledged === observed) notified = undefined
    },
    failed(id) {
      // 不主动重试；下一次外部响应仍有机会触发同一版本的重载。
      if (id === authorityId) notified = undefined
    },
    reset() {
      authorityId = undefined
      observed = undefined
      acknowledged = undefined
      notified = undefined
    }
  }
}

/** 串行处理权限重载；在途收到新版本时合并为下一次重载，不丢事件。 */
export const createPermissionRefreshQueue = (run, { onSuccess = () => {}, onFailure = () => {} } = {}) => {
  let running = null
  let active = null
  let pending = null
  const drain = async () => {
    // 先让 request 完成 running 的赋值，再执行可重入的回调。
    await Promise.resolve()
    while (pending) {
      active = pending
      pending = null
      try {
        if (await run(active) === false) throw new Error('Permission refresh failed')
        await onSuccess(active)
      } catch (error) {
        const recovered = await onFailure(active, error)
        // 失败不靠计时器或内部请求自旋；保留下一次外部请求的重试资格。
        if (recovered !== true) {
          pending = null
          break
        }
      }
    }
    active = null
  }
  const request = (event) => {
    const sameIdentity = (active?.identity?.identity || active?.identity?.token) === (event.identity?.identity || event.identity?.token)
    if (running && !event.force && sameIdentity && active?.authorityId === event.authorityId && active?.version === event.version) return running
    pending = event
    if (!running) running = drain().finally(() => {
      running = null
      // 最后一次重载完成与 finally 执行之间收到的事件也必须处理。
      if (pending) return request(pending)
    })
    return running
  }
  return { request }
}

export const permissionVersionTracker = createPermissionVersionTracker()

/** 后端明确标记实际撤权时才能清理界面；普通错误保留重试资格。 */
export const permissionRefreshError = (response) => {
  const error = new Error(response?.msg || '读取权限失败')
  error.permissionDenied = response?.data?.permissionDenied === true
  return error
}

export const handlePermissionRefreshFailure = async (event, error, { tracker, clearPermissions, showFailure }) => {
  const denied = error?.permissionDenied === true ||
    error?.response?.data?.data?.permissionDenied === true
  if (denied) {
    await clearPermissions()
    tracker.acknowledge(event.authorityId, event.version)
    return true
  }
  tracker.failed(event.authorityId)
  showFailure()
  return false
}
