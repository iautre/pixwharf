import { createRouter, createWebHashHistory } from 'vue-router'
import { useUserStore } from '@/store/modules/user'
import { requireLogin } from '@/composables/useLoginModal'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    {
      path: '/',
      component: () => import('@/layouts/DashboardLayout.vue'),
      redirect: '/files',
      children: [
        {
          path: 'files',
          name: 'files',
          component: () => import('@/views/files/index.vue'),
          meta: { title: '文件管理', requiresAuth: true },
        },
        {
          path: 'settings',
          component: () => import('@/views/settings/index.vue'),
          meta: { requiresAuth: true },
          redirect: '/settings/drivers',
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
})

export default router
