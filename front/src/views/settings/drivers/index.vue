<template>
  <div class="p-8 max-w-2xl mx-auto space-y-6">
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-lg font-semibold text-zinc-900">存储驱动</h1>
        <p class="text-sm text-zinc-500 mt-0.5">配置 OSS / COS / 本地存储</p>
      </div>
      <button
        @click="openForm()"
        class="flex items-center gap-1.5 text-xs font-medium text-white bg-indigo-600 hover:bg-indigo-700 px-3 py-1.5 rounded-lg transition-colors"
      >
        <Plus :size="13" />
        添加驱动
      </button>
    </div>

    <div class="bg-white rounded-xl border border-zinc-100">
      <div v-if="loading" class="flex items-center justify-center py-16">
        <Loader2 :size="20" class="animate-spin text-zinc-300" />
      </div>
      <div v-else-if="!drivers.length" class="text-center py-16">
        <HardDrive :size="36" class="text-zinc-200 mx-auto mb-3" />
        <p class="text-sm text-zinc-400">还没有配置存储驱动</p>
      </div>
      <div v-else class="divide-y divide-zinc-50">
        <div
          v-for="d in drivers"
          :key="d.id"
          class="flex items-center gap-4 px-6 py-4 group hover:bg-zinc-50/50"
        >
          <div class="w-9 h-9 rounded-lg bg-indigo-50 flex items-center justify-center shrink-0">
            <Cloud :size="16" class="text-indigo-500" />
          </div>
          <div class="flex-1 min-w-0">
            <div class="flex items-center gap-2">
              <span class="text-sm font-medium text-zinc-800">{{ providerLabel(d.provider) }}</span>
              <span class="text-xs px-1.5 py-0.5 rounded bg-zinc-100 text-zinc-500">{{ d.provider }}</span>
              <span v-if="d.status === 1" class="text-xs px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-600">启用</span>
              <span v-else class="text-xs px-1.5 py-0.5 rounded bg-zinc-100 text-zinc-400">停用</span>
            </div>
            <p class="text-xs text-zinc-400 mt-0.5 truncate">
              {{ d.provider === 'local' ? d.dir : d.bucket }}{{ d.region ? ' · ' + d.region : '' }}{{ d.domain ? ' · ' + d.domain : '' }}
            </p>
          </div>
          <div class="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
            <button @click="openMigrate(d)" class="p-1.5 rounded-md hover:bg-indigo-50 text-zinc-400 hover:text-indigo-500" title="迁移">
              <ArrowRightLeft :size="13" />
            </button>
            <button @click="openForm(d)" class="p-1.5 rounded-md hover:bg-zinc-100 text-zinc-400 hover:text-zinc-600" title="编辑">
              <Pencil :size="13" />
            </button>
            <button @click="deleteTarget = d" class="p-1.5 rounded-md hover:bg-red-50 text-zinc-400 hover:text-red-500" title="删除">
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
        <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-lg max-h-[90vh] overflow-y-auto">
          <div class="flex items-center justify-between px-6 py-5 border-b border-zinc-100 sticky top-0 bg-white z-10">
            <h3 class="text-base font-semibold text-zinc-900">{{ editing ? '编辑驱动' : '添加存储驱动' }}</h3>
            <button @click="closeForm" class="p-1.5 rounded-lg hover:bg-zinc-100 text-zinc-400"><X :size="16" /></button>
          </div>
          <form @submit.prevent="submitForm" class="px-6 py-5 space-y-4">
            <div>
              <label class="block text-xs font-medium text-zinc-700 mb-1.5">存储提供商</label>
              <select v-model="form.provider" class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400 bg-white">
                <option v-for="p in PROVIDERS" :key="p.value" :value="p.value">{{ p.label }}</option>
              </select>
            </div>
            <div v-if="!isLocal" class="grid grid-cols-2 gap-3">
              <div>
                <label class="block text-xs font-medium text-zinc-700 mb-1.5">Bucket <span class="text-red-400">*</span></label>
                <input v-model="form.bucket" type="text" placeholder="my-bucket" required class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400" />
              </div>
              <div>
                <label class="block text-xs font-medium text-zinc-700 mb-1.5">Region</label>
                <input v-model="form.region" type="text" :placeholder="isCOS ? 'ap-guangzhou' : 'oss-cn-hangzhou'" class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400" />
              </div>
            </div>
            <div v-if="!isLocal">
              <label class="block text-xs font-medium text-zinc-700 mb-1.5">Endpoint</label>
              <input v-model="form.endpoint" type="text" :placeholder="isCOS ? 'https://bucket-appid.cos.ap-guangzhou.myqcloud.com' : 'https://oss-cn-hangzhou.aliyuncs.com'" class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400" />
            </div>
            <div v-if="!isLocal">
              <label class="block text-xs font-medium text-zinc-700 mb-1.5">STS Endpoint</label>
              <input v-model="form.stsEndpoint" type="text" :placeholder="isCOS ? 'https://sts.tencentcloudapi.com' : 'https://sts.aliyuncs.com'" class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400" />
            </div>
            <div v-if="!isLocal" class="grid grid-cols-2 gap-3">
              <div>
                <label class="block text-xs font-medium text-zinc-700 mb-1.5">{{ isCOS ? 'SecretId' : 'AccessKey ID' }} <span class="text-red-400">*</span></label>
                <input v-model="form.key" type="text" :placeholder="isCOS ? 'AKID...' : 'LTAI5t...'" required class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400" />
              </div>
              <div>
                <label class="block text-xs font-medium text-zinc-700 mb-1.5">{{ isCOS ? 'SecretKey' : 'AccessKey Secret' }} <span class="text-red-400">*</span></label>
                <input v-model="form.secret" type="password" placeholder="••••••••" required class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400" />
              </div>
            </div>
            <div class="grid grid-cols-2 gap-3">
              <div>
                <label class="block text-xs font-medium text-zinc-700 mb-1.5">{{ isLocal ? '本地根目录 Dir' : '上传目录 Dir' }} <span v-if="isLocal" class="text-red-400">*</span></label>
                <input v-model="form.dir" type="text" :placeholder="isLocal ? '/data/imgcloud' : 'images/'" :required="isLocal" class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400" />
              </div>
              <div v-if="!isLocal">
                <label class="block text-xs font-medium text-zinc-700 mb-1.5">图片样式 Style</label>
                <input v-model="form.style" type="text" :placeholder="isCOS ? 'imageMogr2/format/webp' : 'webp'" class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400" />
              </div>
            </div>
            <div v-if="!isLocal">
              <label class="block text-xs font-medium text-zinc-700 mb-1.5">访问域名 Domain</label>
              <input v-model="form.domain" type="text" placeholder="https://img.example.com" class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400" />
            </div>
            <div v-if="!isLocal">
              <label class="block text-xs font-medium text-zinc-700 mb-1.5">CDN 域名</label>
              <input v-model="form.cdn" type="text" placeholder="https://cdn.example.com" class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400" />
            </div>
            <div v-if="!isLocal" class="pt-2 border-t border-zinc-100">
              <p class="text-xs font-medium text-zinc-500 mb-3">STS AssumeRole（可选）</p>
              <div class="space-y-3">
                <div>
                  <label class="block text-xs font-medium text-zinc-700 mb-1.5">Duration（秒）</label>
                  <input v-model.number="form.durationSeconds" type="number" placeholder="3600" class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400" />
                </div>
                <div>
                  <label class="block text-xs font-medium text-zinc-700 mb-1.5">RoleArn</label>
                  <input v-model="form.roleArn" type="text" placeholder="acs:ram::UID:role/name" class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400" />
                </div>
                <div>
                  <label class="block text-xs font-medium text-zinc-700 mb-1.5">RoleSessionName</label>
                  <input v-model="form.roleSessionName" type="text" placeholder="imgcloud-session" class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400" />
                </div>
              </div>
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
            将删除驱动 <span class="font-medium text-zinc-700">{{ providerLabel(deleteTarget.provider) }}（{{ deleteTarget.bucket }}）</span>，此操作不可撤销。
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

    <!-- 迁移弹窗 -->
    <Teleport to="body">
      <div v-if="migrateSource" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-black/20 backdrop-blur-sm" @click="closeMigrate" />
        <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-md p-6">
          <h3 class="text-base font-semibold text-zinc-900 mb-1">迁移文件</h3>
          <p class="text-sm text-zinc-500 mb-5">
            从 <span class="font-medium text-zinc-700">{{ providerLabel(migrateSource.provider) }}（{{ migrateSource.provider === 'local' ? migrateSource.dir : migrateSource.bucket }}）</span> 把所有未删除文件迁移到目标存储，衍生图会在目标存储重新生成。
          </p>
          <div class="space-y-4 mb-5">
            <div>
              <label class="block text-xs font-medium text-zinc-700 mb-1.5">目标驱动 <span class="text-red-400">*</span></label>
              <select v-model="migrateTargetId" class="w-full text-sm px-3 py-2 border border-zinc-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-400 bg-white">
                <option :value="0">请选择目标驱动</option>
                <option v-for="d in migrateTargets" :key="d.id" :value="d.id">
                  {{ providerLabel(d.provider) }} · {{ d.provider === 'local' ? d.dir : d.bucket }}{{ d.region ? ' · ' + d.region : '' }}
                </option>
              </select>
            </div>
            <label class="flex items-center gap-2 text-sm text-zinc-700 cursor-pointer">
              <input v-model="migrateDeleteSource" type="checkbox" class="rounded border-zinc-300 text-indigo-600 focus:ring-indigo-500/20" />
              迁移成功后删除源存储中的文件
            </label>
            <div v-if="migrateResult" class="rounded-lg bg-zinc-50 border border-zinc-100 px-4 py-3 text-xs text-zinc-600 space-y-1">
              <div class="flex justify-between"><span>总计</span><span class="font-medium text-zinc-800">{{ migrateResult.total }}</span></div>
              <div class="flex justify-between"><span class="text-emerald-600">已迁移</span><span class="font-medium">{{ migrateResult.migrated }}</span></div>
              <div class="flex justify-between"><span>已跳过</span><span>{{ migrateResult.skipped }}</span></div>
              <div class="flex justify-between"><span class="text-red-500">失败</span><span class="font-medium">{{ migrateResult.failed }}</span></div>
              <div v-if="migrateResult.failures?.length" class="mt-2 pt-2 border-t border-zinc-200 max-h-32 overflow-y-auto space-y-1">
                <div v-for="(f, i) in migrateResult.failures" :key="i" class="text-zinc-500 truncate" :title="f.error">
                  #{{ f.fileId }} {{ f.path }} - {{ f.error }}
                </div>
              </div>
            </div>
          </div>
          <div class="flex gap-3">
            <button @click="closeMigrate" class="flex-1 px-4 py-2 text-sm font-medium text-zinc-700 bg-zinc-100 hover:bg-zinc-200 rounded-lg">{{ migrateResult ? '关闭' : '取消' }}</button>
            <button v-if="!migrateResult" @click="doMigrate" :disabled="migrating || !migrateTargetId" class="flex-1 px-4 py-2 text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700 disabled:opacity-50 rounded-lg flex items-center justify-center gap-2">
              <Loader2 v-if="migrating" :size="14" class="animate-spin" />
              开始迁移
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted } from 'vue'
import { HardDrive, Plus, Cloud, Pencil, Trash2, X, Loader2, ArrowRightLeft } from 'lucide-vue-next'
import { getDriverList, addDriver, updateDriver, deleteDriver, migrateDriver } from '@/api/driver'
import type { DriverInfo, DriverParams, MigrationResult } from '@/types/driver'
import { PROVIDERS } from '@/types/driver'
import { toast } from '@/composables/useToast'

