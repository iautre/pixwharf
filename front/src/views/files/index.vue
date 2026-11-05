<template>
  <div class="px-8 md:px-10 py-9">
    <!-- 页头 -->
    <div class="flex items-end justify-between">
      <div>
        <p class="label-mono text-muted">library</p>
        <h1 class="mt-3 text-[22px] font-medium tracking-[-0.025em] text-ink">图库</h1>
      </div>
      <div class="flex items-center gap-2">
        <!-- 应用选择 -->
        <div v-if="appStore.apps.length" class="relative">
          <button
            class="flex h-8 items-center gap-1.5 border border-line bg-white px-3 text-[11.5px] text-ink-soft hover:border-line-strong"
            @click="showAppDropdown = !showAppDropdown"
          >
            <span class="max-w-[120px] truncate">{{ appStore.selectedApp?.main ? '默认应用' : (appStore.selectedApp?.name ?? '默认应用') }}</span>
            <ChevronDown :size="11" :stroke-width="1.8" class="text-muted" />
          </button>
          <div v-if="showAppDropdown" class="absolute right-0 top-full z-20 mt-1 w-48 border border-line bg-white py-1">
            <button
              v-for="app in appStore.apps"
              :key="app.id"
              class="flex w-full items-center justify-between px-3 py-2 text-left text-[11.5px] hover:bg-zinc-50"
              :class="(appStore.selectedAppId === app.id || (appStore.selectedAppId === null && app.main)) ? 'text-accent' : 'text-ink'"
              @click="selectApp(app.main ? null : app.id)"
            >
              <span class="truncate">{{ app.main ? '默认应用' : app.name }}</span>
              <span v-if="app.main" class="ml-2 shrink-0 font-mono text-[9px] text-muted">默认</span>
            </button>
          </div>
          <div v-if="showAppDropdown" class="fixed inset-0 z-10" @click="showAppDropdown = false" />
        </div>

        <Button size="md" @click="router.push('/')">
          <ArrowUp :size="12" :stroke-width="1.8" />
          上传
        </Button>
      </div>
    </div>

    <!-- 工具栏 -->
    <div class="mt-8 flex items-center gap-3 border-b border-line pb-3">
      <Input v-model="search" placeholder="搜索文件名" class="w-[220px]">
        <template #prefix><Search :size="13" /></template>
      </Input>
      <span class="label-mono text-muted">{{ filtered.length }} / {{ fileStore.total }}</span>
      <button
        v-if="fileStore.hasMore"
        class="label-mono text-accent hover:text-accent-hover px-2 py-1 disabled:opacity-50"
        :disabled="loadingMore"
        @click="loadMore"
      >
        {{ loadingMore ? 'loading' : 'load more +' }}
      </button>

      <div class="ml-auto flex border border-line">
        <button
          class="grid h-8 w-8 place-items-center"
          :class="viewMode === 'grid' ? 'bg-ink text-paper' : 'bg-white text-muted hover:text-ink'"
          title="网格"
          @click="viewMode = 'grid'"
        >
          <LayoutGrid :size="13" :stroke-width="1.7" />
        </button>
        <button
          class="grid h-8 w-8 place-items-center border-l border-line"
          :class="viewMode === 'list' ? 'bg-ink text-paper' : 'bg-white text-muted hover:text-ink'"
          title="列表"
          @click="viewMode = 'list'"
        >
          <List :size="13" :stroke-width="1.7" />
        </button>
      </div>
    </div>

    <!-- 加载 -->
    <div v-if="loading" class="flex items-center justify-center py-28">
      <Loader2 :size="18" class="animate-spin text-muted" />
    </div>

    <!-- 空状态 -->
    <div v-else-if="!filtered.length" class="py-28 text-center">
      <p class="label-mono text-muted/70">{{ search ? 'no match' : 'empty' }}</p>
      <p class="mt-4 text-[13px] text-ink-soft">{{ search ? '没有匹配的文件' : '这里还是空的' }}</p>
      <RouterLink
        v-if="!search"
        to="/"
        class="mt-5 inline-flex h-8 items-center gap-2 bg-ink px-4 text-[12px] text-paper hover:bg-black"
      >
        <ArrowUp :size="12" :stroke-width="1.8" />
        上传第一张
      </RouterLink>
    </div>

    <!-- 网格 -->
    <div
      v-else-if="viewMode === 'grid'"
      class="mt-5 grid gap-3"
      style="grid-template-columns: repeat(auto-fill, minmax(156px, 1fr))"
    >
      <FileCard
        v-for="file in filtered"
        :key="file.key"
        :file="file"
        @delete="confirmDelete"
        @preview="openLightbox"
      />
    </div>

    <!-- 列表 -->
    <div v-else class="mt-5 border-t border-line">
      <div
        v-for="file in filtered"
        :key="file.key"
        class="group flex items-center gap-4 border-b border-line py-2.5 cursor-pointer hover:bg-white"
        @click="openLightbox(file)"
      >
        <div class="h-8 w-8 shrink-0 overflow-hidden border border-line bg-zinc-50 grid place-items-center">
          <img v-if="isImage(file)" :src="file.thumbUrl || file.url" :alt="file.name" class="h-full w-full object-cover" loading="lazy" />
          <FileIcon v-else :size="13" class="text-muted" :stroke-width="1.5" />
        </div>
        <p class="min-w-0 flex-1 truncate text-[12.5px] text-ink">{{ file.name }}</p>
        <p class="hidden w-40 shrink-0 font-mono text-[10px] tracking-[0.06em] text-muted md:block">{{ file.created || '—' }}</p>
        <p class="w-16 shrink-0 text-right font-mono text-[10px] tracking-[0.06em] text-muted">{{ formatSize(file.size) }}</p>
        <div class="flex shrink-0 items-center gap-0.5 opacity-0 group-hover:opacity-100">
          <button class="grid h-6 w-6 place-items-center text-muted hover:text-ink" title="复制链接" @click.stop="copyUrl(file.url)">
            <Link :size="12" :stroke-width="1.8" />
          </button>
          <button class="grid h-6 w-6 place-items-center text-muted hover:text-ink" title="复制 Markdown" @click.stop="copyMarkdown(file)">
            <Code :size="12" :stroke-width="1.8" />
          </button>
          <button class="grid h-6 w-6 place-items-center text-muted hover:text-danger" title="删除" @click.stop="confirmDelete(file.key)">
            <Trash2 :size="12" :stroke-width="1.8" />
          </button>
        </div>
      </div>
    </div>

    <!-- 预览 -->
    <ImageLightbox
      :file="lightboxFile"
      :has-prev="hasPrev"
      :has-next="hasNext"
      @close="closeLightbox"
      @prev="prevImage"
      @next="nextImage"
    />

    <!-- 删除确认 -->
    <div v-if="deleteKey" class="fixed inset-0 z-40 grid place-items-center bg-ink/25 p-4 backdrop-blur-[2px]" @click.self="deleteKey = null">
      <div class="w-full max-w-[320px] border border-line bg-paper p-6">
        <p class="label-mono text-muted">delete</p>
        <h3 class="mt-3 text-[14px] text-ink">确认删除这张图片？</h3>
        <p class="mt-1.5 text-[12px] text-ink-soft">删除后无法恢复。</p>
        <div class="mt-6 flex justify-end gap-2">
          <Button variant="secondary" size="sm" @click="deleteKey = null">取消</Button>
          <Button variant="danger" size="sm" :loading="deleting" @click="doDelete">删除</Button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { LayoutGrid, List, Search, Loader2, Link, Code, Trash2, FileIcon, ChevronDown, ArrowUp } from '@lucide/vue'
