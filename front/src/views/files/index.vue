<template>
  <div class="p-8 max-w-6xl mx-auto">
    <!-- 页头 -->
    <div class="flex items-center justify-between mb-6">
      <div>
        <h1 class="text-xl font-semibold text-zinc-900">文件管理</h1>
        <p class="text-sm text-zinc-500 mt-0.5">{{ fileStore.files.length }} 个文件</p>
      </div>
      <div class="flex items-center gap-3">
        <!-- 应用选择器 -->
        <div v-if="appStore.apps.length" class="relative">
          <div class="flex items-center gap-1.5 px-3 py-1.5 text-sm text-zinc-700 bg-white border border-zinc-200 rounded-lg hover:border-zinc-300 cursor-pointer select-none" @click="showAppDropdown = !showAppDropdown">
            <span class="max-w-[140px] truncate">
              {{ appStore.selectedApp?.main ? '默认应用' : (appStore.selectedApp?.name ?? '默认应用') }}
            </span>
            <ChevronDown :size="13" class="text-zinc-400 shrink-0" />
          </div>
          <div v-if="showAppDropdown" class="absolute right-0 top-full mt-1 w-52 bg-white rounded-xl border border-zinc-100 shadow-lg z-20 py-1 overflow-hidden">
            <button
              v-for="app in appStore.apps"
              :key="app.id"
              @click="selectApp(app.main ? null : app.id)"
              class="w-full text-left px-4 py-2.5 text-sm hover:bg-zinc-50 flex items-center justify-between"
              :class="(appStore.selectedAppId === app.id || (appStore.selectedAppId === null && app.main)) ? 'text-indigo-600' : 'text-zinc-700'"
            >
              <span class="truncate">{{ app.main ? '默认应用' : app.name }}</span>
              <span v-if="app.main" class="text-xs text-amber-500 shrink-0 ml-2">默认</span>
            </button>
          </div>
          <!-- 点击外部关闭 -->
          <div v-if="showAppDropdown" class="fixed inset-0 z-10" @click="showAppDropdown = false" />
        </div>
        <button
          @click="toggleView"
          class="p-2 rounded-lg text-zinc-500 hover:bg-zinc-100 hover:text-zinc-700"
          :title="viewMode === 'grid' ? '列表视图' : '网格视图'"
        >
          <LayoutGrid v-if="viewMode === 'list'" :size="16" />
          <List v-else :size="16" />
        </button>
      </div>
    </div>

    <!-- 上传区域 -->
    <UploadZone
      class="mb-8"
      :uploading="fileStore.uploading"
      :percent="fileStore.uploadPercent"
      @files="handleUpload"
    />

    <!-- 搜索 -->
    <div class="mb-5">
      <Input v-model="search" placeholder="搜索文件名..." class="max-w-xs">
        <template #prefix><Search :size="14" /></template>
      </Input>
    </div>

    <!-- 加载中 -->
    <div v-if="loading" class="flex items-center justify-center py-20">
      <Loader2 :size="24" class="animate-spin text-zinc-300" />
    </div>

    <!-- 空状态 -->
    <div v-else-if="!filtered.length" class="text-center py-20">
      <Images :size="40" class="text-zinc-200 mx-auto mb-3" />
      <p class="text-sm text-zinc-500">{{ search ? '没有匹配的文件' : '还没有上传任何文件' }}</p>
    </div>

    <!-- 网格视图 -->
    <div
      v-else-if="viewMode === 'grid'"
      class="grid gap-3"
      style="grid-template-columns: repeat(auto-fill, minmax(160px, 1fr))"
    >
      <FileCard
        v-for="file in filtered"
        :key="file.key"
        :file="file"
        @delete="confirmDelete"
        @preview="openLightbox"
      />
    </div>

    <!-- 列表视图 -->
    <div v-else class="bg-white rounded-xl border border-zinc-100 overflow-hidden divide-y divide-zinc-50">
      <div
        v-for="file in filtered"
        :key="file.key"
        class="flex items-center gap-4 px-5 py-3.5 hover:bg-zinc-50 group"
      >
        <div class="w-10 h-10 rounded-lg bg-zinc-100 overflow-hidden shrink-0">
          <img v-if="isImage(file)" :src="file.url" :alt="file.name" class="w-full h-full object-cover" loading="lazy" />
          <div v-else class="w-full h-full flex items-center justify-center">
            <FileIcon :size="18" class="text-zinc-400" />
          </div>
        </div>
        <div class="flex-1 min-w-0">
          <p class="text-sm font-medium text-zinc-800 truncate">{{ file.name }}</p>
          <p class="text-xs text-zinc-400 mt-0.5">{{ formatSize(file.size) }}</p>
        </div>
        <div class="flex items-center gap-1 opacity-0 group-hover:opacity-100">
          <button @click="copyUrl(file.url)" class="p-1.5 rounded-md hover:bg-zinc-100 text-zinc-500" title="复制链接">
            <Link :size="13" />
          </button>
          <button @click="copyMarkdown(file)" class="p-1.5 rounded-md hover:bg-zinc-100 text-zinc-500" title="复制 Markdown">
            <Code :size="13" />
          </button>
          <button @click="confirmDelete(file.key)" class="p-1.5 rounded-md hover:bg-red-50 text-red-500" title="删除">
            <Trash2 :size="13" />
          </button>
        </div>
      </div>
    </div>

    <!-- 图片预览 Lightbox -->
    <ImageLightbox
      :file="lightboxFile"
      :has-prev="hasPrev"
      :has-next="hasNext"
      @close="closeLightbox"
      @prev="prevImage"
      @next="nextImage"
    />

    <!-- 删除确认弹窗 -->
    <div v-if="deleteKey" class="fixed inset-0 bg-black/40 z-40 flex items-center justify-center p-4" @click.self="deleteKey = null">
      <div class="bg-white rounded-2xl p-6 max-w-sm w-full shadow-xl">
        <div class="flex items-center gap-3 mb-4">
          <div class="w-10 h-10 rounded-full bg-red-50 flex items-center justify-center shrink-0">
            <Trash2 :size="18" class="text-red-500" />
          </div>
          <div>
            <h3 class="text-sm font-semibold text-zinc-900">确认删除</h3>
            <p class="text-xs text-zinc-500 mt-0.5">此操作不可撤销</p>
          </div>
        </div>
        <div class="flex gap-2 justify-end">
          <Button variant="secondary" size="sm" @click="deleteKey = null">取消</Button>
          <Button variant="danger" size="sm" :loading="deleting" @click="doDelete">删除</Button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { LayoutGrid, List, Search, Images, Loader2, Link, Code, Trash2, FileIcon, ChevronDown } from 'lucide-vue-next'
