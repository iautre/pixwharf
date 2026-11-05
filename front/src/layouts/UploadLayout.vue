<template>
  <div class="min-h-screen flex flex-col bg-paper">
    <header class="h-14 shrink-0 border-b border-line">
      <div class="h-full px-6 md:px-10 flex items-center justify-between">
        <!-- 标识：三根码头桩 -->
        <RouterLink to="/" class="flex items-center gap-2.5 group">
          <span class="flex items-end gap-[2px] h-3.5">
            <i class="w-[2px] h-3.5 bg-ink" />
            <i class="w-[2px] h-2.5 bg-ink" />
            <i class="w-[2px] h-1.5 bg-ink" />
          </span>
          <span class="label-mono text-ink">pixwharf</span>
        </RouterLink>

        <div class="flex items-center gap-1">
          <RouterLink
            to="/console/files"
            class="label-mono tracking-[0.16em] text-ink-soft hover:text-ink px-2.5 py-1.5"
          >
            控制台
          </RouterLink>

          <span class="w-px h-3 bg-line mx-2" />

          <button
            v-if="!userStore.isLoggedIn"
            class="label-mono tracking-[0.16em] text-accent hover:text-accent-hover px-2.5 py-1.5"
            @click="login"
          >
            登录
          </button>
          <RouterLink
            v-else
            to="/console/files"
            class="w-6 h-6 grid place-items-center border border-line bg-white text-accent hover:border-line-strong"
            :title="userStore.nickname || '已登录'"
          >
            <span class="font-mono text-[10px] uppercase leading-none">{{ initial }}</span>
          </RouterLink>
        </div>
      </div>
    </header>

    <RouterView />

    <footer class="shrink-0 px-6 md:px-10 pb-6">
      <div class="flex items-center justify-between label-mono text-muted/70">
        <span>pixwharf</span>
        <span>images, quietly kept</span>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useUserStore } from '@/store/modules/user'
import { requireLogin } from '@/composables/useLoginModal'

const userStore = useUserStore()

const initial = computed(() => (userStore.nickname || '·').slice(0, 1).toUpperCase())

function login() {
  requireLogin()
}
</script>
