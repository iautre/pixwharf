<template>
  <div class="flex h-screen bg-zinc-50 overflow-hidden">
    <!-- Sidebar -->
    <aside class="w-56 shrink-0 flex flex-col bg-white border-r border-zinc-100 py-5">
      <!-- Logo -->
      <div class="px-5 mb-6 flex items-center gap-2.5">
        <div class="w-8 h-8 rounded-lg bg-indigo-600 flex items-center justify-center">
          <Cloud :size="16" class="text-white" />
        </div>
        <span class="font-semibold text-zinc-900 text-sm">ImgAgent</span>
      </div>

      <!-- Nav -->
      <nav class="flex-1 px-3 space-y-0.5">
        <RouterLink
          v-for="item in mainNav"
          :key="item.to"
          :to="item.to"
          class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm text-zinc-600 hover:bg-zinc-50 hover:text-zinc-900"
          active-class="bg-indigo-50 text-indigo-700 font-medium hover:bg-indigo-50 hover:text-indigo-700"
        >
          <component :is="item.icon" :size="16" class="shrink-0" />
          {{ item.label }}
        </RouterLink>

        <p class="text-xs font-medium text-zinc-400 px-3 pt-4 pb-1 uppercase tracking-wide">设置</p>

        <RouterLink
          v-for="item in settingsNav"
          :key="item.to"
          :to="item.to"
          class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm text-zinc-600 hover:bg-zinc-50 hover:text-zinc-900"
          active-class="bg-indigo-50 text-indigo-700 font-medium hover:bg-indigo-50 hover:text-indigo-700"
        >
          <component :is="item.icon" :size="16" class="shrink-0" />
          {{ item.label }}
        </RouterLink>
      </nav>

      <!-- User -->
      <div class="px-3 pt-3 border-t border-zinc-100">
        <div class="flex items-center gap-3 px-3 py-2 rounded-lg hover:bg-zinc-50 cursor-pointer group" @click="logout">
          <div class="w-7 h-7 rounded-full bg-indigo-100 flex items-center justify-center text-indigo-700 text-xs font-semibold">
            {{ userInitial }}
          </div>
          <div class="flex-1 min-w-0">
            <p class="text-xs font-medium text-zinc-800 truncate">{{ userStore.nickname || '用户' }}</p>
          </div>
          <LogOut :size="14" class="text-zinc-400 group-hover:text-zinc-600 shrink-0" />
        </div>
      </div>
    </aside>

    <!-- Main -->
    <main class="flex-1 overflow-y-auto">
      <RouterView />
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { Cloud, Images, HardDrive, Layers, Code2, LogOut } from 'lucide-vue-next'
import { useUserStore } from '@/store/modules/user'

const router = useRouter()
const userStore = useUserStore()

const mainNav = [
  { to: '/files', icon: Images, label: '文件' },
]

const settingsNav = [
  { to: '/settings/drivers', icon: HardDrive, label: '存储驱动' },
  { to: '/settings/apps',    icon: Layers,    label: '应用管理' },
  { to: '/settings/api',     icon: Code2,     label: 'API 接口' },
]

const userInitial = computed(() =>
  (userStore.nickname || '用')[0].toUpperCase()
)

function logout() {
  userStore.logout()
  router.push({ name: 'login' })
}
</script>
