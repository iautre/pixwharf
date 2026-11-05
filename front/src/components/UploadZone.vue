<template>
  <div
    class="relative border cursor-pointer transition-colors duration-150"
    :class="isDragging
      ? 'border-accent bg-accent-soft/50'
      : 'border-line bg-white/70 hover:border-line-strong'"
    @dragover.prevent="isDragging = true"
    @dragleave="isDragging = false"
    @drop.prevent="handleDrop"
    @click="triggerInput"
  >
    <input ref="inputRef" type="file" multiple accept="image/*,video/*" @change="handleFiles" />

    <!-- 上传中 -->
    <div v-if="uploading" class="py-10 text-center">
      <div class="inline-flex flex-col items-center gap-3">
        <div class="relative w-11 h-11">
          <svg class="w-11 h-11 -rotate-90" viewBox="0 0 44 44">
            <circle cx="22" cy="22" r="19" fill="none" stroke="#e4e2db" stroke-width="2" />
            <circle
              cx="22" cy="22" r="19" fill="none" stroke="#2f5548" stroke-width="2"
              stroke-linecap="round"
              :stroke-dasharray="`${percent * 1.194} 119.4`"
              class="transition-all duration-200"
            />
          </svg>
          <span class="absolute inset-0 flex items-center justify-center font-mono text-[10px] text-accent">
            {{ percent }}%
          </span>
        </div>
        <p class="font-mono text-[10px] tracking-[0.16em] uppercase text-muted">正在上传</p>
      </div>
    </div>

    <!-- 默认 -->
    <div v-else class="py-9 text-center">
      <div class="inline-grid place-items-center w-9 h-9 rounded-full border border-line mb-3.5">
        <ArrowUp :size="13" :stroke-width="1.7" class="text-ink-soft" />
      </div>
      <p class="text-[12.5px] text-ink">
        {{ isDragging ? '松开鼠标上传' : '拖拽文件到此处' }}
      </p>
      <p class="mt-1 font-mono text-[10px] tracking-[0.12em] text-muted">
        或点击选择 · 支持多选
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ArrowUp } from '@lucide/vue'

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
