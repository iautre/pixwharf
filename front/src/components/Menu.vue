<template>
  <a-row class="grid-demo" justify="space-between" style="">
    <a-col :span="12">
      <div><a-menu mode="horizontal">
          <a-menu-item key="0" disabled>
            <div :style="{
              width: '80px',
              height: '30px',
              borderRadius: '2px',
              // background: 'var(--color-fill-3)',
              cursor: 'text',
              fontSize: 'x-large',
              color: 'black',
            }" >ImgCloud</div>
          </a-menu-item>
          <a-menu-item key="0" disabled>
            <div :style="{
              width: '120px',
              height: '30px',
              borderRadius: '2px',
              // background: 'var(--color-fill-3)',
              cursor: 'text',
              // color: 'black',
            }" >一个在线图床</div>
          </a-menu-item>
        </a-menu></div>
    </a-col>
    <a-col :span="12" style="text-align: right;">
      <div><a-menu mode="horizontal" :default-selected-keys="[menuStore.currentKey]" @menu-item-click="chag">
          <a-menu-item key="home">上传</a-menu-item>
          <!-- <a-menu-item key="photo">相册</a-menu-item> -->
          <a-menu-item key="login">我的</a-menu-item>
          <a-menu-item key="4">文档</a-menu-item>
        </a-menu></div>
    </a-col>
  </a-row>
</template>
<script lang="ts" setup>
import useMenuStore from '@/store/modules/menu'
import useUserStore from '@/store/modules/user'

import { useRouter, useRoute } from 'vue-router'
const menuStore = useMenuStore()
const userStore = useUserStore()
const router = useRouter()
const route = useRoute()
menuStore.changeMenu(route.name ? route.name.toString() : "")
const chag = (e: string) => {
  menuStore.changeMenu(e)
  router.push({ name: menuStore.currentKey })
  if (e === "login") {
    // userStore.loginShow()
  }
}
</script>
<style scoped>

</style>