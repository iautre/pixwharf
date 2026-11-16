<template>
  <div class="max-w-[820px] space-y-6 px-8 py-9 md:px-10">
    <div class="flex items-end justify-between">
      <div>
        <p class="label-mono text-muted">settings</p>
        <h1 class="mt-3 text-[22px] font-medium tracking-[-0.025em] text-ink">存储驱动</h1>
        <p class="mt-1 text-[12.5px] text-ink-soft">配置 OSS / COS / 本地存储</p>
      </div>
      <button
        @click="openForm()"
        class="flex items-center gap-1.5 text-xs font-medium h-8 px-3 text-[11.5px] font-medium text-paper bg-ink hover:bg-black"
      >
        <Plus :size="13" />
        添加驱动
      </button>
    </div>

    <!-- 进行中的迁移任务：常驻一条，关掉弹窗也看得见进度 -->
    <div v-if="runningTask" class="border border-line bg-white">
      <div class="flex items-center gap-3 px-6 py-3 border-b border-line">
        <Loader2 :size="13" class="animate-spin text-indigo-500 shrink-0" />
        <span class="text-sm font-medium text-zinc-800 shrink-0">迁移进行中</span>
        <span class="text-xs text-zinc-400 truncate flex-1">
          {{ driverName(runningTask.sourceDriverId) }} → {{ driverName(runningTask.targetDriverId) }}
        </span>
        <span class="text-xs tabular-nums text-zinc-600 shrink-0">{{ runningTask.percent }}%</span>
        <button
          @click="cancelTask(runningTask)"
          :disabled="cancelBusyId === runningTask.id"
          class="text-xs text-red-500 hover:text-red-600 disabled:opacity-50 shrink-0"
        >取消</button>
      </div>
      <div class="px-6 py-3 space-y-2">
        <div class="h-1.5 w-full bg-zinc-100 rounded-full overflow-hidden">
          <div class="h-full bg-indigo-500 transition-all duration-300" :style="{ width: runningTask.percent + '%' }" />
        </div>
        <div class="flex items-center gap-4 text-[11px] text-zinc-400 tabular-nums">
          <span>成功 <b class="text-emerald-600 font-medium">{{ runningTask.done }}</b></span>
          <span>跳过 <b class="text-zinc-600 font-medium">{{ runningTask.skipped }}</b></span>
          <span>失败 <b class="text-red-500 font-medium">{{ runningTask.failed }}</b></span>
          <span class="ml-auto">{{ doneCount(runningTask) }}/{{ runningTask.total }}</span>
        </div>
        <p v-if="runningTask.message" class="text-[11px] text-zinc-400 truncate" :title="runningTask.message">{{ runningTask.message }}</p>
      </div>
    </div>

    <div class="border border-line bg-white">
      <div v-if="loading" class="flex items-center justify-center py-16">
        <Loader2 :size="20" class="animate-spin text-zinc-300" />
      </div>
      <div v-else-if="!drivers.length" class="text-center py-16">
        <HardDrive :size="36" class="text-zinc-200 mx-auto mb-3" />
        <p class="text-sm text-zinc-400">还没有配置存储驱动</p>
      </div>
      <div v-else class="divide-y divide-line">
        <div
          v-for="d in drivers"
          :key="d.id"
          class="flex items-center gap-4 px-6 py-4 group hover:bg-zinc-50"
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
          <div class="shrink-0 text-right">
            <p class="text-xs text-zinc-600 tabular-nums">{{ formatCount(d.fileCount) }} 个文件</p>
            <p class="text-[11px] text-zinc-400 tabular-nums mt-0.5">{{ formatSize(d.totalSize) }}</p>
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

    <!-- 迁移记录 -->
    <div v-if="tasks.length" class="border border-line bg-white">
      <div class="flex items-center justify-between px-6 py-3 border-b border-line">
        <div class="flex items-center gap-2">
          <span class="text-sm font-medium text-zinc-800">迁移记录</span>
          <span class="text-xs text-zinc-400">{{ tasks.length }}</span>
        </div>
        <button @click="fetchTasks" class="text-xs text-zinc-400 hover:text-zinc-700">刷新</button>
      </div>
      <div class="divide-y divide-line">
        <div
          v-for="t in tasks"
          :key="t.id"
          @click="watchTask(t)"
          class="px-6 py-3 cursor-pointer hover:bg-zinc-50"
        >
          <div class="flex items-center gap-3">
            <span class="text-[11px] px-1.5 py-0.5 rounded shrink-0" :class="statusClass(t.status)">
              {{ statusLabel(t.status) }}
            </span>
            <span class="flex-1 min-w-0 truncate text-xs text-zinc-500">
              {{ t.mode === 'copy' ? '迁移数据' : '只切换指向' }} ·
              {{ driverName(t.sourceDriverId) }} → {{ driverName(t.targetDriverId) }}
            </span>
            <span class="text-[11px] text-zinc-400 shrink-0 tabular-nums">{{ shortTime(t.created) }}</span>
            <span class="text-xs text-zinc-600 shrink-0 tabular-nums w-10 text-right">{{ t.percent }}%</span>
            <Loader2 v-if="isRunning(t)" :size="12" class="animate-spin text-indigo-500 shrink-0" />
            <span v-else class="w-3 shrink-0" />
          </div>
          <div class="mt-2 flex items-center gap-3">
            <div class="h-1 flex-1 bg-zinc-100 overflow-hidden">
              <div class="h-full transition-all duration-300" :class="barClass(t.status)" :style="{ width: t.percent + '%' }" />
            </div>
            <span class="text-[11px] text-zinc-400 shrink-0 tabular-nums w-16 text-right">
              {{ doneCount(t) }}/{{ t.total }}
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- 表单弹层 -->
    <Teleport to="body">
      <div v-if="showForm" class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-black/20 backdrop-blur-sm" @click="closeForm" />
        <div class="relative border border-line bg-paper w-full max-w-lg max-h-[90vh] overflow-y-auto">
          <div class="flex items-center justify-between px-6 py-5 border-b border-zinc-100 sticky top-0 bg-white z-10">
            <h3 class="text-base font-semibold text-zinc-900">{{ editing ? '编辑驱动' : '添加存储驱动' }}</h3>
            <button @click="closeForm" class="p-1.5 hover:bg-zinc-100 p-1.5 text-muted"><X :size="16" /></button>
          </div>
          <form @submit.prevent="submitForm" class="px-6 py-5 space-y-4">
            <div>
              <label class="block label-mono text-muted mb-2 block">存储提供商</label>
              <select v-model="form.provider" class="w-full text-[13px] px-3 py-2 border border-line bg-white focus:outline-none focus:border-accent bg-white">
                <option v-for="p in PROVIDERS" :key="p.value" :value="p.value">{{ p.label }}</option>
              </select>
            </div>
            <div v-if="!isLocal" class="grid grid-cols-2 gap-3">
              <div>
                <label class="block label-mono text-muted mb-2 block">Bucket <span class="text-red-400">*</span></label>
                <input v-model="form.bucket" type="text" placeholder="my-bucket" required class="w-full text-[13px] px-3 py-2 border border-line bg-white focus:outline-none focus:border-accent" />
              </div>
              <div>
                <label class="block label-mono text-muted mb-2 block">Region</label>
                <input v-model="form.region" type="text" :placeholder="isCOS ? 'ap-guangzhou' : 'oss-cn-hangzhou'" class="w-full text-[13px] px-3 py-2 border border-line bg-white focus:outline-none focus:border-accent" />
              </div>
            </div>
            <div v-if="!isLocal">
              <label class="block label-mono text-muted mb-2 block">Endpoint</label>
              <input v-model="form.endpoint" type="text" :placeholder="isCOS ? 'https://bucket-appid.cos.ap-guangzhou.myqcloud.com' : 'https://oss-cn-hangzhou.aliyuncs.com'" class="w-full text-[13px] px-3 py-2 border border-line bg-white focus:outline-none focus:border-accent" />
            </div>
            <div v-if="!isLocal">
              <label class="block label-mono text-muted mb-2 block">STS Endpoint</label>
              <input v-model="form.stsEndpoint" type="text" :placeholder="isCOS ? 'https://sts.tencentcloudapi.com' : 'https://sts.aliyuncs.com'" class="w-full text-[13px] px-3 py-2 border border-line bg-white focus:outline-none focus:border-accent" />
            </div>
            <div v-if="!isLocal" class="grid grid-cols-2 gap-3">
              <div>
                <label class="block label-mono text-muted mb-2 block">{{ isCOS ? 'SecretId' : 'AccessKey ID' }} <span class="text-red-400">*</span></label>
                <input v-model="form.key" type="text" :placeholder="isCOS ? 'AKID...' : 'LTAI5t...'" required class="w-full text-[13px] px-3 py-2 border border-line bg-white focus:outline-none focus:border-accent" />
              </div>
              <div>
                <label class="block label-mono text-muted mb-2 block">{{ isCOS ? 'SecretKey' : 'AccessKey Secret' }} <span class="text-red-400">*</span></label>
                <input v-model="form.secret" type="password" placeholder="••••••••" required class="w-full text-[13px] px-3 py-2 border border-line bg-white focus:outline-none focus:border-accent" />
              </div>
            </div>
            <div class="grid grid-cols-2 gap-3">
              <div>
                <label class="block label-mono text-muted mb-2 block">{{ isLocal ? '本地根目录 Dir' : '上传目录 Dir' }} <span v-if="isLocal" class="text-red-400">*</span></label>
                <input v-model="form.dir" type="text" :placeholder="isLocal ? '/data/pixwharf' : 'images/'" :required="isLocal" class="w-full text-[13px] px-3 py-2 border border-line bg-white focus:outline-none focus:border-accent" />
              </div>
              <div v-if="!isLocal">
                <label class="block label-mono text-muted mb-2 block">图片样式 Style</label>
                <input v-model="form.style" type="text" :placeholder="isCOS ? 'imageMogr2/format/webp' : 'webp'" class="w-full text-[13px] px-3 py-2 border border-line bg-white focus:outline-none focus:border-accent" />
              </div>
            </div>
            <div v-if="!isLocal">
              <label class="block label-mono text-muted mb-2 block">访问域名 Domain</label>
              <input v-model="form.domain" type="text" placeholder="https://img.example.com" class="w-full text-[13px] px-3 py-2 border border-line bg-white focus:outline-none focus:border-accent" />
            </div>
            <div v-if="!isLocal">
              <label class="block label-mono text-muted mb-2 block">CDN 域名</label>
              <input v-model="form.cdn" type="text" placeholder="https://cdn.example.com" class="w-full text-[13px] px-3 py-2 border border-line bg-white focus:outline-none focus:border-accent" />
            </div>
            <div v-if="!isLocal" class="pt-2 border-t border-zinc-100">
              <p class="text-xs font-medium text-zinc-500 mb-3">STS AssumeRole（可选）</p>
              <div class="space-y-3">
                <div>
                  <label class="block label-mono text-muted mb-2 block">Duration（秒）</label>
                  <input v-model.number="form.durationSeconds" type="number" placeholder="3600" class="w-full text-[13px] px-3 py-2 border border-line bg-white focus:outline-none focus:border-accent" />
                </div>
                <div>
                  <label class="block label-mono text-muted mb-2 block">RoleArn</label>
                  <input v-model="form.roleArn" type="text" placeholder="acs:ram::UID:role/name" class="w-full text-[13px] px-3 py-2 border border-line bg-white focus:outline-none focus:border-accent" />
                </div>
                <div>
                  <label class="block label-mono text-muted mb-2 block">RoleSessionName</label>
                  <input v-model="form.roleSessionName" type="text" placeholder="pixwharf-session" class="w-full text-[13px] px-3 py-2 border border-line bg-white focus:outline-none focus:border-accent" />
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
        <div class="relative border border-line bg-paper w-full max-w-sm p-6">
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
        <div class="relative border border-line bg-paper w-full max-w-lg max-h-[90vh] overflow-y-auto">
          <div class="flex items-start justify-between px-6 py-5 border-b border-zinc-100">
            <div>
              <h3 class="text-base font-semibold text-zinc-900">迁移存储</h3>
              <p class="text-xs text-zinc-400 mt-1">源：{{ driverName(migrateSource.id) }}</p>
            </div>
            <button @click="closeMigrate" class="p-1.5 hover:bg-zinc-100 text-muted"><X :size="16" /></button>
          </div>

          <div class="px-6 py-5 space-y-4">
            <div>
              <label class="block label-mono text-muted mb-2">目标驱动 <span class="text-red-400">*</span></label>
              <select v-model="migrateTargetId" :disabled="!!migrateTask" class="w-full text-[13px] px-3 py-2 border border-line bg-white focus:outline-none focus:border-accent disabled:bg-zinc-50">
                <option :value="0">请选择目标驱动</option>
                <option v-for="d in migrateTargets" :key="d.id" :value="d.id">
                  {{ providerLabel(d.provider) }} · {{ d.provider === 'local' ? d.dir : d.bucket }}{{ d.region ? ' · ' + d.region : '' }}
                </option>
              </select>
            </div>

            <div class="space-y-2">
              <label class="block label-mono text-muted">迁移方式</label>
              <button
                v-for="m in MIGRATION_MODES"
                :key="m.value"
                type="button"
                :disabled="!!migrateTask"
                @click="migrateMode = m.value"
                class="w-full text-left px-4 py-3 border transition-colors disabled:opacity-60"
                :class="migrateMode === m.value ? 'border-indigo-500 bg-indigo-50/40' : 'border-line bg-white hover:bg-zinc-50'"
              >
                <div class="flex items-center gap-2">
                  <span class="w-3.5 h-3.5 rounded-full border flex items-center justify-center shrink-0"
                        :class="migrateMode === m.value ? 'border-indigo-500' : 'border-zinc-300'">
                    <span v-if="migrateMode === m.value" class="w-1.5 h-1.5 rounded-full bg-indigo-500" />
                  </span>
                  <span class="text-sm font-medium text-zinc-800">{{ m.label }}</span>
                </div>
                <p class="text-xs text-zinc-400 mt-1 pl-[22px] leading-relaxed">{{ m.desc }}</p>
              </button>
            </div>

            <label v-if="migrateMode === 'copy'" class="flex items-center gap-2 text-sm text-zinc-700 cursor-pointer">
              <input v-model="migrateDeleteSource" :disabled="!!migrateTask" type="checkbox" class="rounded border-zinc-300 text-indigo-600 focus:ring-indigo-500/20" />
              迁移成功后删除源存储中的对象
            </label>

            <template v-else>
              <label class="flex items-center gap-2 text-sm text-zinc-700 cursor-pointer">
                <input v-model="migrateKeepPath" :disabled="!!migrateTask" type="checkbox" class="rounded border-zinc-300 text-indigo-600 focus:ring-indigo-500/20" />
                保持原有路径不变
              </label>
              <label class="flex items-center gap-2 text-sm text-zinc-700 cursor-pointer">
                <input v-model="migrateForce" :disabled="!!migrateTask" type="checkbox" class="rounded border-zinc-300 text-indigo-600 focus:ring-indigo-500/20" />
                已自行完成同步，抽样缺失也强制切换
              </label>
              <div class="border border-amber-200 bg-amber-50 px-4 py-3 text-xs text-amber-700 leading-relaxed">
                只切换指向不会复制任何数据。目标存储里没有对应对象时，图片外链会立刻失效。
                提交前会均匀抽样检查，全部缺失会拒绝执行。
              </div>
            </template>

            <div v-if="migrateTask" class="border border-zinc-100 bg-zinc-50 px-4 py-3 space-y-2">
              <div class="flex items-center justify-between text-xs">
                <span class="text-zinc-500">{{ statusLabel(migrateTask.status) }}</span>
                <span class="font-medium text-zinc-700">{{ migrateTask.percent }}%</span>
              </div>
              <div class="h-1.5 w-full bg-zinc-200 rounded-full overflow-hidden">
                <div class="h-full bg-indigo-500 transition-all duration-300" :style="{ width: migrateTask.percent + '%' }" />
              </div>
              <p class="text-xs text-zinc-500 leading-relaxed break-words">{{ migrateTask.message }}</p>
              <div class="grid grid-cols-4 gap-2 text-center pt-1">
                <div><div class="text-sm font-medium text-zinc-800">{{ migrateTask.total }}</div><div class="text-[11px] text-zinc-400">总计</div></div>
                <div><div class="text-sm font-medium text-emerald-600">{{ migrateTask.done }}</div><div class="text-[11px] text-zinc-400">成功</div></div>
                <div><div class="text-sm font-medium text-zinc-600">{{ migrateTask.skipped }}</div><div class="text-[11px] text-zinc-400">跳过</div></div>
                <div><div class="text-sm font-medium text-red-500">{{ migrateTask.failed }}</div><div class="text-[11px] text-zinc-400">失败</div></div>
              </div>
              <div v-if="migrateTask.failures?.length" class="mt-1 pt-2 border-t border-zinc-200 max-h-32 overflow-y-auto space-y-1">
                <div v-for="(f, i) in migrateTask.failures" :key="i" class="text-[11px] text-zinc-500 truncate" :title="f.error">
                  #{{ f.fileId }} {{ f.path }} — {{ f.error }}
                </div>
              </div>
            </div>
          </div>

          <div class="px-6 py-4 border-t border-zinc-100 flex gap-3">
            <button @click="closeMigrate" class="flex-1 px-4 py-2 text-sm font-medium text-zinc-700 bg-zinc-100 hover:bg-zinc-200 rounded-lg">
              {{ isRunning(migrateTask) ? '后台运行' : '关闭' }}
            </button>
            <button
              v-if="!migrateTask"
              @click="doMigrate"
              :disabled="migrateStarting || !migrateTargetId"
              class="flex-1 px-4 py-2 text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700 disabled:opacity-50 rounded-lg flex items-center justify-center gap-2"
            >
              <Loader2 v-if="migrateStarting" :size="14" class="animate-spin" />
              开始迁移
            </button>
            <button
              v-else-if="isRunning(migrateTask)"
              @click="doCancelMigrate"
              :disabled="migrateCanceling"
              class="flex-1 px-4 py-2 text-sm font-medium text-white bg-red-500 hover:bg-red-600 disabled:opacity-50 rounded-lg flex items-center justify-center gap-2"
            >
              <Loader2 v-if="migrateCanceling" :size="14" class="animate-spin" />
              取消任务
            </button>
            <button
              v-else
              @click="closeMigrate"
              class="flex-1 px-4 py-2 text-sm font-medium text-white bg-ink hover:bg-black rounded-lg"
            >
              完成
            </button>
          </div>
        </div>
      </div>
    </Teleport>

  </div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted } from 'vue'