import UploadZone from '@/components/UploadZone.vue'
import FileCard from '@/components/FileCard.vue'
import ImageLightbox from '@/components/ImageLightbox.vue'
import Input from '@/components/ui/Input.vue'
import Button from '@/components/ui/Button.vue'
import { useFileStore } from '@/store/modules/file'
import { useAppStore } from '@/store/modules/app'
import { toast } from '@/composables/useToast'
import type { FileInfo } from '@/types/file'

const fileStore = useFileStore()
const appStore = useAppStore()
const loading = ref(false)
const search = ref('')
const viewMode = ref<'grid' | 'list'>('grid')
const deleteKey = ref<string | null>(null)
const deleting = ref(false)
const showAppDropdown = ref(false)

// Lightbox
const lightboxFile = ref<FileInfo | null>(null)
const lightboxIndex = computed(() => filtered.value.findIndex(f => f.key === lightboxFile.value?.key))
const hasPrev = computed(() => lightboxIndex.value > 0)
const hasNext = computed(() => lightboxIndex.value < filtered.value.length - 1)

function openLightbox(file: FileInfo) { lightboxFile.value = file }
function closeLightbox() { lightboxFile.value = null }
function prevImage() {
  if (hasPrev.value) lightboxFile.value = filtered.value[lightboxIndex.value - 1]
}
function nextImage() {
  if (hasNext.value) lightboxFile.value = filtered.value[lightboxIndex.value + 1]
}

function selectApp(id: number | null) {
  appStore.selectApp(id)
  showAppDropdown.value = false
  // 切换应用后重置 OSS 客户端（下次上传时重新初始化）
  fileStore.ossClient = null
  fileStore.stsToken = null
}

const IMAGE_EXTS = ['jpg', 'jpeg', 'png', 'gif', 'webp', 'svg', 'avif']
const isImage = (f: FileInfo) => {
  const ext = f.name?.split('.').pop()?.toLowerCase() ?? ''
  return IMAGE_EXTS.includes(ext) || f.mime?.startsWith('image/')
}

const filtered = computed(() => {
  const q = search.value.toLowerCase()
  return q ? fileStore.files.filter(f => f.name.toLowerCase().includes(q)) : fileStore.files
})

function toggleView() {
  viewMode.value = viewMode.value === 'grid' ? 'list' : 'grid'
}

async function handleUpload(files: File[]) {
  const appId = appStore.selectedApp?.id ?? null
  for (const file of files) {
    try {
      const info = await fileStore.upload(file, appId)
      toast.success(`${file.name} 上传成功`)
      // 上传成功后自动打开 Lightbox，方便填写备注和标签
      if (info) openLightbox(info)
    } catch {
      toast.error(`${file.name} 上传失败`)
    }
  }
}

function confirmDelete(key: string) {
  deleteKey.value = key
}

async function doDelete() {
  if (!deleteKey.value) return
  deleting.value = true
  try {
    await fileStore.remove(deleteKey.value)
    toast.success('已删除')
    deleteKey.value = null
  } catch {
    toast.error('删除失败')
  } finally {
    deleting.value = false
  }
}

async function copyUrl(url: string) {
  await navigator.clipboard.writeText(url)
  toast.success('链接已复制')
}

async function copyMarkdown(file: FileInfo) {
  await navigator.clipboard.writeText(`![${file.name}](${file.url})`)
  toast.success('Markdown 已复制')
}

function formatSize(bytes: number) {
  if (!bytes) return ''
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

onMounted(async () => {
  loading.value = true
  try {
    await Promise.all([
      fileStore.fetchFiles(),
      appStore.loaded ? Promise.resolve() : appStore.fetchApps(),
    ])
  } finally {
    loading.value = false
  }
})
</script>
