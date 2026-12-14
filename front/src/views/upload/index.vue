<template>
  <main class="flex-1 flex flex-col justify-center px-6 md:px-10 py-12">
    <div class="mx-auto w-full max-w-[680px]">
      <!-- 标题 -->
      <div class="flex items-center gap-2">
        <span class="w-1 h-1 rounded-full bg-accent" />
        <p class="label-mono text-muted">images · 01</p>
      </div>
      <h1 class="mt-5 text-[30px] leading-[1.2] font-medium tracking-[-0.035em] text-ink">
        把图片丢进来
      </h1>
      <p class="mt-3 text-[13px] leading-relaxed text-ink-soft">
        拖拽、点选、粘贴截图或图片链接
        <kbd class="ml-1.5 inline-flex -translate-y-px items-center border border-line bg-white px-1.5 py-[3px] font-mono text-[10px] tracking-[0.1em] text-muted">⌘V</kbd>
      </p>

      <!-- 投放区 -->
      <div
        class="group relative mt-10 h-[288px] w-full grid place-items-center border bg-white cursor-pointer overflow-hidden"
        :class="dragging ? 'border-accent' : 'border-line hover:border-line-strong'"
        role="button"
        tabindex="0"
        @click="pick"
        @keydown.enter.prevent="pick"
        @keydown.space.prevent="pick"
      >
        <!-- 极淡网格 -->
        <div
          class="absolute inset-0 pointer-events-none transition-opacity duration-300"
          :class="dragging ? 'opacity-100' : 'opacity-60'"
          style="background-image:
            linear-gradient(rgba(27,27,25,0.035) 1px, transparent 1px),
            linear-gradient(90deg, rgba(27,27,25,0.035) 1px, transparent 1px);
            background-size: 32px 32px;"
        />

        <!-- 四角裁切标记 -->
        <span class="absolute top-0 left-0 w-2.5 h-2.5 border-t border-l transition-colors"
          :class="dragging ? 'border-accent' : 'border-ink/25 group-hover:border-ink/50'" />
        <span class="absolute top-0 right-0 w-2.5 h-2.5 border-t border-r transition-colors"
          :class="dragging ? 'border-accent' : 'border-ink/25 group-hover:border-ink/50'" />
        <span class="absolute bottom-0 left-0 w-2.5 h-2.5 border-b border-l transition-colors"
          :class="dragging ? 'border-accent' : 'border-ink/25 group-hover:border-ink/50'" />
        <span class="absolute bottom-0 right-0 w-2.5 h-2.5 border-b border-r transition-colors"
          :class="dragging ? 'border-accent' : 'border-ink/25 group-hover:border-ink/50'" />

        <div class="relative flex flex-col items-center gap-6 pointer-events-none select-none">
          <div
            class="w-12 h-12 grid place-items-center rounded-full border transition-colors"
            :class="dragging ? 'border-accent bg-accent-soft' : 'border-line bg-paper group-hover:border-ink/30'"
          >
            <ArrowUp :size="16" :class="dragging ? 'text-accent' : 'text-ink'" :stroke-width="1.5" />
          </div>
          <div class="text-center">
            <p class="text-[13.5px] tracking-[-0.01em] text-ink">
              {{ dragging ? '松手即可上传' : '点击选择文件，或拖到这里' }}
            </p>
            <p class="mt-2 font-mono text-[10px] tracking-[0.18em] text-muted">
              JPG · PNG · WEBP · GIF · MP4 · URL
            </p>
          </div>
        </div>

        <!-- 角标 -->
        <span class="absolute right-3 bottom-3 label-mono text-muted/50">drop zone</span>

        <input ref="inputRef" type="file" multiple accept="image/*,video/*" @change="onInput" />
      </div>

      <!-- 计数条 -->
      <div class="mt-3 flex items-center justify-between label-mono text-muted">
        <span>{{ items.length ? `${finishedCount} / ${items.length} 已完成` : '单文件 50 MB 以内 · 可多选' }}</span>
        <button
          v-if="items.some(i => i.status === 'done' || i.status === 'error')"
          class="hover:text-ink"
          @click="clearFinished"
        >
          清空
        </button>
      </div>

      <!-- 本次上传 -->
      <section v-if="items.length" class="mt-9">
        <div class="flex items-baseline justify-between border-b border-line pb-2">
          <p class="label-mono text-muted">本次上传</p>
          <RouterLink
            v-if="finishedCount === items.length"
            to="/console/files"
            class="label-mono text-accent hover:text-accent-hover"
          >
            去控制台 →
          </RouterLink>
        </div>

        <ul class="divide-y divide-line">
          <li v-for="(item, i) in items" :key="item.id" class="group py-3">
            <div class="flex items-center gap-3">
              <span class="w-5 shrink-0 font-mono text-[10px] text-muted/80">{{ padIndex(i + 1) }}</span>

              <div class="w-9 h-9 shrink-0 overflow-hidden border border-line bg-paper grid place-items-center">
                <img v-if="item.preview" :src="item.preview" :alt="item.name" class="w-full h-full object-cover" />
                <FileIcon v-else :size="13" class="text-muted" :stroke-width="1.6" />
              </div>

              <div class="min-w-0 flex-1">
                <p class="truncate text-[12.5px] text-ink">{{ item.name }}</p>
                <p class="mt-0.5 font-mono text-[10px] tracking-[0.08em] text-muted">
                  <template v-if="item.sourceUrl">远程导入</template>
                  <template v-else>{{ formatSize(item.size) }}</template>
                  <template v-if="item.status === 'uploading'">
                    · {{ item.sourceUrl ? '下载中' : `${item.percent}%` }}
                  </template>
                  <span v-else-if="item.status === 'done'" class="text-accent"> · 已上传</span>
                  <span v-else-if="item.status === 'error'" class="text-danger"> · {{ item.error }}</span>
                  <span v-else> · 等待中</span>
                </p>
              </div>

              <!-- 操作 -->
              <div class="flex items-center gap-1 shrink-0">
                <template v-if="item.status === 'done' && item.url">
                  <button class="label-mono px-1.5 py-1 text-muted hover:text-ink" @click="copyLink(item)">链接</button>
                  <button class="label-mono px-1.5 py-1 text-muted hover:text-ink" @click="copyMarkdown(item)">MD</button>
                </template>
                <button
                  v-else-if="item.status === 'error'"
                  class="label-mono px-1.5 py-1 text-muted hover:text-ink"
                  @click="retry(item)"
                >
                  重试
                </button>
                <button
                  class="px-1 py-1 text-muted/60 hover:text-danger opacity-0 group-hover:opacity-100"
                  title="从列表移除"
                  @click="removeItem(item)"
                >
                  <X :size="12" />
                </button>
              </div>
            </div>

            <!-- 进度细线 -->
            <div v-if="item.status === 'uploading'" class="mt-2.5 ml-8 h-px overflow-hidden bg-line">
              <div
                class="h-px bg-accent transition-[width] duration-200"
                :class="item.sourceUrl ? 'w-1/3 animate-pulse' : ''"
                :style="item.sourceUrl ? undefined : { width: `${item.percent}%` }"
              />
            </div>
          </li>
        </ul>
      </section>
    </div>
  </main>

  <!-- 全屏拖放遮罩 -->
  <Teleport to="body">
    <div
      v-if="dragging"
      class="fixed inset-0 z-[80] pointer-events-none bg-paper/85 backdrop-blur-[2px] grid place-items-center"
    >
      <div class="absolute inset-4 border border-accent/30" />
      <p class="label-mono text-accent">松开上传</p>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { ArrowUp, FileIcon, X } from '@lucide/vue'