import { HardDrive, Plus, Cloud, Pencil, Trash2, X, Loader2, ArrowRightLeft } from '@lucide/vue'
import { getDriverList, addDriver, updateDriver, deleteDriver } from '@/api/driver'
import { startMigration, getMigrationTask, listMigrations, cancelMigration } from '@/api/migration'
import type { DriverInfo, DriverParams } from '@/types/driver'
import { PROVIDERS } from '@/types/driver'
import type { MigrationTask, MigrationMode } from '@/types/migration'
import { MIGRATION_MODES } from '@/types/migration'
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
const migrateTargetId = ref(0)
const migrateMode = ref<MigrationMode>('copy')
const migrateDeleteSource = ref(false)
const migrateKeepPath = ref(true)
const migrateForce = ref(false)
const migrateStarting = ref(false)
const migrateCanceling = ref(false)
const migrateTask = ref<MigrationTask | null>(null)
const tasks = ref<MigrationTask[]>([])
const cancelBusyId = ref(0)
let pollTimer: number | undefined
let listTimer: number | undefined

// 进行中的任务（同一时间只可能有一个在跑，取第一条即可）
const runningTask = computed(() => tasks.value.find(t => isRunning(t)) ?? null)

const migrateTargets = computed(() =>
  drivers.value.filter(d => d.id !== migrateSource.value?.id),
)

