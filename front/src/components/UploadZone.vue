<template>
  <div
    class="relative rounded-2xl border-2 border-dashed transition-all duration-200 cursor-pointer"
    :class="isDragging
      ? 'border-indigo-400 bg-indigo-50'
      : 'border-zinc-200 bg-zinc-50/50 hover:border-zinc-300 hover:bg-zinc-50'"
    @dragover.prevent="isDragging = true"
    @dragleave="isDragging = false"
    @drop.prevent="handleDrop"
    @click="triggerInput"
  >
    <input ref="inputRef" type="file" multiple accept="image/*,video/*" @change="handleFiles" />

    <!-- 上传中状态 -->
    <div v-if="uploading" class="py-12 text-center">
      <div class="inline-flex flex-col items-center gap-3">
        <div class="relative w-12 h-12">
          <svg class="w-12 h-12 -rotate-90" viewBox="0 0 48 48">
            <circle cx="24" cy="24" r="20" fill="none" stroke="#e4e4e7" stroke-width="4" />
            <circle
              cx="24" cy="24" r="20" fill="none" stroke="#6366f1" stroke-width="4"
              stroke-linecap="round"
              :stroke-dasharray="`${percent * 1.257} 125.7`"
              class="transition-all duration-300"
            />
          </svg>
          <span class="absolute inset-0 flex items-center justify-center text-xs font-semibold text-indigo-600">
            {{ percent }}%
          </span>
        </div>
        <p class="text-sm text-zinc-600">正在上传...</p>
      </div>
    </div>

    <!-- 默认状态 -->
    <div v-else class="py-12 text-center">
      <div class="inline-flex w-12 h-12 rounded-xl bg-indigo-50 items-center justify-center mb-4">
        <UploadCloud :size="22" class="text-indigo-500" :class="isDragging && 'scale-110'" />
      </div>
      <p class="text-sm font-medium text-zinc-700">
        {{ isDragging ? '松开鼠标上传' : '拖拽文件到此处' }}
      </p>
      <p class="text-xs text-zinc-400 mt-1">或 <span class="text-indigo-600 font-medium">点击选择文件</span></p>
      <p class="text-xs text-zinc-300 mt-3">支持图片、视频文件，可多选</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { UploadCloud } from 'lucide-vue-next'

const props = defineProps<{ uploading: boolean; percent: number }>()
const emit = defineEmits<{ files: [files: File[]] }>()

const isDragging = ref(false)
const inputRef = ref<HTMLInputElement>()

function triggerInput() {
  if (!props.uploading) inputRef.value?.click()
}

function handleFiles(e: Event) {
  const files = Array.from((e.target as HTMLInputElement).files ?? [])
  if (files.length) emit('files', files)
  if (inputRef.value) inputRef.value.value = ''
}

function handleDrop(e: DragEvent) {
  isDragging.value = false
  const files = Array.from(e.dataTransfer?.files ?? [])
  if (files.length) emit('files', files)
}
</script>
