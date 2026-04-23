<template>
  <div class="p-8 max-w-2xl mx-auto space-y-6">
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-lg font-semibold text-zinc-900">应用管理</h1>
        <p class="text-sm text-zinc-500 mt-0.5">每个应用绑定一个存储驱动用于上传</p>
      </div>
      <button
        @click="openForm()"
        class="flex items-center gap-1.5 text-xs font-medium text-white bg-indigo-600 hover:bg-indigo-700 px-3 py-1.5 rounded-lg transition-colors"
      >
        <Plus :size="13" />
        添加应用
      </button>
    </div>

    <div class="bg-white rounded-xl border border-zinc-100">
      <div v-if="loading" class="flex items-center justify-center py-16">
        <Loader2 :size="20" class="animate-spin text-zinc-300" />
      </div>
      <div v-else-if="!apps.length" class="text-center py-16">
        <Layers :size="36" class="text-zinc-200 mx-auto mb-3" />
        <p class="text-sm text-zinc-400">还没有创建应用</p>
      </div>
      <div v-else class="divide-y divide-zinc-50">
        <div
          v-for="app in apps"
          :key="app.id"
          class="flex items-center gap-4 px-6 py-4 group hover:bg-zinc-50/50"
        >
          <div
            class="w-9 h-9 rounded-lg flex items-center justify-center shrink-0"
            :class="app.main ? 'bg-amber-50' : 'bg-zinc-50'"
          >
            <Star v-if="app.main" :size="16" class="text-amber-400" />
            <Box v-else :size="16" class="text-zinc-400" />
          </div>
          <div class="flex-1 min-w-0">
            <div class="flex items-center gap-2">
              <span class="text-sm font-medium text-zinc-800">{{ app.main ? '默认应用' : app.name }}</span>
              <span v-if="app.main" class="text-xs px-1.5 py-0.5 rounded bg-amber-50 text-amber-600">默认</span>
              <span v-if="app.description" class="text-xs text-zinc-400">{{ app.description }}</span>
            </div>
            <div class="flex items-center gap-3 mt-0.5">
              <p class="text-xs text-zinc-400 font-mono truncate max-w-[160px]">{{ app.key }}</p>
              <span v-if="app.driverId" class="text-xs text-zinc-400">驱动：{{ driverName(app.driverId) }}</span>
              <span v-else class="text-xs text-orange-400">未绑定驱动</span>
              <span v-if="app.dir" class="text-xs text-zinc-400">路径：{{ app.dir }}</span>
            </div>
          </div>
          <div class="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
            <button @click="openForm(app)" class="p-1.5 rounded-md hover:bg-zinc-100 text-zinc-400 hover:text-zinc-600" title="编辑">
              <Pencil :size="13" />
            </button>
            <button
              v-if="!app.main"
              @click="deleteTarget = app"
              class="p-1.5 rounded-md hover:bg-red-50 text-zinc-400 hover:text-red-500"
              title="删除"
            >
              <Trash2 :size="13" />
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- 表单弹层 -->
    <Teleport to="body">
      <div v-if="showForm" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-black/20 backdrop-blur-sm" @click="closeForm" />
        <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-md">
          <div class="flex items-center justify-between px-6 py-5 border-b border-zinc-100">
            <h3 class="text-base font-semibold text-zinc-900">
              {{ editing?.main ? '编辑默认应用' : editing ? '编辑应用' : '添加应用' }}
            </h3>
            <button @click="closeForm" class="p-1.5 rounded-lg hover:bg-zinc-100 text-zinc-400"><X :size="16" /></button>
          </div>
          <form @submit.prevent="submitForm" class="px-6 py-5 space-y-4">
            <div v-if="!editing">
              <label class="block text-xs font-medium text-zinc-700 mb-1.5">应用名称 <span class="text-red-400">*</span></label>
              <input v-model="form.name" type="text" placeholder="my-app" required class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400" />
            </div>
            <div>
              <label class="block text-xs font-medium text-zinc-700 mb-1.5">绑定存储驱动</label>
              <select v-model="form.driverId" class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400 bg-white">
                <option :value="0">不绑定</option>
                <option v-for="d in drivers" :key="d.id" :value="d.id">
                  {{ providerLabel(d.provider) }} · {{ d.bucket }}{{ d.region ? ' · ' + d.region : '' }}
                </option>
              </select>
            </div>
            <div>
              <label class="block text-xs font-medium text-zinc-700 mb-1.5">上传路径（可选）</label>
              <input v-model="form.dir" type="text" placeholder="images/" class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400" />
              <p class="text-xs text-zinc-400 mt-1">覆盖驱动的默认目录，留空则使用驱动配置</p>
            </div>
            <div>
              <label class="block text-xs font-medium text-zinc-700 mb-1.5">描述</label>
              <input v-model="form.description" type="text" placeholder="应用描述" class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400" />
            </div>
            <div class="flex gap-3 pt-2">
              <button type="button" @click="closeForm" class="flex-1 px-4 py-2 text-sm font-medium text-zinc-700 bg-zinc-100 hover:bg-zinc-200 rounded-lg transition-colors">取消</button>
              <button type="submit" :disabled="submitting" class="flex-1 px-4 py-2 text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700 disabled:opacity-50 rounded-lg transition-colors flex items-center justify-center gap-2">
                <Loader2 v-if="submitting" :size="14" class="animate-spin" />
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
        <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-sm p-6">
          <h3 class="text-base font-semibold text-zinc-900 mb-2">确认删除</h3>
          <p class="text-sm text-zinc-500 mb-5">
            将删除应用 <span class="font-medium text-zinc-700">{{ deleteTarget.name }}</span>，此操作不可撤销。
          </p>
          <div class="flex gap-3">
            <button @click="deleteTarget = null" class="flex-1 px-4 py-2 text-sm font-medium text-zinc-700 bg-zinc-100 hover:bg-zinc-200 rounded-lg">取消</button>
            <button @click="doDelete" :disabled="deleting" class="flex-1 px-4 py-2 text-sm font-medium text-white bg-red-500 hover:bg-red-600 disabled:opacity-50 rounded-lg flex items-center justify-center gap-2">
              <Loader2 v-if="deleting" :size="14" class="animate-spin" />
              删除
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Layers, Plus, Star, Box, Pencil, Trash2, X, Loader2 } from 'lucide-vue-next'
import { getAppList, addApp, updateApp, deleteApp } from '@/api/app'
import { getDriverList } from '@/api/driver'
import type { AppInfo, AddAppParams, UpdateAppParams } from '@/types/app'
import type { DriverInfo } from '@/types/driver'
import { PROVIDERS } from '@/types/driver'
import { toast } from '@/composables/useToast'

