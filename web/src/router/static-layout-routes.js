export const staticLayoutRoutes = Object.freeze([
  Object.freeze({
    path: 'no-permission',
    name: 'NoPermission',
    component: () => import('@/view/error/no-permission.vue'),
    meta: Object.freeze({ title: '暂无可访问页面', hidden: true })
  }),
  Object.freeze({
    path: 'datasetCenter/datasetGuide',
    name: 'datasetGuide',
    component: () => import('@/plugin/dataset/view/guide.vue'),
    meta: Object.freeze({
      title: '使用说明'
    })
  }),
  Object.freeze({
    path: 'dashboardCenter/visualDashboard/:id/view',
    name: 'visualDashboardView',
    component: () => import('@/plugin/dashboard/view/index.vue'),
    meta: Object.freeze({
      title: '查看数据看板',
      activeName: 'visualDashboard'
    })
  }),
  Object.freeze({
    path: 'dashboardCenter/visualDashboard/:id/edit',
    name: 'visualDashboardEdit',
    component: () => import('@/plugin/dashboard/view/index.vue'),
    meta: Object.freeze({
      title: '编辑数据看板',
      activeName: 'visualDashboard'
    })
  }),
  Object.freeze({
    path: 'reportCenter/customReport/:id/view',
    name: 'customReportView',
    component: () => import('@/plugin/report/view/index.vue'),
    meta: Object.freeze({
      title: '查看自定义报表',
      activeName: 'customReport'
    })
  }),
  Object.freeze({
    path: 'reportCenter/customReport/:id/edit',
    name: 'customReportEdit',
    component: () => import('@/plugin/report/view/index.vue'),
    meta: Object.freeze({
      title: '编辑自定义报表',
      activeName: 'customReport'
    })
  })
])

export const registerStaticLayoutRoutes = (router) => {
  staticLayoutRoutes.forEach((route) => {
    if (!router.hasRoute(route.name)) {
      router.addRoute('layout', route)
    }
  })
}