const drivers = ref<DriverInfo[]>([])
const loading = ref(false)
const showForm = ref(false)
const submitting = ref(false)
const editing = ref<DriverInfo | null>(null)
const deleteTarget = ref<DriverInfo | null>(null)
const deleting = ref(false)

const emptyForm = (): DriverParams => ({
  provider: 'oss', bucket: '', region: '', endpoint: '', stsEndpoint: '',
  key: '', secret: '', dir: '', style: '', domain: '', cdn: '',
  durationSeconds: undefined, roleArn: undefined, roleSessionName: undefined,
})
const form = ref<DriverParams>(emptyForm())
const isLocal = computed(() => form.value.provider === 'local')
const isCOS = computed(() => form.value.provider === 'cos')

function providerLabel(p: string) {
  return PROVIDERS.find(x => x.value === p)?.label ?? p
}

async function fetchDrivers() {
  loading.value = true
  try {
    const res = await getDriverList()
    drivers.value = ((res as any).data ?? res) || []
  } catch { /**/ }
  finally { loading.value = false }
}

function openForm(driver?: DriverInfo) {
  editing.value = driver ?? null
  form.value = driver ? {
    provider: driver.provider, bucket: driver.bucket, region: driver.region,
    endpoint: driver.endpoint, stsEndpoint: driver.stsEndpoint,
    key: driver.key, secret: driver.secret, dir: driver.dir,
    style: driver.style, domain: driver.domain, cdn: driver.cdn,
    durationSeconds: driver.assumeRole?.durationSeconds,
    roleArn: driver.assumeRole?.roleArn,
    roleSessionName: driver.assumeRole?.roleSessionName,
  } : emptyForm()
  showForm.value = true
}