const STATUS_LABEL: Record<string, string> = {
  pending: '排队中',
  running: '进行中',
  success: '已完成',
  failed: '失败',
  canceled: '已取消',
  interrupted: '已中断',
}
const STATUS_CLASS: Record<string, string> = {
  pending: 'bg-zinc-100 text-zinc-600',
  running: 'bg-indigo-50 text-indigo-600',
  success: 'bg-emerald-50 text-emerald-600',
  failed: 'bg-red-50 text-red-600',
  canceled: 'bg-zinc-100 text-zinc-500',
  interrupted: 'bg-amber-50 text-amber-600',
}

function statusLabel(s: string) { return STATUS_LABEL[s] ?? s }
function statusClass(s: string) { return STATUS_CLASS[s] ?? 'bg-zinc-100 text-zinc-500' }
function barClass(s: string) {
  if (s === 'success') return 'bg-emerald-500'
  if (s === 'failed') return 'bg-red-400'
  if (s === 'interrupted') return 'bg-amber-400'
  if (s === 'canceled') return 'bg-zinc-300'
  return 'bg-indigo-500'
}
function isRunning(t?: MigrationTask | null) {
  return !!t && (t.status === 'pending' || t.status === 'running')
}

// 已处理数 = 成功 + 跳过 + 失败
function doneCount(t: MigrationTask) {
  return t.done + t.skipped + t.failed
}

