export const resolveDashboardItemActions = (dashboard = {}, btnAuth = {}) => ({
  view: dashboard.canView !== false,
  edit: Boolean(btnAuth.dashboardEdit && dashboard.canEdit),
  delete: Boolean(btnAuth.dashboardManage && dashboard.canManage)
})

export const canEditDashboardMode = (mode, dashboard = {}, btnAuth = {}) => (
  mode === 'edit' && resolveDashboardItemActions(dashboard, btnAuth).edit
)

const DASHBOARD_ROUTE_NAMES = Object.freeze({
  view: 'visualDashboardView',
  edit: 'visualDashboardEdit'
})

export const dashboardRouteLocation = (dashboardID, mode) => {
  const id = Number(dashboardID)
  if (!Number.isInteger(id) || id <= 0 || !DASHBOARD_ROUTE_NAMES[mode]) {
    return { name: 'visualDashboard' }
  }
  return {
    name: DASHBOARD_ROUTE_NAMES[mode],
    params: { id: String(id) }
  }
}

export const resolveDashboardRoute = (route = {}) => {
  const mode = Object.entries(DASHBOARD_ROUTE_NAMES)
    .find(([, routeName]) => route.name === routeName)?.[0]
  const id = Number(Array.isArray(route.params?.id) ? route.params.id[0] : route.params?.id)
  if (!mode || !Number.isInteger(id) || id <= 0) {
    return { dashboardID: undefined, mode: 'list' }
  }
  return { dashboardID: id, mode }
}
