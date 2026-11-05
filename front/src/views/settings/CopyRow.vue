<template>
  <div class="flex items-center justify-between gap-3 border border-line bg-paper px-3 py-2.5">
    <div class="min-w-0">
      <p class="label-mono text-muted">{{ label }}</p>
      <p class="mt-1.5 truncate font-mono text-[11px] text-ink">{{ value }}</p>
    </div>
    <button
      @click="copy"
      class="shrink-0 p-1.5 text-muted hover:text-ink"
      :title="copied ? '已复制' : '复制'"
    >
      <Check v-if="copied" :size="13" class="text-accent" />
      <Copy v-else :size="13" :stroke-width="1.7" />
    </button>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Copy, Check } from '@lucide/vue'

const props = defineProps<{ label: string; value: string }>()
const copied = ref(false)

async function copy() {
  await navigator.clipboard.writeText(props.value)
  copied.value = true
  setTimeout(() => { copied.value = false }, 2000)
}
</script>