import { useFileStore } from '@/store/modules/file'
import { useUserStore } from '@/store/modules/user'
import { requireLogin } from '@/composables/useLoginModal'
import { toast } from '@/composables/useToast'
import { copyText, formatSize, padIndex } from '@/common/format'

type Status = 'waiting' | 'uploading' | 'done' | 'error'

interface UploadItem {
  id: number
  file?: File
  /** 远程来源：粘贴 URL / 从网页复制的图片；走服务端导入 */
  sourceUrl?: string
  preview: string | null
  name: string
  size: number
  percent: number
  status: Status
  url?: string
  error?: string
  soloCopy: boolean
}

const CONCURRENCY = 3
const IMAGE_RE = /\.(jpe?g|png|gif|webp|avif|bmp|svg|tiff?|heic)$/i

const fileStore = useFileStore()
const userStore = useUserStore()

const inputRef = ref<HTMLInputElement>()
const items = ref<UploadItem[]>([])
const dragging = ref(false)

const pending: UploadItem[] = []
let running = 0
let seq = 0
let dragDepth = 0

const finishedCount = computed(() => items.value.filter(i => i.status === 'done' || i.status === 'error').length)

function isImage(file: File) {
  return file.type.startsWith('image/') || IMAGE_RE.test(file.name)
}

function pick() {
  inputRef.value?.click()
}

