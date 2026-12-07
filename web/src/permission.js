import { useUserStore } from '@/pinia/modules/user'
import { useRouterStore } from '@/pinia/modules/router'
import getPageTitle from '@/utils/page'
import router from '@/router'
import { registerStaticLayoutRoutes } from '@/router/static-layout-routes'
import Nprogress from 'nprogress'
import 'nprogress/nprogress.css'
import { emitter } from '@/utils/bus'
import { ElMessage } from 'element-plus'
import { findAccessiblePermissionPage } from '@/utils/permissionResources'
import { createPermissionRefreshQueue, handlePermissionRefreshFailure, permissionRefreshError, permissionVersionTracker } from '@/utils/permissionVersion'
import { assertCurrentRequestIdentity, captureRequestIdentity, isCurrentRequestIdentity } from '@/utils/requestIdentity'

// 配置 NProgress
Nprogress.configure({
  showSpinner: false,
  ease: 'ease',
  speed: 500
})

// 白名单路由
const WHITE_LIST = ['Login', 'Init']

function isExternalUrl(val) {
  return typeof val === 'string' && /^(https?:)?\/\//.test(val)
}

// 工具函数：统一路径归一化
function normalizeAbsolutePath(p) {
  const s = '/' + String(p || '')
  return s.replace(/\/+/g, '/')
}

function normalizeRelativePath(p) {
  return String(p || '').replace(/^\/+/, '')
}

// 安全注册：仅在路由名未存在时注册顶级路由
function addTopLevelIfAbsent(r) {
  if (!router.hasRoute(r.name)) {
    router.addRoute(r)
  }
}

// 将 n 级菜单扁平化为：
// - 常规：一级 layout + 二级页面组件
// - 若某节点 meta.defaultMenu === true：该节点为顶级（不包裹在 layout 下），其子节点作为该顶级的二级页面组件
function addRouteByChildren(route, segments = [], parentName = null) {
  // 跳过外链根节点
  if (isExternalUrl(route?.path) || isExternalUrl(route?.name) || isExternalUrl(route?.component)) {
    return
  }

  // 顶层 layout 仅用于承载，不参与路径拼接
  if (route?.name === 'layout') {
    route.children?.forEach((child) => addRouteByChildren(child, [], null))
    return
  }

  // 如果标记为 defaultMenu，则该路由应作为顶级路由（不包裹在 layout 下）
  if (route?.meta?.defaultMenu === true && parentName === null) {
    const fullPath = [...segments, route.path].filter(Boolean).join('/')
    const children = route.children ? [...route.children] : []
    const newRoute = { ...route, path: fullPath }
    delete newRoute.children
    delete newRoute.parent
    // 顶级路由使用绝对路径
    newRoute.path = normalizeAbsolutePath(newRoute.path)

    // 若已存在同名路由则整体跳过（之前应已处理过其子节点）
    if (router.hasRoute(newRoute.name)) return
    addTopLevelIfAbsent(newRoute)

    // 若该 defaultMenu 节点仍有子节点，继续递归处理其子节点（挂载到该顶级路由下）
    if (children.length) {
      // 重置片段，使其成为顶级下的二级相对路径
      children.forEach((child) => addRouteByChildren(child, [], newRoute.name))
    }
    return
  }

  // 还有子节点，继续向下收集路径片段（忽略外链片段）
  if (route?.children && route.children.length) {
    if(!parentName){
      const firstChild = route.children[0]
      if (firstChild) {
         const fullParentPath = [...segments, route.path].filter(Boolean).join('/')
         const redirectPath = normalizeRelativePath(
           [fullParentPath, firstChild.path].filter(Boolean).join('/')
         )
         const parentRoute = {
           path: normalizeRelativePath(fullParentPath),
           name: route.name, // 保留父级名称，以便 defaultRouter 可以指向它
           meta: route.meta,
           redirect: "/layout/" + redirectPath,
         }
         router.addRoute('layout', parentRoute)
       }
    }
    const nextSegments = isExternalUrl(route.path) ? segments : [...segments, route.path]
    route.children.forEach((child) => addRouteByChildren(child, nextSegments, parentName))
    return
  }

  // 叶子节点：注册为其父（defaultMenu 顶级或 layout）的二级子路由
  const fullPath = [...segments, route.path].filter(Boolean).join('/')
  const newRoute = { ...route, path: fullPath }
  delete newRoute.children
  delete newRoute.parent
  // 子路由使用相对路径，避免 /layout/layout/... 的问题
  newRoute.path = normalizeRelativePath(newRoute.path)
  if (router.hasRoute(newRoute.name)) return

  if (parentName) {
    // 挂载到 defaultMenu 顶级路由下
    router.addRoute(parentName, newRoute)
  } else {
    // 常规：挂载到 layout 下
    router.addRoute('layout', newRoute)
  }
}

