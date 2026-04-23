<template>
  <Teleport to="body">
    <Transition name="lb">
      <div
        v-if="file"
        class="fixed inset-0 z-50 flex bg-black/95"
        @keydown.esc="$emit('close')"
        tabindex="-1"
        ref="el"
      >
        <!-- 关闭 -->
        <button
          @click="$emit('close')"
          class="absolute top-4 right-4 z-10 p-2 rounded-full bg-white/10 hover:bg-white/20 text-white transition-colors"
        >
          <X :size="20" />
        </button>

        <!-- 上一张 / 下一张 -->
        <button
          v-if="hasPrev"
          @click="$emit('prev')"
          class="absolute left-4 top-1/2 -translate-y-1/2 z-10 p-2.5 rounded-full bg-white/10 hover:bg-white/20 text-white transition-colors"
        >
          <ChevronLeft :size="22" />
        </button>
        <button
          v-if="hasNext"
          @click="$emit('next')"
          class="absolute right-[19rem] top-1/2 -translate-y-1/2 z-10 p-2.5 rounded-full bg-white/10 hover:bg-white/20 text-white transition-colors"
        >
          <ChevronRight :size="22" />
        </button>

        <!-- 图片区域 -->
        <div class="flex-1 flex items-center justify-center p-6 min-w-0">
          <img
            :src="file.url"
            :alt="file.name"
            class="max-w-full max-h-full object-contain rounded-lg shadow-2xl"
            style="max-height: calc(100vh - 3rem)"
          />
        </div>

        <!-- 信息侧边栏 -->
        <aside class="w-72 shrink-0 bg-zinc-900/80 border-l border-white/10 overflow-y-auto flex flex-col">
          <!-- 文件基础信息 -->
          <div class="p-5 border-b border-white/10">
            <p class="text-sm font-medium text-white truncate">{{ file.name }}</p>
            <p class="text-xs text-zinc-400 mt-1">{{ formatSize(file.size) }}{{ dimStr }}</p>
            <p v-if="file.created" class="text-xs text-zinc-500 mt-0.5">{{ file.created }}</p>
          </div>

          <!-- 相机信息 -->
          <template v-if="meta && (meta.make || meta.model)">
            <div class="px-5 pt-4 pb-1">
              <p class="text-xs font-semibold text-zinc-400 uppercase tracking-wide">相机</p>
            </div>
            <div class="px-5 pb-4 space-y-2">
              <MetaRow v-if="meta.make" label="品牌" :value="meta.make" />
              <MetaRow v-if="meta.model" label="型号" :value="meta.model" />
              <MetaRow v-if="meta.lensModel" label="镜头" :value="meta.lensModel" />
              <MetaRow v-if="meta.software" label="软件" :value="meta.software" />
            </div>
          </template>

          <!-- 拍摄参数 -->
          <template v-if="meta && (meta.fNumber || meta.exposureTime || meta.iso || meta.focalLength)">
            <div class="px-5 pt-1 pb-1 border-t border-white/5">
              <p class="text-xs font-semibold text-zinc-400 uppercase tracking-wide mt-3 mb-2">拍摄参数</p>
            </div>
            <!-- 主要参数四宫格 -->
            <div class="px-5 grid grid-cols-2 gap-2 pb-4">
              <div v-if="meta.fNumber" class="bg-white/5 rounded-lg p-2.5 text-center">
                <p class="text-base font-semibold text-white">{{ meta.fNumber }}</p>
                <p class="text-xs text-zinc-500 mt-0.5">光圈</p>
              </div>
              <div v-if="meta.exposureTime" class="bg-white/5 rounded-lg p-2.5 text-center">
                <p class="text-base font-semibold text-white">{{ meta.exposureTime }}</p>
                <p class="text-xs text-zinc-500 mt-0.5">快门</p>
              </div>
              <div v-if="meta.iso" class="bg-white/5 rounded-lg p-2.5 text-center">
                <p class="text-base font-semibold text-white">{{ meta.iso }}</p>
                <p class="text-xs text-zinc-500 mt-0.5">ISO</p>
              </div>
              <div v-if="meta.focalLength" class="bg-white/5 rounded-lg p-2.5 text-center">
                <p class="text-base font-semibold text-white">{{ meta.focalLength }}</p>
                <p class="text-xs text-zinc-500 mt-0.5">焦距</p>
              </div>
            </div>
          </template>

          <!-- 拍摄时间 -->
          <template v-if="meta?.dateTaken">
            <div class="px-5 pb-4 border-t border-white/5">
              <p class="text-xs font-semibold text-zinc-400 uppercase tracking-wide mt-3 mb-2">拍摄时间</p>
              <p class="text-sm text-zinc-300">{{ formatDate(meta.dateTaken) }}</p>
            </div>
          </template>

          <!-- GPS -->
          <template v-if="meta?.latitude && meta?.longitude">
            <div class="px-5 pb-4 border-t border-white/5">
              <p class="text-xs font-semibold text-zinc-400 uppercase tracking-wide mt-3 mb-2">位置</p>
              <MetaRow label="纬度" :value="meta.latitude.toFixed(6)" />
              <MetaRow label="经度" :value="meta.longitude.toFixed(6)" class="mt-2" />
              <MetaRow v-if="meta.altitude" label="海拔" :value="`${meta.altitude.toFixed(0)}m`" class="mt-2" />
              <a
                :href="`https://maps.google.com/?q=${meta.latitude},${meta.longitude}`"
                target="_blank"
                class="mt-3 flex items-center gap-1.5 text-xs text-indigo-400 hover:text-indigo-300"
              >
                <MapPin :size="12" />
                在地图中查看
              </a>
            </div>
          </template>

          <!-- 标签 -->
          <div class="px-5 py-4 border-t border-white/5">
            <div class="flex items-center justify-between mb-2">
              <p class="text-xs font-semibold text-zinc-400 uppercase tracking-wide">标签</p>
              <!-- AI 识别暂未启用 -->
              <!-- <button @click="runAI" :disabled="aiLoading" ...>AI 识别</button> -->
            </div>
            <div class="flex flex-wrap gap-1.5 mb-2">
              <span
                v-for="(tag, i) in editTags"
                :key="i"
                class="flex items-center gap-1 text-xs px-2 py-0.5 rounded-full bg-white/10 text-zinc-300"
              >
                {{ tag }}
                <button @click="removeTag(i)" class="text-zinc-500 hover:text-red-400">
                  <X :size="10" />
                </button>
              </span>
            </div>
            <div class="flex gap-1">
              <input
                v-model="tagInput"
                @keydown.enter.prevent="addTag"
                @keydown.comma.prevent="addTag"
                placeholder="输入标签回车添加"
                class="flex-1 text-xs bg-white/5 border border-white/10 rounded px-2 py-1 text-zinc-300 placeholder-zinc-600 focus:outline-none focus:border-indigo-500/50"
              />
              <button @click="addTag" class="text-xs px-2 py-1 bg-white/10 hover:bg-white/15 rounded text-zinc-400">+</button>
            </div>
          </div>

          <!-- 备注 -->
          <div class="px-5 pb-4 border-t border-white/5">
            <p class="text-xs font-semibold text-zinc-400 uppercase tracking-wide mt-3 mb-2">备注</p>
            <textarea
              v-model="editRemark"
              rows="3"
              placeholder="添加备注..."
              class="w-full text-xs bg-white/5 border border-white/10 rounded-lg px-3 py-2 text-zinc-300 placeholder-zinc-600 focus:outline-none focus:border-indigo-500/50 resize-none"
            />
          </div>

          <!-- 操作 -->
          <div class="mt-auto p-4 border-t border-white/10 flex flex-col gap-2">
            <button
              @click="saveMeta"
              :disabled="saving"
              class="flex items-center justify-center gap-2 w-full px-3 py-2 text-xs font-medium text-white bg-indigo-600/80 hover:bg-indigo-600 rounded-lg transition-colors disabled:opacity-50"
            >
              <Save :size="13" />
              {{ saving ? '保存中…' : '保存备注和标签' }}
            </button>
            <button
              @click="copyUrl"
              class="flex items-center justify-center gap-2 w-full px-3 py-2 text-xs font-medium text-zinc-300 bg-white/10 hover:bg-white/15 rounded-lg transition-colors"
            >
              <Copy :size="13" />
              复制链接
            </button>
            <button
              @click="copyMarkdown"
              class="flex items-center justify-center gap-2 w-full px-3 py-2 text-xs font-medium text-zinc-300 bg-white/10 hover:bg-white/15 rounded-lg transition-colors"
            >
              <Code :size="13" />
              复制 Markdown
            </button>
          </div>
        </aside>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { X, ChevronLeft, ChevronRight, Copy, Code, MapPin, Save, Sparkles } from 'lucide-vue-next'
