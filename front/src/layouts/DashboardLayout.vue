<template>
  <div class="flex h-screen bg-paper overflow-hidden">
    <!-- 侧栏 -->
    <aside class="w-[212px] shrink-0 flex flex-col bg-zinc-50 border-r border-line">
      <!-- 标识 -->
      <div class="h-14 shrink-0 px-5 flex items-center border-b border-line">
        <RouterLink to="/" class="flex items-center gap-2.5">
          <span class="flex items-end gap-[2px] h-3.5">
            <i class="w-[2px] h-3.5 bg-ink" />
            <i class="w-[2px] h-2.5 bg-ink" />
            <i class="w-[2px] h-1.5 bg-ink" />
          </span>
          <span class="label-mono text-ink">pixwharf</span>
        </RouterLink>
      </div>

      <!-- 上传入口 -->
      <div class="px-4 pt-4">
        <RouterLink
          to="/"
          class="flex items-center justify-center gap-2 h-8 border border-line bg-white text-[11.5px] text-ink hover:border-line-strong"
        >
          <ArrowUp :size="12" :stroke-width="1.8" />
          上传
        </RouterLink>
      </div>

      <!-- 导航 -->
      <nav class="flex-1 px-3 pt-6 overflow-y-auto">
        <RouterLink
          v-for="item in mainNav"
          :key="item.to"
          :to="item.to"
          class="nav-item flex items-center gap-2.5 px-3 py-2 text-[12.5px] text-ink-soft hover:text-ink"
        >
          <component :is="item.icon" :size="14" :stroke-width="1.6" class="shrink-0" />
          {{ item.label }}
        </RouterLink>

        <p class="label-mono text-muted/80 px-3 pt-6 pb-2">设置</p>

        <RouterLink
          v-for="item in settingsNav"
          :key="item.to"
          :to="item.to"
          class="nav-item flex items-center gap-2.5 px-3 py-2 text-[12.5px] text-ink-soft hover:text-ink"
        >
          <component :is="item.icon" :size="14" :stroke-width="1.6" class="shrink-0" />
          {{ item.label }}
        </RouterLink>
      </nav>

      <!-- 用户 -->
      <div class="px-3 py-3 border-t border-line">
        <div class="group flex items-center gap-2.5 px-2 py-1.5 cursor-pointer" @click="logout">
          <div class="w-6 h-6 shrink-0 grid place-items-center border border-line bg-white text-accent">
            <span class="font-mono text-[10px] uppercase leading-none">{{ userInitial }}</span>
          </div>
          <p class="flex-1 min-w-0 text-[11.5px] text-ink truncate">{{ userStore.nickname || '已登录' }}</p>
          <LogOut :size="12" class="text-muted shrink-0 opacity-0 group-hover:opacity-100 hover:text-danger" />
        </div>
      </div>
    </aside>

    <!-- 内容 -->
    <main class="flex-1 overflow-y-auto bg-paper">
      <RouterView />
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowUp, Images, HardDrive, Layers, Code2, LogOut, Users, KeyRound } from '@lucide/vue'
import { useUserStore } from '@/store/modules/user'

const router = useRouter()
const userStore = useUserStore()

const mainNav = [{ to: '/console/files', icon: Images, label: '图库' }]

// 管理员才显示：接口本身是 AdminMiddleware，非管理员进来只会 403
const settingsNav = computed(() => [
  { to: '/console/settings/drivers', icon: HardDrive, label: '存储驱动' },
  { to: '/console/settings/apps', icon: Layers, label: '应用管理' },
  { to: '/console/settings/api', icon: Code2, label: 'API 接口' },
  ...(userStore.isAdmin
    ? [
        { to: '/console/settings/accounts', icon: Users, label: '账号管理' },
        { to: '/console/settings/providers', icon: KeyRound, label: '第三方登录' },
      ]
    : []),
])

onMounted(() => {
  // 刷新页面后 store 里没有 group，补一次，决定管理项是否出现
  if (!userStore.group) userStore.fetchProfile()
})

const userInitial = computed(() => (userStore.nickname || '·').slice(0, 1).toUpperCase())

async function logout() {
  await userStore.logout()
  router.push('/')
}
</script>

<style scoped>
.nav-item {
  position: relative;
}
.nav-item.router-link-active {
  color: var(--color-ink);
  background: #fff;
}
.nav-item.router-link-active::before {
  content: '';
  position: absolute;
  left: 0;
  top: 50%;
  transform: translateY(-50%);
  width: 2px;
  height: 14px;
  background: var(--color-accent);
}
</style>
