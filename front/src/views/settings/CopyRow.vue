<template>
  <div class="flex items-center justify-between gap-3 bg-zinc-50 rounded-lg px-3 py-2.5">
    <div class="min-w-0">
      <p class="text-xs text-zinc-400">{{ label }}</p>
      <p class="text-xs font-mono text-zinc-700 truncate mt-0.5">{{ value }}</p>
    </div>
    <button
      @click="copy"
      class="shrink-0 p-1.5 rounded-md hover:bg-zinc-200 text-zinc-500 hover:text-zinc-700"
      :title="copied ? '已复制' : '复制'"
    >
      <Check v-if="copied" :size="13" class="text-emerald-500" />
      <Copy v-else :size="13" />
    </button>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Copy, Check } from 'lucide-vue-next'

const props = defineProps<{ label: string; value: string }>()
const copied = ref(false)

async function copy() {
  await navigator.clipboard.writeText(props.value)
  copied.value = true
  setTimeout(() => { copied.value = false }, 2000)
}
</script>
