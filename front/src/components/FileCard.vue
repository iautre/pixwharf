<template>
  <div
    class="group relative border border-line bg-white hover:border-line-strong cursor-pointer"
    @click="$emit('preview', file)"
  >
    <!-- 预览 -->
    <div class="aspect-square overflow-hidden bg-zinc-50">
      <img
        v-if="isImage"
        :src="file.thumbUrl || file.url"
        :alt="file.name"
        class="w-full h-full object-cover"
        loading="lazy"
      />
      <div v-else class="w-full h-full grid place-items-center">
        <FileIcon :size="28" :stroke-width="1.2" class="text-muted/60" />
      </div>
    </div>

    <!-- 悬浮操作 -->
    <div class="absolute inset-0 flex items-center justify-center gap-1 bg-ink/25 opacity-0 group-hover:opacity-100 transition-opacity">
      <button
        class="w-7 h-7 grid place-items-center bg-white/95 text-ink hover:bg-white"
        title="复制链接"
        @click.stop="copyUrl"
      >
        <Link :size="12" :stroke-width="1.8" />
      </button>
      <button
        class="w-7 h-7 grid place-items-center bg-white/95 text-ink hover:bg-white"
        title="复制 Markdown"
        @click.stop="copyMarkdown"
      >
        <Code :size="12" :stroke-width="1.8" />
      </button>
      <button
        class="w-7 h-7 grid place-items-center bg-white/95 text-danger hover:bg-white"
        title="删除"
        @click.stop="$emit('delete', file.key)"
      >
        <Trash2 :size="12" :stroke-width="1.8" />
      </button>
    </div>

    <!-- 拍摄参数 -->
    <div
      v-if="file.meta?.fNumber || file.meta?.iso"
      class="absolute top-1.5 left-1.5 flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity"
    >
      <span v-if="file.meta?.fNumber" class="px-1 py-0.5 bg-ink/70 font-mono text-[9px] text-white/90">
        {{ file.meta.fNumber }}
      </span>
      <span v-if="file.meta?.iso" class="px-1 py-0.5 bg-ink/70 font-mono text-[9px] text-white/90">
        ISO {{ file.meta.iso }}
      </span>
    </div>

    <!-- 信息 -->
    <div class="px-2.5 py-2 border-t border-line">
      <p class="truncate text-[11.5px] leading-tight text-ink">{{ file.name }}</p>
      <p class="mt-1 font-mono text-[9.5px] tracking-[0.08em] text-muted">
        {{ formatSize(file.size) }}<span v-if="file.meta?.model" class="text-muted/60"> · {{ file.meta.model }}</span>
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Link, Code, Trash2, FileIcon } from '@lucide/vue'
import { copyText, formatSize } from '@/common/format'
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

async function copyUrl() {
  if (await copyText(props.file.url)) toast.success('链接已复制')
}

async function copyMarkdown() {
  if (await copyText(`![${props.file.name}](${props.file.url})`)) toast.success('Markdown 已复制')
}
</script>