function onInput(e: Event) {
  const files = Array.from((e.target as HTMLInputElement).files ?? [])
  if (files.length) void addFiles(files)
  if (inputRef.value) inputRef.value.value = ''
}

/** 入队一个上传项：必须是 reactive，否则运行时改 percent/status 不触发渲染。 */
function enqueue(build: (id: number) => UploadItem) {
  const item = reactive(build(++seq))
  items.value.push(item)
  pending.push(item)
}

async function addFiles(files: File[]) {
  if (!userStore.isLoggedIn) {
    await requireLogin()
  }

  const soloCopy = files.length === 1
  for (const file of files) {
    enqueue(id => ({
      id,
      file,
      preview: isImage(file) ? URL.createObjectURL(file) : null,
      name: normalizeName(file),
      size: file.size,
      percent: 0,
      status: 'waiting',
      soloCopy,
    }))
  }
  pump()
}

/** 从 URL 导入（粘贴图片链接 / 网页复制的图片）：服务端下载，前端只拿到结果。 */
async function addUrls(urls: string[]) {
  if (!urls.length) return
  if (!userStore.isLoggedIn) {
    await requireLogin()
  }

  const soloCopy = urls.length === 1
  for (const raw of urls) {
    const url = raw.trim()
    if (!/^https?:\/\//i.test(url)) continue
    enqueue(id => ({
      id,
      sourceUrl: url,
      preview: null,
      name: nameFromUrl(url),
      size: 0,
      percent: 0,
      status: 'waiting',
      soloCopy,
    }))
  }
  pump()
}

/** 从 URL 路径猜文件名；猜不到就用带时间戳的名字。 */
function nameFromUrl(url: string) {
  try {
    const u = new URL(url)
    const base = decodeURIComponent(u.pathname.split('/').filter(Boolean).pop() || '')
    if (base && /\.[a-z0-9]{2,8}$/i.test(base)) return base
  } catch { /* 交给后端兜底 */ }
  const d = new Date()
  const p = (n: number) => String(n).padStart(2, '0')
  return `url-${d.getFullYear()}${p(d.getMonth() + 1)}${p(d.getDate())}-${p(d.getHours())}${p(d.getMinutes())}${p(d.getSeconds())}.jpg`
}

/** 粘贴来的图片统一改成 timestamp 名字，避免一堆 image.png 撞名 */
function normalizeName(file: File) {
  if (file.name && file.name !== 'image.png') return file.name
  const d = new Date()
  const p = (n: number) => String(n).padStart(2, '0')
  const stamp = `${d.getFullYear()}${p(d.getMonth() + 1)}${p(d.getDate())}-${p(d.getHours())}${p(d.getMinutes())}${p(d.getSeconds())}`
  const ext = (file.type.split('/')[1] || 'png').replace('jpeg', 'jpg')
  return `paste-${stamp}.${ext}`
}

function pump() {
  while (running < CONCURRENCY && pending.length) {
    const item = pending.shift()!
    if (!items.value.includes(item)) continue
    running++
    void runUpload(item).finally(() => {
      running--
      pump()
    })
  }
}

async function runUpload(item: UploadItem) {
  item.status = 'uploading'
  item.percent = 0
  try {
    const info = item.sourceUrl
      ? await fileStore.importFromUrl(item.sourceUrl, item.name)
      : await fileStore.upload(item.file!, null, (p) => {
        item.percent = p
      })
    item.status = 'done'
    item.url = info.url
    item.percent = 100
    // 单张上传时直接把链接塞进剪贴板，省一次点击
    if (item.soloCopy && info.url && (await copyText(info.url))) {
      toast.success('已上传，链接已复制')
    }
  } catch (e: any) {
    item.status = 'error'
    // gowk 的错误文案在 message 字段，error/msg 只是历史兜底
    item.error =
      e?.friendlyMessage ||
      e?.response?.data?.message ||
      e?.response?.data?.error ||
      e?.response?.data?.msg ||
      e?.message ||
      '上传失败'
  }
}

function retry(item: UploadItem) {
  item.status = 'waiting'
  item.error = undefined
  pending.push(item)
  pump()
}

function removeItem(item: UploadItem) {
  if (item.preview) URL.revokeObjectURL(item.preview)
  const idx = items.value.indexOf(item)
  if (idx > -1) items.value.splice(idx, 1)
  const pIdx = pending.indexOf(item)
  if (pIdx > -1) pending.splice(pIdx, 1)
}

function clearFinished() {
  for (const item of [...items.value]) {
    if (item.status === 'done' || item.status === 'error') removeItem(item)
  }
}

async function copyLink(item: UploadItem) {
  if (!item.url) return
  if (await copyText(item.url)) toast.success('链接已复制')
}

async function copyMarkdown(item: UploadItem) {
  if (!item.url) return
  if (await copyText(`![${item.name}](${item.url})`)) toast.success('Markdown 已复制')
}

/* ---------- URL 解析：粘贴文本 / 网页复制的图片 ---------- */

/** 从一段文本里挑出 http(s) URL。兼容 text/uri-list 的多行、注释行。 */
function urlsFromText(text: string): string[] {
  const out: string[] = []
  for (const line of text.split(/\r?\n/)) {
    const v = line.trim()
    if (!v || v.startsWith('#')) continue
    if (/^https?:\/\/\S+$/i.test(v) && !out.includes(v)) out.push(v)
  }
  return out
}

/** 网页里复制图片时，剪贴板常只有 HTML(<img src>) 而没有 File。 */
function urlsFromHTML(html: string): string[] {
  const out: string[] = []
  try {
    const doc = new DOMParser().parseFromString(html, 'text/html')
    doc.querySelectorAll('img[src]').forEach((el) => {
      const src = el.getAttribute('src') || ''
      if (/^https?:\/\/\S+$/i.test(src) && !out.includes(src)) out.push(src)
    })
  } catch { /* HTML 解析失败就忽略，交给纯文本兜底 */ }
  return out
}

/** 按 uri-list → HTML → 纯文本 的优先级取图片链接，去重。 */
function urlsFromData(dt: DataTransfer | null): string[] {
  if (!dt) return []
  const out: string[] = []
  const merge = (list: string[]) => list.forEach(u => { if (!out.includes(u)) out.push(u) })
  merge(urlsFromText(dt.getData('text/uri-list')))
  merge(urlsFromHTML(dt.getData('text/html')))
  merge(urlsFromText(dt.getData('text/plain')))
  return out
}

/* ---------- 全窗口拖放 ---------- */

function hasFiles(e: DragEvent) {
  const types = Array.from(e.dataTransfer?.types ?? [])
  // 从网页拖图片过来时可能是 uri-list / text-html，而不是 Files。
  return types.includes('Files') || types.includes('text/uri-list') || types.includes('text/html')
}

function onDragEnter(e: DragEvent) {
  if (!hasFiles(e)) return
  dragDepth++
  dragging.value = true
}

function onDragOver(e: DragEvent) {
  if (hasFiles(e)) e.preventDefault()
}

function onDragLeave() {
  dragDepth = Math.max(0, dragDepth - 1)
  if (!dragDepth) dragging.value = false
}

function onDrop(e: DragEvent) {
  e.preventDefault()
  dragDepth = 0
  dragging.value = false
  const dt = e.dataTransfer
  const files = Array.from(dt?.files ?? [])
  if (files.length) {
    void addFiles(files)
    return
  }
  // 拖网页图片：没有 File 时从 uri-list / HTML 里取链接走服务端导入
  const urls = urlsFromData(dt)
  if (urls.length) void addUrls(urls)
}

/* ---------- 粘贴 ---------- */

function isTypingTarget(target: EventTarget | null) {
  const el = target as HTMLElement | null
  if (!el) return false
  const tag = el.tagName?.toLowerCase()
  return tag === 'input' || tag === 'textarea' || el.isContentEditable === true
}

function onPaste(e: ClipboardEvent) {
  // 在输入框里粘贴（如登录框、搜索框）应走默认行为，别被当成图片链接上传
  if (isTypingTarget(e.target)) return
  const dt = e.clipboardData
  const files = Array.from(dt?.files ?? [])
  if (files.length) {
    e.preventDefault()
    void addFiles(files)
    return
  }
  // 没有文件就试 URL：普通图片链接、uri-list、或网页复制的 <img src>。
  const urls = urlsFromData(dt)
  if (urls.length) {
    e.preventDefault()
    void addUrls(urls)
  }
}

onMounted(() => {
  window.addEventListener('dragenter', onDragEnter)
  window.addEventListener('dragover', onDragOver)
  window.addEventListener('dragleave', onDragLeave)
  window.addEventListener('drop', onDrop)
  window.addEventListener('paste', onPaste)
})

onBeforeUnmount(() => {
  window.removeEventListener('dragenter', onDragEnter)
  window.removeEventListener('dragover', onDragOver)
  window.removeEventListener('dragleave', onDragLeave)
  window.removeEventListener('drop', onDrop)
  window.removeEventListener('paste', onPaste)
  items.value.forEach(i => i.preview && URL.revokeObjectURL(i.preview))
})
</script>
