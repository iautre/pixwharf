<template>
  <button
    v-bind="$attrs"
    :disabled="disabled || loading"
    :class="[baseClass, variantClass, sizeClass, 'disabled:opacity-40 disabled:cursor-not-allowed']"
  >
    <Loader2 v-if="loading" :size="13" class="animate-spin" />
    <slot />
  </button>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Loader2 } from '@lucide/vue'

const props = withDefaults(defineProps<{
  variant?: 'primary' | 'secondary' | 'ghost' | 'danger'
  size?: 'sm' | 'md' | 'lg'
  loading?: boolean
  disabled?: boolean
}>(), {
  variant: 'primary',
  size: 'md',
  loading: false,
  disabled: false,
})

const baseClass = 'inline-flex items-center justify-center gap-2 font-medium cursor-pointer select-none focus:outline-none focus-visible:ring-1 focus-visible:ring-accent'

const variantClass = computed(() => ({
  primary: 'bg-ink text-paper hover:bg-black',
  secondary: 'border border-line bg-white text-ink hover:border-line-strong',
  ghost: 'text-ink-soft hover:text-ink hover:bg-white',
  danger: 'border border-danger/25 bg-white text-danger hover:border-danger/50',
}[props.variant]))

const sizeClass = computed(() => ({
  sm: 'h-7 px-3 text-[11.5px]',
  md: 'h-8 px-4 text-[12.5px]',
  lg: 'h-10 px-5 text-[13px]',
}[props.size]))
</script>
