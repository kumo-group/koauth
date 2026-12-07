// 按钮权限解析：路由自身声明的按钮优先，
// 未声明时才回退到 activeName 指向的列表菜单。
// 隐藏详情页（如实例详情）会声明自己的按钮集合，
// 不能因为 activeName 指向列表页而丢掉详情页的操作按钮。
export const resolveBtnAuthFromRoute = (route = {}, routeMap = {}) => {
  const direct = route.meta?.btns
  if (direct && Object.keys(direct).length) {
    return direct
  }
  const activeName = route.meta?.activeName
  if (!activeName) {
    return {}
  }
  return routeMap[activeName]?.meta?.btns || {}
}
