<template>
  <Teleport to="body">
    <Transition name="fade">
      <div v-if="showLoginModal" class="fixed inset-0 z-[100] flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-ink/25 backdrop-blur-[3px]" />
        <div class="relative w-full max-w-[372px] border border-line bg-paper p-8">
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
          <p class="mt-1.5 text-[12px] leading-relaxed text-ink-soft">用手机号或邮箱验证身份，即可上传与管理图片。</p>

          <!-- 账号 -->
          <form class="mt-6 space-y-4" @submit.prevent="handleSubmit">
            <label class="block">
              <span class="label-mono text-muted">手机号 / 邮箱</span>
              <div class="relative mt-2">
                <Phone :size="13" :stroke-width="1.6" class="absolute left-3 top-1/2 -translate-y-1/2 text-muted" />
                <input
                  v-model="form.target"
                  type="text"
                  autocomplete="username"
                  placeholder="手机号或邮箱"
                  required
                  class="w-full border border-line bg-white py-2.5 pl-9 pr-3 text-[13px] text-ink placeholder:text-muted/70 focus:border-accent focus:outline-none"
                />
              </div>
            </label>

            <!-- 动态验证码 -->
            <label class="block">
              <span class="label-mono text-muted">动态验证码</span>
              <div class="relative mt-2">
                <KeyRound :size="13" :stroke-width="1.6" class="absolute left-3 top-1/2 -translate-y-1/2 text-muted" />
                <input
                  v-model="form.code"
                  type="text"
                  inputmode="numeric"
                  pattern="[0-9]*"
                  maxlength="6"
                  autocomplete="one-time-code"
                  placeholder="6 位验证码"
                  required
                  class="w-full border border-line bg-white py-2.5 pl-9 pr-3 text-[13px] text-ink placeholder:text-muted/70 focus:border-accent focus:outline-none"
                />
              </div>
            </label>

            <button
              type="submit"
              :disabled="loading || sending"
              class="mt-1 flex h-9 w-full items-center justify-center gap-2 bg-ink text-[12.5px] text-paper hover:bg-black disabled:opacity-40"
            >
              <Loader2 v-if="loading" :size="13" class="animate-spin" />
              {{ loading ? '登录中' : '登录并继续' }}
            </button>
          </form>

          <!-- 获取验证码 -->
          <div class="mt-4 flex items-center gap-3">
            <span class="h-px flex-1 bg-line" />
            <span class="label-mono text-muted">或</span>
            <span class="h-px flex-1 bg-line" />
          </div>
          <button
            type="button"
            :disabled="countdown > 0 || sending"
            class="mt-4 flex h-9 w-full items-center justify-center gap-2 border border-line text-[12.5px] text-ink-soft hover:border-line-strong disabled:opacity-40"
            @click="handleSendCode"
          >
            <Loader2 v-if="sending" :size="13" class="animate-spin" />
            {{ countdown > 0 ? `${countdown}s 后可重发` : '获取验证码' }}
          </button>

          <!-- 第三方登录 -->
          <template v-if="providers.length">
            <div class="mt-5 flex items-center gap-3">
              <span class="h-px flex-1 bg-line" />
              <span class="label-mono text-muted">第三方登录</span>
              <span class="h-px flex-1 bg-line" />
            </div>
            <button
              v-for="p in providers"
              :key="p.name"
              type="button"
              class="mt-3 flex h-9 w-full items-center justify-center gap-2 border border-line text-[12.5px] text-ink-soft hover:border-line-strong"
              @click="loginWithProvider(p.name)"
            >
              <Globe :size="13" :stroke-width="1.6" class="text-muted" />
              使用 {{ p.label }} 登录
            </button>
          </template>

          <p v-if="message" class="mt-4 text-[11.5px] leading-relaxed" :class="isError ? 'text-danger' : 'text-accent'">
            {{ message }}
          </p>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { Phone, KeyRound, Globe, Loader2 } from '@lucide/vue'
import { codeLogin, getFederatedProviders, sendVerificationCode } from '@/api/user'
import { useUserStore } from '@/store/modules/user'
import { TOKEN_KEY } from '@/common/constant'
import { showLoginModal, notifyLoginSuccess } from '@/composables/useLoginModal'
import { toast } from '@/composables/useToast'

const userStore = useUserStore()
const loading = ref(false)
const sending = ref(false)
const countdown = ref(0)
const message = ref('')
const isError = ref(true)
const providers = ref<Array<{ name: string; label: string }>>([])
const form = ref({ target: '', code: '' })

let timer: number | undefined

onMounted(async () => {
  try {
    const res: any = await getFederatedProviders()
    providers.value = (res?.data ?? res) ?? []
  } catch {
    /* 第三方登录不可用时静默降级 */
  }
})

onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
})

function setMessage(text: string, error = true) {
  message.value = text
  isError.value = error
}

function startCountdown() {
  countdown.value = 60
  timer = window.setInterval(() => {
    countdown.value -= 1
    if (countdown.value <= 0) {
      window.clearInterval(timer)
      timer = undefined
    }
  }, 1000)
}

async function handleSendCode() {
  if (!form.value.target) {
    setMessage('请先填写手机号或邮箱')
    return
  }
  sending.value = true
  try {
    await sendVerificationCode(form.value.target.trim(), 'login')
    setMessage('验证码已发送，请注意查收', false)
    startCountdown()
  } catch {
    /* 拦截器已提示 */
  } finally {
    sending.value = false
  }
}

async function handleSubmit() {
  if (!form.value.target || !form.value.code) return
  loading.value = true
  try {
    const res: any = await codeLogin(form.value.target.trim(), form.value.code.trim())
    const { token, nickname, userId } = res?.data ?? res
    userStore.token = token
    userStore.nickname = nickname
    userStore.userId = userId
    localStorage.setItem(TOKEN_KEY, token)
    form.value = { target: '', code: '' }
    if (timer) {
      window.clearInterval(timer)
      timer = undefined
    }
    countdown.value = 0
    notifyLoginSuccess(token)
  } catch {
    /* 拦截器已提示 */
  } finally {
    loading.value = false
  }
}

function loginWithProvider(name: string) {
  const url = `/api/auth/federated/${encodeURIComponent(name)}/login`
  window.location.href = url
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