function closeForm() { showForm.value = false; editing.value = null }

async function submitForm() {
  submitting.value = true
  try {
    const params: DriverParams = {
      ...form.value,
      durationSeconds: form.value.durationSeconds || undefined,
      roleArn: form.value.roleArn || undefined,
      roleSessionName: form.value.roleSessionName || undefined,
    }
    if (params.provider === 'local') {
      params.bucket = ''
      params.region = ''
      params.endpoint = ''
      params.stsEndpoint = ''
      params.key = ''
      params.secret = ''
      params.style = ''
      params.domain = ''
      params.cdn = ''
      params.durationSeconds = undefined
      params.roleArn = undefined
      params.roleSessionName = undefined
    }
    if (editing.value) {
      const res = await updateDriver(editing.value.id, params)
      const updated: DriverInfo = (res as any).data ?? res
      const idx = drivers.value.findIndex(d => d.id === updated.id)
      if (idx !== -1) drivers.value[idx] = updated
      toast.success('驱动已更新')
    } else {
      const res = await addDriver(params)
      drivers.value.unshift((res as any).data ?? res)
      toast.success('驱动已添加')
    }
    closeForm()
  } catch { /**/ }
  finally { submitting.value = false }
}

async function doDelete() {
  if (!deleteTarget.value) return
  deleting.value = true
  try {
    await deleteDriver(deleteTarget.value.id)
    drivers.value = drivers.value.filter(d => d.id !== deleteTarget.value!.id)
    toast.success('驱动已删除')
    deleteTarget.value = null
  } catch { toast.error('删除失败') }
  finally { deleting.value = false }
}

