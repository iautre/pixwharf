<template>
  <div
    class="group relative bg-white rounded-xl border border-zinc-100 overflow-hidden hover:border-zinc-200 hover:shadow-sm cursor-pointer"
    @click="$emit('preview', file)"
  >
    <!-- 预览图 -->
    <div class="aspect-square bg-zinc-50 overflow-hidden">
      <img
        v-if="isImage"
        :src="file.url"
        :alt="file.name"
        class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
        loading="lazy"
      />
      <div v-else class="w-full h-full flex items-center justify-center">
        <FileIcon :size="40" class="text-zinc-300" />
      </div>
    </div>

    <!-- 悬浮操作层 -->
    <div class="absolute inset-0 bg-black/0 group-hover:bg-black/30 flex items-end justify-center pb-3 gap-2 opacity-0 group-hover:opacity-100 transition-all duration-200">
      <button
        @click.stop="copyUrl"
        class="p-2 rounded-lg bg-white/90 hover:bg-white text-zinc-700 shadow-sm"
        title="复制链接"
      >
        <Link :size="14" />
      </button>
      <button
        @click.stop="copyMarkdown"
        class="p-2 rounded-lg bg-white/90 hover:bg-white text-zinc-700 shadow-sm"
        title="复制 Markdown"
      >
        <Code :size="14" />
      </button>
      <button
        @click.stop="$emit('delete', file.key)"
        class="p-2 rounded-lg bg-red-50/90 hover:bg-red-100 text-red-600 shadow-sm"
        title="删除"
      >
        <Trash2 :size="14" />
      </button>
    </div>

    <!-- 有 EXIF 时显示拍摄参数小标签 -->
    <div
      v-if="file.meta?.fNumber || file.meta?.iso"
      class="absolute top-2 left-2 flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity"
    >
      <span v-if="file.meta?.fNumber" class="text-xs px-1.5 py-0.5 rounded bg-black/50 text-white/90 backdrop-blur-sm">
        {{ file.meta.fNumber }}
      </span>
      <span v-if="file.meta?.iso" class="text-xs px-1.5 py-0.5 rounded bg-black/50 text-white/90 backdrop-blur-sm">
        ISO {{ file.meta.iso }}
      </span>
    </div>

    <!-- 信息 -->
    <div class="px-3 py-2.5 border-t border-zinc-50">
      <p class="text-xs text-zinc-800 font-medium truncate">{{ file.name }}</p>
      <p class="text-xs text-zinc-400 mt-0.5 flex items-center gap-1.5">
        <span>{{ formatSize(file.size) }}</span>
        <span v-if="file.meta?.model" class="truncate text-zinc-300">· {{ file.meta.model }}</span>
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Link, Code, Trash2, FileIcon } from 'lucide-vue-next'
import { toast } from '@/composables/useToast'
import type { FileInfo } from '@/types/file'

const props = defineProps<{ file: FileInfo }>()
defineEmits<{
  delete: [key: string]
  preview: [file: FileInfo]
}>()

const IMAGE_EXTS = ['jpg', 'jpeg', 'png', 'gif', 'webp', 'svg', 'avif', 'tiff', 'heic']

const isImage = computed(() => {
  const ext = props.file.name?.split('.').pop()?.toLowerCase() ?? ''
  return IMAGE_EXTS.includes(ext) || props.file.mime?.startsWith('image/')
})

function formatSize(bytes: number) {
  if (!bytes) return ''
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

async function copyUrl() {
  await navigator.clipboard.writeText(props.file.url)
  toast.success('链接已复制')
}

async function copyMarkdown() {
  await navigator.clipboard.writeText(`![${props.file.name}](${props.file.url})`)
  toast.success('Markdown 已复制')
}
</script>