// 处理路由加载
const setupRouter = async (userStore, refresh = false) => {
  try {
    const identity = captureRequestIdentity(userStore)
    const routerStore = useRouterStore()
    const routeNames = []
    const remember = (routes) => (routes || []).forEach((route) => {
      if (route.name) routeNames.push(route.name)
      remember(route.children)
    })
    if (refresh) remember(routerStore.asyncRouters)
    const userResult = await userStore.GetUserInfo({ permissionRefresh: refresh })
    assertCurrentRequestIdentity(identity, userStore)
    if (userResult.code !== 0) throw permissionRefreshError(userResult)
    await routerStore.SetAsyncRouter({ permissionRefresh: refresh })
    assertCurrentRequestIdentity(identity, userStore)
    if (refresh) routeNames.forEach((name) => {
      if (router.hasRoute(name)) router.removeRoute(name)
    })

    // 确保先注册父级 layout
    const baseRouters = routerStore.asyncRouters || []
    const layoutRoute = baseRouters[0]
    if (layoutRoute?.name === 'layout' && !router.hasRoute('layout')) {
      const bareLayout = { ...layoutRoute, children: [] }
      router.addRoute(bareLayout)
    }
    registerStaticLayoutRoutes(router)

    // 扁平化：将 layout.children 与其余顶层异步路由一并作为二级子路由注册到 layout 下
    const toRegister = []
    if (layoutRoute?.children?.length) {
      toRegister.push(...layoutRoute.children)
    }
    if (baseRouters.length > 1) {
      baseRouters.slice(1).forEach((r) => {
        if (r?.name !== 'layout') toRegister.push(r)
      })
    }
  toRegister.forEach((r) => addRouteByChildren(r, [], null))
    return true
  } catch (error) {
    if (refresh) throw error
    console.error('Setup router failed:', error)
    return false
  }
}

const permissionRefreshQueue = createPermissionRefreshQueue(async (event) => {
  const userStore = useUserStore()
  if (!userStore.token || userStore.userInfo.authority?.authorityId !== event.authorityId || !isCurrentRequestIdentity(event.identity, userStore)) return true
  const routerStore = useRouterStore()
  const current = router.currentRoute.value
  if (!await setupRouter(userStore, true)) return false
  const currentName = current.meta?.activeName || current.name
  if (currentName && routerStore.routeMap[currentName]) {
    await router.replace(current.fullPath)
  } else if (router.hasRoute(userStore.userInfo.authority.defaultRouter)) {
    await router.replace({ name: userStore.userInfo.authority.defaultRouter })
  } else {
    const firstPage = findAccessiblePermissionPage(routerStore.asyncRouters[0]?.children)
    await router.replace({ name: firstPage?.name || 'NoPermission' })
  }
  return true
}, {
  onSuccess: (event) => {
    if (isCurrentRequestIdentity(event.identity, useUserStore())) permissionVersionTracker.acknowledge(event.authorityId, event.version)
  },
  onFailure: async (event, error) => {
    const userStore = useUserStore()
    if (userStore.userInfo.authority?.authorityId !== event.authorityId || !isCurrentRequestIdentity(event.identity, userStore)) return true
    return handlePermissionRefreshFailure(event, error, {
      tracker: permissionVersionTracker,
      clearPermissions: async () => {
        const routerStore = useRouterStore()
        const remove = (routes) => (routes || []).forEach((route) => {
          remove(route.children)
          if (route.name && route.name !== 'layout' && router.hasRoute(route.name)) router.removeRoute(route.name)
        })
        remove(routerStore.asyncRouters)
        routerStore.ClearPermissions()
        userStore.ResetUserInfo({ authority: { ...userStore.userInfo.authority, defaultRouter: '' } })
        // 保留原 layout 与其品牌展示结构，只移除权限驱动的动态页面。
        registerStaticLayoutRoutes(router)
        await router.replace({ name: 'NoPermission' })
      },
      showFailure: () => ElMessage.warning('权限已变更，刷新失败，请重新加载页面')
    })
  }
})
const refreshPermissions = (event = {}, force = false) => {
  const userStore = useUserStore()
  const authorityId = userStore.userInfo.authority?.authorityId
  if (!userStore.token || !useRouterStore().asyncRouterFlag) return
  if (event.authorityId && event.authorityId !== authorityId) return
  if (event.authorityIds?.length && !event.authorityIds.includes(authorityId)) return
  return permissionRefreshQueue.request({
    authorityId,
    version: event.version || permissionVersionTracker.latest(authorityId),
    identity: captureRequestIdentity(userStore),
    force
  })
}
emitter.on('permissions-saved', (event) => refreshPermissions(event, true))
emitter.on('permission-version-changed', refreshPermissions)

// 移除加载动画
const removeLoading = () => {
  const element = document.getElementById('kma-loading-box')
  element?.remove()
}


// 路由守卫
router.beforeEach(async (to, from) => {
  const userStore = useUserStore()
  const routerStore = useRouterStore()
  const token = userStore.token

  Nprogress.start()

  // 处理元数据和缓存
  to.meta.matched = [...to.matched]
  await routerStore.handleKeepAlive(to)
  // 设置页面标题
  document.title = getPageTitle(to.meta.title, to)
  if (to.meta.client) {
    return true
  }

  // 白名单路由处理
  if (WHITE_LIST.includes(to.name)) {
    if (token) {
      if(!routerStore.asyncRouterFlag){
        await setupRouter(userStore)
      }
      if(userStore.userInfo.authority.defaultRouter){
        return { name: userStore.userInfo.authority.defaultRouter }
      }
    }
    return  true
  }

  // 需要登录的路由处理
  if (token) {
    // 处理需要跳转到首页的情况
    if (sessionStorage.getItem('needToHome') === 'true') {
      sessionStorage.removeItem('needToHome')
      return { path: '/' }
    }

    // 处理异步路由
    if (!routerStore.asyncRouterFlag && !WHITE_LIST.includes(from.name)) {
      await setupRouter(userStore)
      return to
    }

    return to.matched.length ? true : { path: '/layout/404' }
  }

  // 未登录跳转登录页
  return {
    name: 'Login',
    query: {
      redirect: to.fullPath
    }
  }
})

// 路由加载完成
router.afterEach(() => {
  document.querySelector('.main-cont.main-right')?.scrollTo(0, 0)
  Nprogress.done()
})

// 路由错误处理
router.onError((error) => {
  console.error('Router error:', error)
  Nprogress.remove()
})

// 移除初始加载动画
removeLoading()