function formatCount(n?: number) {
  return (n ?? 0).toLocaleString('zh-CN')
}

function formatSize(bytes?: number) {
  const b = bytes ?? 0
  if (b <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let i = 0
  let v = b
  while (v >= 1024 && i < units.length - 1) { v /= 1024; i++ }
  return `${i === 0 || v >= 100 ? Math.round(v) : v.toFixed(1)} ${units[i]}`
}

// 列表里的时间只显示到分钟，今年的省略年份
function shortTime(s?: string) {
  if (!s) return ''
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return ''
  const p = (n: number) => String(n).padStart(2, '0')
  const md = `${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
  return d.getFullYear() === new Date().getFullYear() ? md : `${d.getFullYear()}-${md}`
}

function driverName(id: number) {
  const d = drivers.value.find(x => x.id === id)
  if (!d) return `#${id}`
  const target = d.provider === 'local' ? d.dir : d.bucket
  return `${providerLabel(d.provider)}${target ? ' · ' + target : ''}`
}

function resetMigrate() {
  migrateSource.value = null
  migrateTargetId.value = 0
  migrateMode.value = 'copy'
  migrateDeleteSource.value = false
  migrateKeepPath.value = true
  migrateForce.value = false
  migrateTask.value = null
  migrateStarting.value = false
  migrateCanceling.value = false
}

function openMigrate(driver: DriverInfo) {
  resetMigrate()
  migrateSource.value = driver
}

function closeMigrate() {
  const running = isRunning(migrateTask.value)
  stopPoll()
  resetMigrate()
  if (running) toast.info('任务在后台继续运行，可在「迁移记录」查看')
}

function stopPoll() {
  if (pollTimer !== undefined) {
    clearInterval(pollTimer)
    pollTimer = undefined
  }
}

function startPoll() {
  stopPoll()
  pollTimer = window.setInterval(pollTask, 1500)
}

function syncTask(t: MigrationTask) {
  const i = tasks.value.findIndex(x => x.id === t.id)
  if (i === -1) tasks.value.unshift(t)
  else tasks.value[i] = t
}

async function fetchTasks() {
  const wasRunning = new Set(tasks.value.filter(t => isRunning(t)).map(t => t.id))
  try {
    const res: any = await listMigrations(20)
    const list: MigrationTask[] = (res.data ?? res) || []
    tasks.value = list
    // 弹窗开着时保持同步，免得列表已经在跑而弹窗停在旧进度
    if (migrateTask.value) {
      const cur = list.find(t => t.id === migrateTask.value!.id)
      if (cur) migrateTask.value = cur
    }
    // 有任务刚从「运行中」结束，文件归属变了，重新拉驱动统计
    const stillRunning = new Set(list.filter(t => isRunning(t)).map(t => t.id))
    if ([...wasRunning].some(id => !stillRunning.has(id))) fetchDrivers()
  } catch { /**/ }
}

// 列表常驻轮询：4 秒一次，标签页不可见时跳过，进页面就能看到任务自己往前走
function startListPoll() {
  if (listTimer !== undefined) return
  listTimer = window.setInterval(() => {
    if (document.hidden) return
    fetchTasks()
  }, 4000)
}

function stopListPoll() {
  if (listTimer !== undefined) {
    clearInterval(listTimer)
    listTimer = undefined
  }
}

async function cancelTask(t: MigrationTask) {
  if (cancelBusyId.value) return
  cancelBusyId.value = t.id
  try {
    await cancelMigration(t.id)
    await fetchTasks()
    if (migrateTask.value?.id === t.id) await pollTask()
    toast.info('已取消，正在停止...')
  } catch { /**/ }
  finally { cancelBusyId.value = 0 }
}

async function pollTask() {
  if (!migrateTask.value) { stopPoll(); return }
  try {
    const res: any = await getMigrationTask(migrateTask.value.id)
    const t: MigrationTask = res.data ?? res
    migrateTask.value = t
    syncTask(t)
    if (!isRunning(t)) {
      stopPoll()
      if (t.status === 'success') toast.success(t.message)
      else if (t.status !== 'canceled') toast.error(t.message)
    }
  } catch {
    stopPoll()
  }
}

async function doMigrate() {
  if (!migrateSource.value || !migrateTargetId.value) return
  migrateStarting.value = true
  try {
    const res: any = await startMigration({
      sourceDriverId: migrateSource.value.id,
      targetDriverId: migrateTargetId.value,
      mode: migrateMode.value,
      deleteSource: migrateMode.value === 'copy' ? migrateDeleteSource.value : false,
      keepPath: migrateKeepPath.value,
      force: migrateForce.value,
    })
    const t: MigrationTask = res.data ?? res
    migrateTask.value = t
    syncTask(t)
    startPoll()
    setTimeout(pollTask, 400)
  } catch { /**/ }
  finally { migrateStarting.value = false }
}

async function doCancelMigrate() {
  if (!migrateTask.value) return
  migrateCanceling.value = true
  try {
    await cancelMigration(migrateTask.value.id)
    await pollTask()
    await fetchTasks()
  } catch { /**/ }
  finally { migrateCanceling.value = false }
}

function watchTask(t: MigrationTask) {
  resetMigrate()
  migrateSource.value = drivers.value.find(d => d.id === t.sourceDriverId) ?? ({ id: t.sourceDriverId } as DriverInfo)
  migrateTargetId.value = t.targetDriverId
  migrateMode.value = t.mode
  migrateDeleteSource.value = t.deleteSource
  migrateKeepPath.value = t.keepPath
  migrateForce.value = t.force
  migrateTask.value = t
  if (isRunning(t)) startPoll()
}

onUnmounted(() => {
  stopPoll()
  stopListPoll()
})

onMounted(() => {
  fetchDrivers()
  fetchTasks()
  startListPoll()
})
</script>
