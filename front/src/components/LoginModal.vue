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
          <p class="mt-1.5 text-[12px] leading-relaxed text-ink-soft">
            用手机号或邮箱验证身份，即可上传与管理图片。
          </p>

          <!-- 登录方式切换（与 auth 保持一致：动态验证码 / 邮箱验证码） -->
          <div class="mt-5 flex border border-line bg-white">
            <button
              v-for="m in METHODS"
              :key="m.key"
              type="button"
              class="h-8 flex-1 text-[12px] transition-colors"
              :class="mode === m.key ? 'bg-ink text-paper' : 'text-ink-soft hover:text-ink'"
              @click="switchMode(m.key)"
            >
              {{ m.label }}
            </button>
          </div>

          <form class="mt-4 space-y-4" @submit.prevent="handleSubmit">
            <!-- 账号 -->
            <label class="block">
              <span class="label-mono text-muted">{{ mode === 'otp' ? '手机号 / 邮箱' : '邮箱' }}</span>
              <div class="relative mt-2">
                <Phone v-if="mode === 'otp'" :size="13" :stroke-width="1.6" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted" />
                <Mail v-else :size="13" :stroke-width="1.6" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted" />
                <input
                  v-model="account"
                  :type="mode === 'otp' ? 'text' : 'email'"
                  autocomplete="username"
                  :placeholder="mode === 'otp' ? '手机号或邮箱' : '请输入邮箱'"
                  class="w-full border border-line bg-white py-2.5 pl-9 pr-3 text-[13px] text-ink placeholder:text-muted/70 focus:border-accent focus:outline-none"
                  @input="clearMessage"
                />
              </div>
            </label>

            <!-- 验证码 -->
            <label class="block">
              <span class="label-mono text-muted">{{ mode === 'otp' ? '动态验证码' : '邮件验证码' }}</span>
              <div class="mt-2 flex gap-2">
                <div class="relative flex-1">
                  <KeyRound :size="13" :stroke-width="1.6" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted" />
                  <input
                    v-model="code"
                    type="text"
                    inputmode="numeric"
                    pattern="[0-9]*"
                    maxlength="6"
                    autocomplete="one-time-code"
                    placeholder="6 位验证码"
                    class="w-full border border-line bg-white py-2.5 pl-9 pr-3 text-[13px] text-ink placeholder:text-muted/70 focus:border-accent focus:outline-none"
                    @input="clearMessage"
                  />
                </div>
                <button
                  v-if="mode === 'email'"
                  type="button"
                  :disabled="countdown > 0 || sending"
                  class="shrink-0 whitespace-nowrap border border-line px-3 text-[12px] text-ink-soft hover:border-line-strong disabled:opacity-40"
                  @click="handleSendCode"
                >
                  {{ countdown > 0 ? `${countdown}s` : '获取验证码' }}
                </button>
              </div>
            </label>

            <button
              type="submit"
              :disabled="loading"
              class="mt-1 flex h-9 w-full items-center justify-center gap-2 bg-ink text-[12.5px] text-paper hover:bg-black disabled:opacity-40"
            >
              <Loader2 v-if="loading" :size="13" class="animate-spin" />
              {{ loading ? '登录中' : '登录并继续' }}
            </button>
          </form>

          <!-- 错误就地展示，不再依赖底部 toast -->
          <p
            v-if="message"
            class="mt-3 min-h-[16px] text-[11.5px] leading-relaxed"
            :class="isError ? 'text-danger' : 'text-accent'"
          >
            {{ message }}
          </p>

          <!-- 第三方登录 -->
          <template v-if="providers.length">
            <div class="mt-4 flex items-center gap-3">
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
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { Globe, KeyRound, Loader2, Mail, Phone } from '@lucide/vue'
import {
  getFederatedProviders,
  loginWithEmailCode,
  loginWithOTP,
  sendVerificationCode,
} from '@/api/user'
import { useUserStore } from '@/store/modules/user'
import { TOKEN_KEY } from '@/common/constant'
import { showLoginModal, notifyLoginSuccess } from '@/composables/useLoginModal'

type Mode = 'otp' | 'email'

const METHODS: Array<{ key: Mode; label: string }> = [
  { key: 'otp', label: '动态验证码' },
  { key: 'email', label: '邮箱验证码' },
]

const userStore = useUserStore()
const mode = ref<Mode>('otp')
const loading = ref(false)
const sending = ref(false)
const countdown = ref(0)
const message = ref('')
const isError = ref(true)
const providers = ref<Array<{ name: string; label: string }>>([])
const account = ref('')
const code = ref('')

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

/** 用户开始改输入就清掉上一条提示，避免旧错误一直挂着 */
function clearMessage() {
  if (message.value) message.value = ''
}

function stopCountdown() {
  if (timer) {
    window.clearInterval(timer)
    timer = undefined
  }
  countdown.value = 0
}

function startCountdown() {
  countdown.value = 60
  timer = window.setInterval(() => {
    countdown.value -= 1
    if (countdown.value <= 0) stopCountdown()
  }, 1000)
}

function switchMode(next: Mode) {
  if (mode.value === next) return
  mode.value = next
  code.value = ''
  message.value = ''
  stopCountdown()
}

async function handleSendCode() {
  const target = account.value.trim()
  if (!target) {
    setMessage('请先填写邮箱')
    return
  }
  sending.value = true
  setMessage('')
  try {
    await sendVerificationCode(target, 'login')
    setMessage('验证码已发送，请查收', false)
    startCountdown()
  } catch (err: any) {
    setMessage(err?.friendlyMessage || '发送失败，请重试')
  } finally {
    sending.value = false
  }
}

async function handleSubmit() {
  const target = account.value.trim()
  const otp = code.value.trim()
  if (!target) {
    setMessage(mode.value === 'otp' ? '请先填写手机号或邮箱' : '请先填写邮箱')
    return
  }
  if (otp.length !== 6) {
    setMessage('请输入 6 位验证码')
    return
  }

  loading.value = true
  setMessage('')
  try {
    const res: any =
      mode.value === 'otp'
        ? await loginWithOTP(target, otp)
        : await loginWithEmailCode(target, otp)
    const { token, nickname, userId } = res?.data ?? res
    if (!token) throw new Error('登录响应缺少 token')

    userStore.token = token
    userStore.nickname = nickname
    userStore.userId = userId
    localStorage.setItem(TOKEN_KEY, token)
    void userStore.fetchProfile()

    account.value = ''
    code.value = ''
    stopCountdown()
    notifyLoginSuccess(token)
  } catch (err: any) {
    setMessage(err?.friendlyMessage || '登录失败，请重试')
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