import FileCard from '@/components/FileCard.vue'
import ImageLightbox from '@/components/ImageLightbox.vue'
import Input from '@/components/ui/Input.vue'
import Button from '@/components/ui/Button.vue'
import { useFileStore } from '@/store/modules/file'
import { useAppStore } from '@/store/modules/app'
import { copyText, formatSize } from '@/common/format'
import { toast } from '@/composables/useToast'
import type { FileInfo } from '@/types/file'

const router = useRouter()
const fileStore = useFileStore()
const appStore = useAppStore()

const loading = ref(false)
const loadingMore = ref(false)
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
  fileStore.resetUploadClient()
}

const IMAGE_EXTS = ['jpg', 'jpeg', 'png', 'gif', 'webp', 'svg', 'avif']
const isImage = (f: FileInfo) => {
  const ext = f.name?.split('.').pop()?.toLowerCase() ?? ''
  return IMAGE_EXTS.includes(ext) || f.mime?.startsWith('image/')
}

// 搜索和标签筛选都在后端做，前端只展示已加载的分页数据
const filtered = computed(() => fileStore.files)

let searchTimer: ReturnType<typeof setTimeout> | undefined
watch(search, (v) => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(async () => {
    loading.value = true
    try {
      await fileStore.fetchFiles({ q: v.trim() })
    } catch {
      toast.error('加载失败')
    } finally {
      loading.value = false
    }
  }, 300)
})

async function loadMore() {
  if (loadingMore.value || !fileStore.hasMore) return
  loadingMore.value = true
  try {
    await fileStore.loadMore()
  } catch {
    toast.error('加载失败')
  } finally {
    loadingMore.value = false
  }
}

// 滚到底自动加载下一页。scroll 事件不冒泡，用捕获阶段监听，
// 无论滚动发生在 <main> 还是整个文档上都能收到。
// 只统计真正可滚动的容器：布局里 body 是 h-screen overflow-hidden，
// 文档本身不滚动时 scrollHeight ≈ clientHeight，若不排除会被误判成「已到底」，
// 用户随便一滚就翻页。
function nearBottom(el: Element | null): number {
  if (!el) return Infinity
  const max = el.scrollHeight - el.clientHeight
  if (max <= 1) return Infinity
  return max - el.scrollTop
}
function onScroll() {
  if (loading.value || loadingMore.value || !fileStore.hasMore) return
  const main = document.querySelector('main')
  if (Math.min(nearBottom(main), nearBottom(document.scrollingElement)) < 300) loadMore()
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
  if (await copyText(url)) toast.success('链接已复制')
}

async function copyMarkdown(file: FileInfo) {
  if (await copyText(`![${file.name}](${file.url})`)) toast.success('Markdown 已复制')
}

onMounted(async () => {
  window.addEventListener('scroll', onScroll, true)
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

onUnmounted(() => {
  window.removeEventListener('scroll', onScroll, true)
})
</script>
