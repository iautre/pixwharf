<template>
  <Teleport to="body">
    <div class="pointer-events-none fixed inset-x-0 bottom-6 z-[120] flex flex-col items-center gap-2 px-4">
      <TransitionGroup name="toast">
        <div
          v-for="t in toasts"
          :key="t.id"
          class="pointer-events-auto flex max-w-[min(92vw,420px)] items-start gap-2.5 bg-ink px-3 py-2.5"
        >
          <span class="mt-[3px] h-3.5 w-[2px] shrink-0" :class="barClass(t.type)" />
          <span class="break-words text-[12px] leading-relaxed tracking-[0.01em] text-paper/90">{{ t.message }}</span>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { toast, type ToastType } from '@/composables/useToast'

const { toasts } = toast

function barClass(type: ToastType) {
  return {
    success: 'bg-accent',
    error: 'bg-danger',
    warning: 'bg-amber-400',
    info: 'bg-paper/50',
  }[type]
}
</script>

<style scoped>
.toast-enter-active,
.toast-leave-active {
  transition: opacity 0.2s ease;
}
.toast-enter-from,
.toast-leave-to {
  opacity: 0;
}
</style>
