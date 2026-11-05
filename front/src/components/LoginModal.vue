<template>
  <Teleport to="body">
    <Transition name="fade">
      <div v-if="showLoginModal" class="fixed inset-0 z-[100] flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-ink/25 backdrop-blur-[3px]" />
        <div class="relative w-full max-w-[352px] border border-line bg-paper p-8">
          <!-- 标识 -->
          <div class="flex items-center gap-2.5">
            <span class="flex items-end gap-[2px] h-3.5">
              <i class="w-[2px] h-3.5 bg-ink" />
              <i class="w-[2px] h-2.5 bg-ink" />
              <i class="w-[2px] h-1.5 bg-ink" />
            </span>
            <span class="label-mono text-ink">pixwharf</span>
          </div>

          <h2 class="mt-6 text-[17px] font-medium tracking-[-0.01em] text-ink">登录后继续</h2>
          <p class="mt-1.5 text-[12px] leading-relaxed text-ink-soft">上传与管理图片需要一个账号。</p>

          <form class="mt-7 space-y-4" @submit.prevent="handleLogin">
            <label class="block">
              <span class="label-mono text-muted">账号</span>
              <div class="relative mt-2">
                <Phone :size="13" :stroke-width="1.6" class="absolute left-3 top-1/2 -translate-y-1/2 text-muted" />
                <input
                  v-model="form.account"
                  type="text"
                  placeholder="手机号"
                  autocomplete="username"
                  required
                  class="w-full border border-line bg-white py-2.5 pl-9 pr-3 text-[13px] text-ink placeholder:text-muted/70 focus:border-accent focus:outline-none"
                />
              </div>
            </label>

            <label class="block">
              <span class="label-mono text-muted">密码</span>
              <div class="relative mt-2">
                <Lock :size="13" :stroke-width="1.6" class="absolute left-3 top-1/2 -translate-y-1/2 text-muted" />
                <input
                  v-model="form.code"
                  type="password"
                  placeholder="••••••••"
                  autocomplete="current-password"
                  required
                  class="w-full border border-line bg-white py-2.5 pl-9 pr-3 text-[13px] text-ink placeholder:text-muted/70 focus:border-accent focus:outline-none"
                />
              </div>
            </label>

            <button
              type="submit"
              :disabled="loading"
              class="mt-2 flex h-9 w-full items-center justify-center gap-2 bg-ink text-[12.5px] text-paper hover:bg-black disabled:opacity-40"
            >
              <Loader2 v-if="loading" :size="13" class="animate-spin" />
              {{ loading ? '登录中' : '登录' }}
            </button>
          </form>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Phone, Lock, Loader2 } from '@lucide/vue'
import { login } from '@/api/user'
import { useUserStore } from '@/store/modules/user'
import { TOKEN_KEY } from '@/common/constant'
import { showLoginModal, notifyLoginSuccess } from '@/composables/useLoginModal'

const userStore = useUserStore()
const loading = ref(false)
const form = ref({ account: '', code: '' })

async function handleLogin() {
  if (!form.value.account || !form.value.code) return
  loading.value = true
  try {
    const res = await login(form.value)
    const { token, nickname, userId } = (res as any).data ?? res
    userStore.token = token
    userStore.nickname = nickname
    userStore.userId = userId
    localStorage.setItem(TOKEN_KEY, token)
    form.value = { account: '', code: '' }
    notifyLoginSuccess(token)
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.18s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
