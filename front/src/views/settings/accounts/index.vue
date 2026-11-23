<template>
  <div class="max-w-[860px] space-y-6 px-8 py-9 md:px-10">
    <div class="flex items-end justify-between gap-6">
      <div>
        <p class="label-mono text-muted">settings</p>
        <h1 class="mt-3 text-[22px] font-medium tracking-[-0.025em] text-ink">账号管理</h1>
        <p class="mt-1 text-[12.5px] text-ink-soft">管理用户角色与启用状态，仅管理员可见</p>
      </div>
      <div class="flex items-center gap-2 shrink-0">
        <div class="relative">
          <Search :size="13" :stroke-width="1.7" class="absolute left-2.5 top-1/2 -translate-y-1/2 text-muted" />
          <input
            v-model="keyword"
            type="text"
            placeholder="昵称 / 邮箱 / 手机号"
            class="h-8 w-[210px] border border-line bg-white pl-7 pr-3 text-[12px] text-ink placeholder:text-muted focus:border-line-strong focus:outline-none"
            @keyup.enter="reload"
          />
        </div>
        <button
          class="h-8 px-3 text-[11.5px] text-ink border border-line bg-white hover:border-line-strong"
          @click="reload"
        >
          搜索
        </button>
      </div>
    </div>

    <div class="border border-line bg-white">
      <div class="flex items-start justify-between gap-6 border-b border-line px-5 py-4">
        <div>
          <p class="text-[13px] font-medium text-ink">允许自动注册</p>
          <p class="mt-1 text-[11.5px] leading-relaxed text-ink-soft">
            验证码登录遇到未注册的账号时，自动创建新用户。关闭后只有已存在的账号能登录。
          </p>
        </div>
        <button
          type="button"
          role="switch"
          :aria-checked="registrationOpen"
          class="relative mt-0.5 h-5 w-9 shrink-0 border transition-colors disabled:opacity-40"
          :class="registrationOpen ? 'border-accent bg-accent' : 'border-line bg-zinc-100'"
          :disabled="savingSettings"
          @click="toggleRegistration"
        >
          <span
            class="absolute top-0.5 h-3.5 w-3.5 bg-white transition-all"
            :class="registrationOpen ? 'left-[18px]' : 'left-0.5'"
          />
        </button>
      </div>

      <div
        class="grid grid-cols-[1fr_88px_76px_116px_132px] items-center gap-4 border-b border-line bg-zinc-50 px-5 py-2.5"
      >
        <span class="label-mono text-muted">用户</span>
        <span class="label-mono text-muted">角色</span>
        <span class="label-mono text-muted">状态</span>
        <span class="label-mono text-muted">最后登录</span>
        <span class="label-mono text-right text-muted">操作</span>
      </div>

      <div v-if="loading" class="flex items-center justify-center py-16">
        <Loader2 :size="20" class="animate-spin text-zinc-300" />
      </div>

      <div v-else-if="!users.length" class="py-16 text-center">
        <Users :size="34" :stroke-width="1.4" class="mx-auto mb-3 text-zinc-200" />
        <p class="text-sm text-zinc-400">{{ keyword ? '没有匹配的用户' : '还没有用户' }}</p>
      </div>

      <div v-else class="divide-y divide-line">
        <div
          v-for="u in users"
          :key="u.id"
          class="grid grid-cols-[1fr_88px_76px_116px_132px] items-center gap-4 px-5 py-3.5 hover:bg-zinc-50"
        >
          <div class="flex min-w-0 items-center gap-3">
            <div class="grid h-7 w-7 shrink-0 place-items-center border border-line bg-paper text-accent">
              <span class="font-mono text-[10px] uppercase leading-none">{{ initial(u) }}</span>
            </div>
            <div class="min-w-0">
              <p class="flex items-center gap-1.5 truncate text-[12.5px] text-ink">
                {{ displayName(u) }}
                <span v-if="u.id === myId" class="label-mono text-muted">当前账号</span>
              </p>
              <p class="mt-0.5 truncate font-mono text-[10.5px] text-muted">
                #{{ u.id }}{{ contact(u) ? ' · ' + contact(u) : '' }}
              </p>
            </div>
          </div>

          <span
            class="label-mono w-fit border px-1.5 py-0.5"
            :class="u.group === GROUP_ADMIN
              ? 'border-accent/30 bg-accent-soft text-accent'
              : 'border-line bg-paper text-muted'"
          >
            {{ u.group === GROUP_ADMIN ? 'admin' : 'user' }}
          </span>

          <span class="flex items-center gap-1.5 text-[11.5px]" :class="u.enabled ? 'text-ink-soft' : 'text-danger'">
            <i class="h-1.5 w-1.5 rounded-full" :class="u.enabled ? 'bg-accent' : 'bg-danger'" />
            {{ u.enabled ? '启用' : '已禁用' }}
          </span>

          <span class="text-[11.5px] text-muted">{{ formatTime(u.last_login_at) }}</span>

          <div class="flex items-center justify-end gap-1">
            <template v-if="u.id === myId">
              <span class="text-[11px] text-muted">不可修改自己</span>
            </template>
            <template v-else>
              <button
                class="border border-line px-2 py-1 text-[11px] text-ink-soft hover:border-line-strong hover:text-ink disabled:opacity-40"
                :disabled="busyId === u.id"
                @click="toggleGroup(u)"
              >
                {{ u.group === GROUP_ADMIN ? '降为普通' : '设为管理员' }}
              </button>
              <button
                class="border px-2 py-1 text-[11px] disabled:opacity-40"
                :class="u.enabled
                  ? 'border-line text-danger hover:border-danger/40'
                  : 'border-line text-accent hover:border-accent/40'"
                :disabled="busyId === u.id"
                @click="toggleEnabled(u)"
              >
                {{ u.enabled ? '禁用' : '启用' }}
              </button>
            </template>
          </div>
        </div>
      </div>
    </div>

    <div class="flex items-center justify-between">
      <p class="text-[11.5px] text-muted">共 {{ total }} 个用户{{ keyword ? `（搜索：${keyword}）` : '' }}</p>
      <div class="flex items-center gap-2">
        <button
          class="h-7 border border-line bg-white px-2.5 text-[11.5px] text-ink-soft hover:border-line-strong disabled:opacity-40"
          :disabled="offset === 0 || loading"
          @click="go(-1)"
        >
          上一页
        </button>
        <span class="label-mono text-muted">{{ page }} / {{ pages }}</span>
        <button
          class="h-7 border border-line bg-white px-2.5 text-[11.5px] text-ink-soft hover:border-line-strong disabled:opacity-40"
          :disabled="offset + LIMIT >= total || loading"
          @click="go(1)"
        >
          下一页
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Search, Loader2, Users } from '@lucide/vue'
import { getSystemSettings, listUsers, updateSystemSettings, updateUser } from '@/api/account'
import type { SystemSettings } from '@/api/account/types'
import { GROUP_ADMIN, GROUP_DEFAULT, type AdminUser } from '@/types/account'
import { useUserStore } from '@/store/modules/user'
import { toast } from '@/composables/useToast'

