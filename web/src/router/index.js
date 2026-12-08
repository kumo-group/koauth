import { createRouter, createWebHashHistory } from 'vue-router'

const routes = [
  {
    path: '/',
    redirect: '/koauth/login'
  },
  {
    path: '/init',
    name: 'Init',
    component: () => import('@/view/init/index.vue')
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/view/login/index.vue')
  },
  {
    path: '/scanUpload',
    name: 'ScanUpload',
    meta: {
      title: '扫码上传',
      client: true
    },
    component: () => import('@/view/media/scanUpload.vue')
  },
  {
    path: '/forceChangePassword',
    name: 'ForceChangePassword',
    component: () => import('@/view/system/security/forceChangePassword.vue'),
    meta: { title: '修改密码' }
  },
  {
    path: '/koauth/login',
    name: 'KoauthLogin',
    meta: { title: '登录', client: true },
    component: () => import('@/plugin/koauth/view/login.vue')
  },
  {
    path: '/koauth/register',
    name: 'KoauthRegister',
    meta: { title: '注册', client: true },
    component: () => import('@/plugin/koauth/view/register.vue')
  },
  {
    path: '/koauth/forgot',
    name: 'KoauthForgot',
    meta: { title: '忘记密码', client: true },
    component: () => import('@/plugin/koauth/view/forgot.vue')
  },
  {
    path: '/koauth/reset',
    name: 'KoauthReset',
    meta: { title: '重置密码', client: true },
    component: () => import('@/plugin/koauth/view/reset.vue')
  },
  {
    path: '/koauth',
    component: () => import('@/plugin/koauth/view/shell.vue'),
    meta: { client: true },
    children: [
      {
        path: 'profile',
        name: 'KoauthProfile',
        meta: { title: '个人资料', client: true },
        component: () => import('@/plugin/koauth/view/profile.vue')
      },
      {
        path: 'password',
        name: 'KoauthPassword',
        meta: { title: '修改密码', client: true },
        component: () => import('@/plugin/koauth/view/password.vue')
      },
      {
        path: 'grants',
        name: 'KoauthMyGrants',
        meta: { title: '应用权限', client: true },
        component: () => import('@/plugin/koauth/view/my-grants.vue')
      }
    ]
  },
  {
    path: '/koauth/consent',
    name: 'KoauthConsent',
    meta: { title: '授权', client: true },
    component: () => import('@/plugin/koauth/view/consent.vue')
  },
  {
    path: '/:catchAll(.*)',
    meta: {
      closeTab: true
    },
    component: () => import('@/view/error/index.vue')
  },
]

const router = createRouter({
  history: createWebHashHistory(),
  routes
})

export default router
