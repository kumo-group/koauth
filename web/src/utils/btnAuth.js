import { useRoute } from 'vue-router'
import { reactive, watchEffect } from 'vue'
import { useRouterStore } from '@/pinia/modules/router'
import { resolveBtnAuthFromRoute } from './btnAuthResolve'

export const useBtnAuth = () => {
  const route = useRoute()
  const routerStore = useRouterStore()
  const permissions = reactive({})
  watchEffect(() => {
    // 菜单重载的版本计数也参与依赖，已挂载页面同步更新按钮权限。
    const version = routerStore.asyncRouterFlag
    if (!version) return
    const current = routerStore.routeMap[route.name]
    const next = current ? resolveBtnAuthFromRoute(current, routerStore.routeMap) : {}
    for (const key of Object.keys(permissions)) delete permissions[key]
    Object.assign(permissions, next)
  })
  return permissions
}
