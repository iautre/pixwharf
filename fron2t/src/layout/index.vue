<template>
   <a-layout style="height: 100vh;">
      <a-layout-header style="border-bottom: 1px solid var(--color-neutral-3);">
        <component :is="Menu" />
      </a-layout-header>
      <a-layout-content style="margin: 0 auto;padding: 20px;"><router-view/></a-layout-content>
      <a-layout-footer style="text-align: center;">Footer</a-layout-footer>
    </a-layout>
  
</template>

<script lang="ts" setup>
import Menu from '@/components/Menu.vue'
</script>

<style scoped>

</style>
  