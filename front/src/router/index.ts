import { createRouter, createWebHistory } from 'vue-router'
import { useUserStore } from '@/store/modules/user'
import { requireLogin } from '@/composables/useLoginModal'

// history 模式，干净路径：
//   /                     上传页
//   /console/files        图库
//   /console/settings/*   设置
// 后端对 / 和 /console/* 都返回 index.html；/assets/* 走静态文件。

// 兼容改版前的 hash 链接：/console/#/files → /console/files，不留 #/ 尾巴
if (window.location.hash.startsWith('#/')) {
  const legacy = window.location.hash.slice(1)
  window.history.replaceState(null, '', legacy === '/' ? '/' : `/console${legacy}`)
}

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      component: () => import('@/layouts/UploadLayout.vue'),
      children: [
        {
          path: '',
          name: 'upload',
          component: () => import('@/views/upload/index.vue'),
          meta: { title: '上传' },
        },
      ],
    },
    {
      path: '/console',
      component: () => import('@/layouts/DashboardLayout.vue'),
      redirect: '/console/files',
      meta: { requiresAuth: true },
      children: [
        {
          path: 'files',
          name: 'files',
          component: () => import('@/views/files/index.vue'),
          meta: { title: '图库', requiresAuth: true },
        },
        {
          path: 'settings',
          redirect: '/console/settings/drivers',
          meta: { requiresAuth: true },
          children: [
            {
              path: 'drivers',
              name: 'settings-drivers',
              component: () => import('@/views/settings/drivers/index.vue'),
              meta: { title: '存储驱动', requiresAuth: true },
            },
            {
              path: 'apps',
              name: 'settings-apps',
              component: () => import('@/views/settings/apps/index.vue'),
              meta: { title: '应用管理', requiresAuth: true },
            },
            {
              path: 'api',
              name: 'settings-api',
              component: () => import('@/views/settings/api/index.vue'),
              meta: { title: 'API 接口', requiresAuth: true },
            },
            {
              path: 'accounts',
              name: 'settings-accounts',
              component: () => import('@/views/settings/accounts/index.vue'),
              meta: { title: '账号管理', requiresAuth: true },
            },
            {
              path: 'providers',
              name: 'settings-providers',
              component: () => import('@/views/settings/providers/index.vue'),
              meta: { title: '第三方登录', requiresAuth: true },
            },
          ],
        },
      ],
    },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})

router.beforeEach(async (to) => {
  const userStore = useUserStore()
  if (to.meta.requiresAuth && !userStore.isLoggedIn) {
    // 弹出登录弹层，等待登录完成后放行
    await requireLogin()
  }
  const title = to.meta.title as string | undefined
  document.title = title ? `${title} · pixwharf` : 'pixwharf'
})

export default router
