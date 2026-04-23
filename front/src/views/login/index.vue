<template>
  <div class="min-h-screen bg-gradient-to-br from-slate-50 via-white to-indigo-50 flex items-center justify-center p-4">
    <div class="w-full max-w-sm">
      <!-- Logo -->
      <div class="text-center mb-8">
        <div class="inline-flex w-12 h-12 rounded-2xl bg-indigo-600 items-center justify-center mb-4 shadow-lg shadow-indigo-200">
          <Cloud :size="24" class="text-white" />
        </div>
        <h1 class="text-2xl font-bold text-zinc-900">ImgCloud</h1>
        <p class="mt-1 text-sm text-zinc-500">图片云存储管理系统</p>
      </div>

      <!-- Card -->
      <div class="bg-white rounded-2xl shadow-sm border border-zinc-100 p-8">
        <h2 class="text-base font-semibold text-zinc-900 mb-6">登录账户</h2>
        <form @submit.prevent="handleLogin" class="space-y-4">
          <div>
            <label class="block text-xs font-medium text-zinc-700 mb-1.5">手机号 / 账号</label>
            <Input
              v-model="form.account"
              placeholder="请输入手机号"
              type="text"
              autocomplete="username"
              required
            >
              <template #prefix><Phone :size="14" /></template>
            </Input>
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-700 mb-1.5">验证码 / 密码</label>
            <Input
              v-model="form.code"
              placeholder="请输入验证码"
              :type="showPassword ? 'text' : 'password'"
              autocomplete="current-password"
              required
            >
              <template #prefix><Lock :size="14" /></template>
            </Input>
          </div>
          <Button
            type="submit"
            class="w-full mt-2"
            size="lg"
            :loading="loading"
          >
            登录
          </Button>
        </form>
      </div>

      <p class="text-center text-xs text-zinc-400 mt-6">ImgCloud · 安全可靠的图片存储</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { Cloud, Phone, Lock } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import { useUserStore } from '@/store/modules/user'
import { toast } from '@/composables/useToast'

const router = useRouter()
const userStore = useUserStore()
const loading = ref(false)
const showPassword = ref(false)
const form = ref({ account: '', code: '' })

async function handleLogin() {
  if (!form.value.account || !form.value.code) return
  loading.value = true
  try {
    await userStore.login(form.value)
    toast.success('登录成功')
    router.push({ name: 'files' })
  } catch {
    // error handled by interceptor
  } finally {
    loading.value = false
  }
}
</script>