const apps = ref<AppInfo[]>([])
const drivers = ref<DriverInfo[]>([])
const loading = ref(false)
const showForm = ref(false)
const submitting = ref(false)
const editing = ref<AppInfo | null>(null)
const deleteTarget = ref<AppInfo | null>(null)
const deleting = ref(false)

const emptyForm = () => ({ name: '', driverId: 0, dir: '', description: '' })
const form = ref(emptyForm())

function providerLabel(p: string) {
  return PROVIDERS.find(x => x.value === p)?.label ?? p
}
function driverName(id: number) {
  const d = drivers.value.find(d => d.id === id)
  return d ? `${providerLabel(d.provider)} · ${d.bucket}` : `#${id}`
}

async function fetchAll() {
  loading.value = true
  try {
    const [appsRes, driversRes] = await Promise.all([getAppList(), getDriverList()])
    const list: AppInfo[] = ((appsRes as any).data ?? appsRes) || []
    apps.value = [...list.filter(a => a.main), ...list.filter(a => !a.main)]
    drivers.value = ((driversRes as any).data ?? driversRes) || []
  } catch { /**/ }
  finally { loading.value = false }
}

function openForm(app?: AppInfo) {
  editing.value = app ?? null
  form.value = app
    ? { name: app.name, driverId: app.driverId, dir: app.dir, description: app.description }
    : emptyForm()
  showForm.value = true
}

function closeForm() { showForm.value = false; editing.value = null }

async function submitForm() {
  submitting.value = true
  try {
    if (editing.value) {
      const params: UpdateAppParams = {
        driverId: form.value.driverId,
        dir: form.value.dir,
        description: form.value.description,
      }
      const res = await updateApp(editing.value.id, params)
      const updated: AppInfo = (res as any).data ?? res
      const idx = apps.value.findIndex(a => a.id === updated.id)
      if (idx !== -1) apps.value[idx] = { ...updated, main: apps.value[idx].main }
      toast.success('应用已更新')
    } else {
      const params: AddAppParams = {
        name: form.value.name,
        driverId: form.value.driverId,
        dir: form.value.dir,
        description: form.value.description,
      }
      const res = await addApp(params)
      apps.value.push((res as any).data ?? res)
      toast.success('应用已创建')
    }
    closeForm()
  } catch { /**/ }
  finally { submitting.value = false }
}

async function doDelete() {
  if (!deleteTarget.value) return
  deleting.value = true
  try {
    await deleteApp(deleteTarget.value.id)
    apps.value = apps.value.filter(a => a.id !== deleteTarget.value!.id)
    toast.success('应用已删除')
    deleteTarget.value = null
  } catch { toast.error('删除失败') }
  finally { deleting.value = false }
}

onMounted(fetchAll)
</script>
