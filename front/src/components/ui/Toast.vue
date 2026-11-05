<template>
  <Teleport to="body">
    <div class="fixed bottom-6 left-1/2 -translate-x-1/2 z-[90] flex flex-col items-center gap-2 pointer-events-none">
      <TransitionGroup name="toast">
        <div
          v-for="t in toasts"
          :key="t.id"
          class="flex items-center gap-2.5 bg-ink pl-3 pr-4 py-2.5 pointer-events-auto"
        >
          <span class="w-[2px] h-3.5 shrink-0" :class="barClass(t.type)" />
          <span class="text-[12px] tracking-[0.01em] text-paper/90">{{ t.message }}</span>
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
  transition: opacity 0.2s ease, transform 0.2s ease;
}
.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateY(6px);
}
</style>