import { toast } from '@/composables/useToast'
import { updateFileMeta, aiRecognizeFile } from '@/api/file'
import { useFileStore } from '@/store/modules/file'
import type { FileInfo, ExifMeta } from '@/types/file'

const props = defineProps<{
  file: FileInfo | null
  hasPrev?: boolean
  hasNext?: boolean
}>()

const emit = defineEmits<{
  close: []
  prev: []
  next: []
}>()

const el = ref<HTMLElement>()
const fileStore = useFileStore()

// 编辑状态
const editRemark = ref('')
const editTags = ref<string[]>([])
const tagInput = ref('')
const saving = ref(false)
const aiLoading = ref(false)

const meta = computed<ExifMeta | undefined>(() => props.file?.meta ?? undefined)

const dimStr = computed(() => {
  const w = props.file?.width || meta.value?.width
  const h = props.file?.height || meta.value?.height
  return w && h ? ` · ${w}×${h}` : ''
})

watch(() => props.file, (f) => {
  el.value?.focus()
  editRemark.value = f?.remark ?? ''
  editTags.value = f?.tags ? [...f.tags] : []
  tagInput.value = ''
})

function addTag() {
  const t = tagInput.value.trim().replace(/,/g, '')
  if (t && !editTags.value.includes(t)) editTags.value.push(t)
  tagInput.value = ''
}

