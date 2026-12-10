<template>
  <div class="w-full space-y-6 px-8 py-9 md:px-10">
    <div class="flex items-end justify-between gap-6">
      <div>
        <p class="label-mono text-muted">settings</p>
        <h1 class="mt-3 text-[22px] font-medium tracking-[-0.025em] text-ink">第三方登录</h1>
        <p class="mt-1 text-[12.5px] text-ink-soft">接入外部 OIDC 账号，用户可用已有身份一键登录</p>
      </div>
      <button
        class="flex h-8 shrink-0 items-center gap-1.5 bg-ink px-3 text-[11.5px] font-medium text-paper hover:bg-black"
        @click="openForm()"
      >
        <Plus :size="13" :stroke-width="1.8" />
        添加登录方式
      </button>
    </div>

    <div class="border border-line bg-white">
      <div v-if="loading" class="flex items-center justify-center py-16">
        <Loader2 :size="20" class="animate-spin text-zinc-300" />
      </div>

      <div v-else-if="!providers.length" class="px-8 py-16 text-center">
        <KeyRound :size="34" :stroke-width="1.4" class="mx-auto mb-3 text-zinc-200" />
        <p class="text-sm text-zinc-400">还没有配置第三方登录</p>
        <p class="mt-1.5 text-[11.5px] text-muted">
          支持任何标准 OIDC 服务，例如 Keycloak、Authentik、GitLab、Google
        </p>
      </div>

      <div v-else class="divide-y divide-line">
        <div v-for="p in providers" :key="p.id" class="group px-5 py-4 hover:bg-zinc-50">
          <div class="flex items-start gap-3">
            <div class="grid h-8 w-8 shrink-0 place-items-center border border-line bg-paper">
              <KeyRound :size="14" :stroke-width="1.6" class="text-accent" />
            </div>

            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-[13px] font-medium text-ink">{{ p.label }}</span>
                <span class="label-mono border border-line bg-paper px-1.5 py-0.5 text-muted">{{ p.name }}</span>
                <span
                  class="label-mono border px-1.5 py-0.5"
                  :class="p.enabled
                    ? 'border-accent/30 bg-accent-soft text-accent'
                    : 'border-line bg-paper text-muted'"
                >
                  {{ p.enabled ? '启用' : '停用' }}
                </span>
                <span v-if="p.auto_register" class="label-mono border border-line bg-paper px-1.5 py-0.5 text-muted">
                  首次登录自动注册
                </span>
                <span
                  v-if="!p.secret_set"
                  class="label-mono border border-danger/30 bg-danger/5 px-1.5 py-0.5 text-danger"
                >
                  未设置密钥
                </span>
              </div>
              <p class="mt-1.5 truncate font-mono text-[11px] text-ink-soft">{{ p.issuer }}</p>
              <p class="mt-0.5 truncate font-mono text-[10.5px] text-muted">
                client_id: {{ p.client_id }} · scopes: {{ p.scopes }}
              </p>
            </div>

            <div class="flex shrink-0 items-center gap-1">
              <button
                class="p-1.5 text-muted hover:text-ink"
                title="编辑"
                @click="openForm(p)"
              >
                <Pencil :size="13" :stroke-width="1.7" />
              </button>
              <button
                class="p-1.5 text-muted hover:text-danger"
                title="删除"
                @click="deleteTarget = p"
              >
                <Trash2 :size="13" :stroke-width="1.7" />
              </button>
            </div>
          </div>

          <div v-if="p.callback_url" class="mt-3 pl-11">
            <CopyRow label="回调地址 · 填到对方后台" :value="p.callback_url" />
          </div>
        </div>
      </div>
    </div>

    <p class="text-[11.5px] leading-relaxed text-muted">
      Issuer 必须是能访问 <span class="font-mono">/.well-known/openid-configuration</span> 的地址。
      用户登录后可在个人账号里绑定或解绑这些身份。
    </p>

    <!-- 表单弹层 -->
    <Teleport to="body">
      <div v-if="showForm" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-black/20 backdrop-blur-sm" @click="closeForm" />
        <div class="relative w-full max-w-lg border border-line bg-paper">
          <div class="flex items-center justify-between border-b border-line px-6 py-4">
            <h3 class="text-[15px] font-medium text-ink">{{ editing ? '编辑登录方式' : '添加登录方式' }}</h3>
            <button class="p-1.5 text-muted hover:text-ink" @click="closeForm">
              <X :size="16" :stroke-width="1.7" />
            </button>
          </div>

          <form class="space-y-4 px-6 py-5" @submit.prevent="submitForm">
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="label-mono mb-2 block text-muted">
                  标识 <span class="text-danger">*</span>
                </label>
                <input
                  v-model="form.name"
                  type="text"
                  placeholder="gitlab"
                  :disabled="!!editing"
                  class="w-full border border-line bg-white px-3 py-2 font-mono text-[12px] text-ink placeholder:text-muted focus:border-line-strong focus:outline-none disabled:bg-zinc-50 disabled:text-muted"
                />
                <p class="mt-1 text-[10.5px] text-muted">小写字母、数字、- 或 _，2–32 位，创建后不可改</p>
              </div>
              <div>
                <label class="label-mono mb-2 block text-muted">
                  显示名称 <span class="text-danger">*</span>
                </label>
                <input
                  v-model="form.label"
                  type="text"
                  placeholder="公司 GitLab"
                  class="w-full border border-line bg-white px-3 py-2 text-[12.5px] text-ink placeholder:text-muted focus:border-line-strong focus:outline-none"
                />
                <p class="mt-1 text-[10.5px] text-muted">登录按钮上显示的名字</p>
              </div>
            </div>

            <div>
              <label class="label-mono mb-2 block text-muted">
                Issuer <span class="text-danger">*</span>
              </label>
              <input
                v-model="form.issuer"
                type="text"
                placeholder="https://gitlab.example.com"
                class="w-full border border-line bg-white px-3 py-2 font-mono text-[12px] text-ink placeholder:text-muted focus:border-line-strong focus:outline-none"
              />
            </div>

            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="label-mono mb-2 block text-muted">
                  Client ID <span class="text-danger">*</span>
                </label>
                <input
                  v-model="form.client_id"
                  type="text"
                  class="w-full border border-line bg-white px-3 py-2 font-mono text-[12px] text-ink focus:border-line-strong focus:outline-none"
                />
              </div>
              <div>
                <label class="label-mono mb-2 block text-muted">
                  Client Secret <span v-if="!editing" class="text-danger">*</span>
                </label>
                <input
                  v-model="form.client_secret"
                  type="password"
                  :placeholder="editing ? '留空则不修改' : ''"
                  class="w-full border border-line bg-white px-3 py-2 font-mono text-[12px] text-ink placeholder:text-muted focus:border-line-strong focus:outline-none"
                />
              </div>
            </div>

            <div>
              <label class="label-mono mb-2 block text-muted">Scopes</label>
              <input
                v-model="form.scopes"
                type="text"
                placeholder="openid profile email"
                class="w-full border border-line bg-white px-3 py-2 font-mono text-[12px] text-ink placeholder:text-muted focus:border-line-strong focus:outline-none"
              />
            </div>

            <div class="flex items-center gap-6 pt-1">
              <label class="flex cursor-pointer items-center gap-2 text-[12px] text-ink-soft">
                <input v-model="form.auto_register" type="checkbox" class="h-3.5 w-3.5 accent-[var(--color-accent)]" />
                首次登录自动注册
              </label>
              <label class="flex cursor-pointer items-center gap-2 text-[12px] text-ink-soft">
                <input v-model="form.enabled" type="checkbox" class="h-3.5 w-3.5 accent-[var(--color-accent)]" />
                启用
              </label>
            </div>

            <div v-if="!editing" class="border border-line bg-white px-3 py-2.5">
              <p class="label-mono text-muted">回调地址</p>
              <p class="mt-1.5 font-mono text-[10.5px] leading-relaxed text-ink-soft">
                保存后自动生成，填到对方后台。需先配好 BASE_URL，否则会回落到 localhost。
              </p>
            </div>

            <div class="flex gap-3 pt-2">
              <button
                type="button"
                class="h-9 flex-1 border border-line bg-white text-[12.5px] text-ink-soft hover:border-line-strong"
                @click="closeForm"
              >
                取消
              </button>
              <button
                type="submit"
                :disabled="submitting"
                class="flex h-9 flex-1 items-center justify-center gap-2 bg-ink text-[12.5px] font-medium text-paper hover:bg-black disabled:opacity-50"
              >
                <Loader2 v-if="submitting" :size="13" class="animate-spin" />
                {{ editing ? '保存' : '添加' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>

    <!-- 删除确认 -->
    <Teleport to="body">
      <div v-if="deleteTarget" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-black/20 backdrop-blur-sm" @click="deleteTarget = null" />
        <div class="relative w-full max-w-sm border border-line bg-paper p-6">
          <h3 class="mb-2 text-[15px] font-medium text-ink">确认删除</h3>
          <p class="mb-5 text-[12.5px] leading-relaxed text-ink-soft">
            将删除登录方式
            <span class="font-medium text-ink">{{ deleteTarget.label }}</span>，
            已用该方式绑定的用户会无法再登录。仍有绑定时服务端会拒绝删除。
          </p>
          <div class="flex gap-3">
            <button
              class="h-9 flex-1 border border-line bg-white text-[12.5px] text-ink-soft hover:border-line-strong"
              @click="deleteTarget = null"
            >
              取消
            </button>
            <button
              class="flex h-9 flex-1 items-center justify-center gap-2 bg-danger text-[12.5px] font-medium text-white hover:opacity-90 disabled:opacity-50"
              :disabled="deleting"
              @click="doDelete"
            >
              <Loader2 v-if="deleting" :size="13" class="animate-spin" />
              删除
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { KeyRound, Plus, Pencil, Trash2, X, Loader2 } from '@lucide/vue'
import CopyRow from '@/views/settings/CopyRow.vue'
import { createProvider, deleteProvider, listProviders, updateProvider } from '@/api/provider'
import type { IdentityProvider, ProviderParams } from '@/types/provider'
import { toast } from '@/composables/useToast'

const providers = ref<IdentityProvider[]>([])
const loading = ref(false)
const showForm = ref(false)
const submitting = ref(false)
const editing = ref<IdentityProvider | null>(null)
const deleteTarget = ref<IdentityProvider | null>(null)
const deleting = ref(false)

const emptyForm = () => ({
  name: '',
  label: '',
  issuer: '',
  client_id: '',
  client_secret: '',
  scopes: 'openid profile email',
  auto_register: true,
  enabled: true,
})
const form = ref(emptyForm())

async function fetchAll() {
  loading.value = true
  try {
    const res: any = await listProviders()
    providers.value = res?.data?.items ?? res?.items ?? []
  } catch {
    /* 拦截器已提示 */
  } finally {
    loading.value = false
  }
}

function openForm(p?: IdentityProvider) {
  editing.value = p ?? null
  form.value = p
    ? {
        name: p.name,
        label: p.label,
        issuer: p.issuer,
        client_id: p.client_id,
        client_secret: '',
        scopes: p.scopes,
        auto_register: p.auto_register,
        enabled: p.enabled,
      }
    : emptyForm()
  showForm.value = true
}

function closeForm() {
  showForm.value = false
  editing.value = null
}

async function submitForm() {
  const f = form.value
  if (!f.label.trim() || !f.issuer.trim() || !f.client_id.trim()) {
    toast.error('显示名称、Issuer、Client ID 必填')
    return
  }
  if (!editing.value && !/^[a-z0-9_-]{2,32}$/.test(f.name.trim())) {
    toast.error('标识需为 2–32 位小写字母、数字、- 或 _')
    return
  }
  if (!editing.value && !f.client_secret.trim()) {
    toast.error('新增时必须填写 Client Secret')
    return
  }

  const params: ProviderParams = {
    label: f.label.trim(),
    issuer: f.issuer.trim(),
    client_id: f.client_id.trim(),
    scopes: f.scopes.trim(),
    auto_register: f.auto_register,
    enabled: f.enabled,
  }
  if (f.client_secret.trim()) params.client_secret = f.client_secret.trim()

  submitting.value = true
  try {
    if (editing.value) {
      const res: any = await updateProvider(editing.value.id, params)
      const updated: IdentityProvider = res?.data ?? res
      const idx = providers.value.findIndex(p => p.id === updated.id)
      if (idx !== -1) providers.value[idx] = updated
      toast.success('登录方式已更新')
    } else {
      params.name = f.name.trim()
      const res: any = await createProvider(params)
      providers.value.push(res?.data ?? res)
      toast.success('登录方式已添加')
    }
    closeForm()
  } catch {
    /* 拦截器已提示 */
  } finally {
    submitting.value = false
  }
}

async function doDelete() {
  if (!deleteTarget.value) return
  deleting.value = true
  try {
    await deleteProvider(deleteTarget.value.id)
    providers.value = providers.value.filter(p => p.id !== deleteTarget.value!.id)
    toast.success('登录方式已删除')
    deleteTarget.value = null
  } catch {
    /* 拦截器已提示 */
  } finally {
    deleting.value = false
  }
}

onMounted(fetchAll)
</script>
