export const resolveReportItemActions = (report = {}, btnAuth = {}) => {
  const item = report || {}
  return {
    view: item.canView !== false,
    edit: Boolean(btnAuth.reportEdit && item.canEdit),
    delete: Boolean(btnAuth.reportManage && item.canManage)
  }
}

export const canEditReportMode = (mode, report = {}, btnAuth = {}) =>
  mode === 'edit' && resolveReportItemActions(report, btnAuth).edit

const REPORT_ROUTE_NAMES = Object.freeze({
  view: 'customReportView',
  edit: 'customReportEdit'
})

export const reportRouteLocation = (reportID, mode) => {
  const id = Number(reportID)
  if (!Number.isInteger(id) || id <= 0 || !REPORT_ROUTE_NAMES[mode]) {
    return { name: 'customReport' }
  }
  return {
    name: REPORT_ROUTE_NAMES[mode],
    params: { id: String(id) }
  }
}

export const resolveReportRoute = (route = {}) => {
  const mode = Object.entries(REPORT_ROUTE_NAMES).find(
    ([, routeName]) => route.name === routeName
  )?.[0]
  const id = Number(Array.isArray(route.params?.id) ? route.params.id[0] : route.params?.id)
  if (!mode || !Number.isInteger(id) || id <= 0) {
    return { reportID: undefined, mode: 'list' }
  }
  return { reportID: id, mode }
}