function removeTag(i: number) {
  editTags.value.splice(i, 1)
}

async function saveMeta() {
  if (!props.file) return
  saving.value = true
  try {
    await updateFileMeta(props.file.key, { remark: editRemark.value, tags: editTags.value })
    // 同步到 store
    const f = fileStore.files.find(x => x.key === props.file!.key)
    if (f) { f.remark = editRemark.value; f.tags = [...editTags.value] }
    toast.success('已保存')
  } catch {
    toast.error('保存失败')
  } finally {
    saving.value = false
  }
}

async function runAI() {
  if (!props.file) return
  aiLoading.value = true
  try {
    const res = await aiRecognizeFile(props.file.key)
    const data = (res as any).data ?? res
    if (data.tags?.length) editTags.value = data.tags
    if (data.remark) editRemark.value = data.remark
    toast.success('AI 识别完成，请确认后保存')
  } catch (e: any) {
    toast.error(e?.response?.data?.error ?? 'AI 识别失败')
  } finally {
    aiLoading.value = false
  }
}

function formatSize(bytes: number) {
  if (!bytes) return ''
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

function formatDate(iso: string) {
  try {
    return new Date(iso).toLocaleString('zh-CN', {
      year: 'numeric', month: '2-digit', day: '2-digit',
      hour: '2-digit', minute: '2-digit',
    })
  } catch { return iso }
}

async function copyUrl() {
  if (!props.file) return
  await navigator.clipboard.writeText(props.file.url)
  toast.success('链接已复制')
}

async function copyMarkdown() {
  if (!props.file) return
  await navigator.clipboard.writeText(`![${props.file.name}](${props.file.url})`)
  toast.success('Markdown 已复制')
}

function onKey(e: KeyboardEvent) {
  if (!props.file) return
  if (e.key === 'Escape') emit('close')
  if (e.key === 'ArrowLeft' && props.hasPrev) emit('prev')
  if (e.key === 'ArrowRight' && props.hasNext) emit('next')
}

onMounted(() => document.addEventListener('keydown', onKey))
onUnmounted(() => document.removeEventListener('keydown', onKey))
</script>

<!-- 用于内部小行 -->
<script lang="ts">
import { defineComponent, h } from 'vue'
export const MetaRow = defineComponent({
  props: { label: String, value: String },
  setup(p) {
    return () => h('div', { class: 'flex items-baseline justify-between gap-2' }, [
      h('span', { class: 'text-xs text-zinc-500 shrink-0' }, p.label),
      h('span', { class: 'text-xs text-zinc-300 text-right truncate' }, p.value),
    ])
  },
})
</script>

<style scoped>
.lb-enter-active, .lb-leave-active { transition: opacity 0.15s ease; }
.lb-enter-from, .lb-leave-to { opacity: 0; }
</style>