const LIMIT = 20

const userStore = useUserStore()
const myId = computed(() => userStore.userId)

const users = ref<AdminUser[]>([])
const total = ref(0)
const offset = ref(0)
const keyword = ref('')
const loading = ref(false)
const busyId = ref(0)

const registrationOpen = ref(true)
const savingSettings = ref(false)

async function toggleRegistration() {
  savingSettings.value = true
  try {
    const next = !registrationOpen.value
    await updateSystemSettings({ registration_open: next })
    registrationOpen.value = next
    toast.success(next ? '已开启自动注册' : '已关闭自动注册')
  } catch {
    /* 拦截器已提示 */
  } finally {
    savingSettings.value = false
  }
}

const pages = computed(() => Math.max(1, Math.ceil(total.value / LIMIT)))
const page = computed(() => Math.floor(offset.value / LIMIT) + 1)

function displayName(u: AdminUser) {
  return u.nickname || u.email || u.phone || `用户 ${u.id}`
}

function contact(u: AdminUser) {
  return u.nickname ? u.email || u.phone || '' : ''
}

function initial(u: AdminUser) {
  return displayName(u).slice(0, 1).toUpperCase()
}

function formatTime(v: string) {
  if (!v || v.startsWith('0001-01-01')) return '从未登录'
  const d = new Date(v)
  if (Number.isNaN(d.getTime())) return v
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}

async function fetchUsers() {
  loading.value = true
  try {
    const res: any = await listUsers({
      q: keyword.value.trim() || undefined,
      limit: LIMIT,
      offset: offset.value,
    })
    const data = res?.data ?? res
    users.value = (data?.items ?? []) as AdminUser[]
    total.value = data?.total ?? 0
    // 删到空页时回退一页
    if (!users.value.length && offset.value > 0) {
      offset.value = Math.max(0, offset.value - LIMIT)
      await fetchUsers()
    }
  } catch {
    /* 拦截器已提示 */
  } finally {
    loading.value = false
  }
}

function reload() {
  offset.value = 0
  fetchUsers()
}

function go(step: number) {
  const next = offset.value + step * LIMIT
  if (next < 0) return
  offset.value = next
  fetchUsers()
}

async function patch(u: AdminUser, data: { enabled?: boolean; group?: string }, done: string) {
  busyId.value = u.id
  try {
    await updateUser(u.id, data)
    if (data.enabled !== undefined) u.enabled = data.enabled
    if (data.group !== undefined) u.group = data.group
    toast.success(done)
  } catch {
    /* 拦截器已提示 */
  } finally {
    busyId.value = 0
  }
}

function toggleGroup(u: AdminUser) {
  const toAdmin = u.group !== GROUP_ADMIN
  patch(u, { group: toAdmin ? GROUP_ADMIN : GROUP_DEFAULT }, toAdmin ? '已设为管理员' : '已降为普通用户')
}

function toggleEnabled(u: AdminUser) {
  const enabled = !u.enabled
  patch(u, { enabled }, enabled ? '账号已启用' : '账号已禁用')
}

async function fetchSettings() {
  try {
    const res: any = await getSystemSettings()
    const s = res?.data ?? res
    if (s) registrationOpen.value = s.registration_open
  } catch {
    /* 后端版本未开放时自动保持默认开启 */
  }
}

onMounted(() => {
  fetchSettings()
  fetchUsers()
})
</script>
