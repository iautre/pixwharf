<template>
  <router-view />
  <Toast />
  <LoginModal />
</template>

<script setup lang="ts">
import Toast from '@/components/ui/Toast.vue'
import LoginModal from '@/components/LoginModal.vue'
</script>
