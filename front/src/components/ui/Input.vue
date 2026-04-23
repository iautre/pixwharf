<template>
  <div class="relative">
    <div v-if="$slots.prefix" class="absolute inset-y-0 left-3 flex items-center pointer-events-none text-zinc-400">
      <slot name="prefix" />
    </div>
    <input
      v-bind="$attrs"
      :value="modelValue"
      @input="$emit('update:modelValue', ($event.target as HTMLInputElement).value)"
      :class="[
        'block w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 placeholder:text-zinc-400',
        'focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500',
        $slots.prefix ? 'pl-9' : '',
        $slots.suffix ? 'pr-9' : '',
      ]"
    />
    <div v-if="$slots.suffix" class="absolute inset-y-0 right-3 flex items-center pointer-events-none text-zinc-400">
      <slot name="suffix" />
    </div>
  </div>
</template>

<script setup lang="ts">
defineOptions({ inheritAttrs: false })
defineProps<{ modelValue?: string }>()
defineEmits(['update:modelValue'])
</script>
