<template>
  <Teleport to="body">
    <Transition name="fade">
      <div v-if="showLoginModal" class="fixed inset-0 z-[100] flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-black/30 backdrop-blur-sm" />
        <div class="relative bg-white rounded-2xl shadow-2xl w-full max-w-sm p-8">
          <!-- 图标 -->
          <div class="text-center mb-6">
            <div class="inline-flex w-11 h-11 rounded-xl bg-indigo-600 items-center justify-center mb-3 shadow-lg shadow-indigo-200">
              <Cloud :size="20" class="text-white" />
            </div>
            <h2 class="text-lg font-semibold text-zinc-900">登录已失效</h2>
            <p class="text-sm text-zinc-400 mt-1">请重新登录以继续操作</p>
          </div>

          <form @submit.prevent="handleLogin" class="space-y-4">
            <div>
              <label class="block text-xs font-medium text-zinc-700 mb-1.5">手机号 / 账号</label>
              <div class="relative">
                <Phone :size="14" class="absolute left-3 top-1/2 -translate-y-1/2 text-zinc-400" />
                <input
                  v-model="form.account"
                  type="text"
                  placeholder="请输入手机号"
                  autocomplete="username"
                  required
                  class="w-full text-sm pl-9 pr-3 py-2.5 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400"
                />
              </div>
            </div>
            <div>
              <label class="block text-xs font-medium text-zinc-700 mb-1.5">密码</label>
              <div class="relative">
                <Lock :size="14" class="absolute left-3 top-1/2 -translate-y-1/2 text-zinc-400" />
                <input
                  v-model="form.code"
                  type="password"
                  placeholder="请输入密码"
                  autocomplete="off"
                  required
                  class="w-full text-sm pl-9 pr-3 py-2.5 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400"
                />
              </div>
            </div>
            <button
              type="submit"
              :disabled="loading"
              class="w-full py-2.5 text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700 disabled:opacity-50 rounded-lg transition-colors flex items-center justify-center gap-2 mt-2"
            >
              <Loader2 v-if="loading" :size="14" class="animate-spin" />
              登录
            </button>
          </form>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Cloud, Phone, Lock, Loader2 } from 'lucide-vue-next'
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
.fade-enter-active, .fade-leave-active {
  transition: opacity 0.2s ease;
}
.fade-enter-from, .fade-leave-to {
  opacity: 0;
}
</style>
