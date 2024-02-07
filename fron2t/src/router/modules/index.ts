import { RouteRecordRaw } from 'vue-router'

export const main: Array<RouteRecordRaw> = [
  {
    path: 'login',
    name: 'login',
    meta: {
      title: '登陆'
    },
    component: () => import('@/views/login/index.vue'),
  },
  {
    path: 'home',
    name: 'home',
    component: () => import('@/views/home/index.vue'),
    meta: {
      title: '主页'
    },
  },
  {
    path: 'photo',
    name: 'photo',
    component: () => import('@/views/home/photo.vue'),
    meta: {
      title: '相册'
    },
  },
  {
    path: 'console',
    name: 'console',
    meta: {
      title: '控制中心'
    },
    children: [
      {
        path: 'profile',
        name: 'profile',
        component: () => import('@/views/console/profile.vue'),
        meta: {
          title: '个人中心'
        },
      },
      {
        path: 'setting',
        name: 'setting',
        component: () => import('@/views/console/setting.vue'),
        meta: {
          title: '存储设置'
        },
      },
      {
        path: 'app',
        name: 'app',
        component: () => import('@/views/console/app.vue'),
        meta: {
          title: '应用设置'
        },
      },
    ]
  },
]