const migrateSource = ref<DriverInfo | null>(null)
const migrateTargetId = ref<number>(0)
const migrateDeleteSource = ref(false)
const migrating = ref(false)
const migrateResult = ref<MigrationResult | null>(null)

const migrateTargets = computed(() =>
  drivers.value.filter(d => d.id !== migrateSource.value?.id),
)

function openMigrate(driver: DriverInfo) {
  migrateSource.value = driver
  migrateTargetId.value = 0
  migrateDeleteSource.value = false
  migrateResult.value = null
}

function closeMigrate() {
  migrateSource.value = null
  migrateTargetId.value = 0
  migrateDeleteSource.value = false
  migrateResult.value = null
}

async function doMigrate() {
  if (!migrateSource.value || !migrateTargetId.value) return
  migrating.value = true
  try {
    const res = await migrateDriver({
      sourceDriverId: migrateSource.value.id,
      targetDriverId: migrateTargetId.value,
      deleteSource: migrateDeleteSource.value,
    })
    migrateResult.value = (res as any).data ?? res
    const r = migrateResult.value!
    if (r.failed > 0) {
      toast.error(`迁移完成：成功 ${r.migrated}，失败 ${r.failed}`)
    } else {
      toast.success(`迁移完成：成功 ${r.migrated}，跳过 ${r.skipped}`)
    }
  } catch { toast.error('迁移失败') }
  finally { migrating.value = false }
}

onMounted(fetchDrivers)
</script>
