<template>
<a-list
    :grid-props="{ gutter: [20, 20], sm: 12, md: 8, lg: 6, xl: 4 }"
    :data="dataSource"
    :bordered="false"
  >
    <template #item="{ item }">
      
          <a-list-item>
            <a-image
                width="200px"
                :src="item.src"
                :title="item.title"
                :description="item.description"
            /></a-list-item>
        
    </template>
  </a-list>
</template>
<script lang="ts" setup>
import {ref} from 'vue'
const dataSource  = [
    {
        src: "https://p1-arco.byteimg.com/tos-cn-i-uwbnlip3yd/a8c8cdb109cb051163646151a4a5083b.png~tplv-uwbnlip3yd-webp.webp", 
        title:"我是标题",
        description: "描述描述描述"
    },
    {
        src: "https://p1-arco.byteimg.com/tos-cn-i-uwbnlip3yd/a8c8cdb109cb051163646151a4a5083b.png~tplv-uwbnlip3yd-webp.webp", 
        title:"我是标题",
        description: "描述描述描述"
    },
    {
        src: "https://p1-arco.byteimg.com/tos-cn-i-uwbnlip3yd/a8c8cdb109cb051163646151a4a5083b.png~tplv-uwbnlip3yd-webp.webp", 
        title:"我是标题",
        description: "描述描述描述"
    },
    {
        src: "https://p1-arco.byteimg.com/tos-cn-i-uwbnlip3yd/a8c8cdb109cb051163646151a4a5083b.png~tplv-uwbnlip3yd-webp.webp", 
        title:"我是标题",
        description: "描述描述描述"
    },
    {
        src: "https://p1-arco.byteimg.com/tos-cn-i-uwbnlip3yd/a8c8cdb109cb051163646151a4a5083b.png~tplv-uwbnlip3yd-webp.webp", 
        title:"我是标题",
        description: "描述描述描述"
    },
    {
        src: "https://p1-arco.byteimg.com/tos-cn-i-uwbnlip3yd/a8c8cdb109cb051163646151a4a5083b.png~tplv-uwbnlip3yd-webp.webp", 
        title:"我是标题",
        description: "描述描述描述"
    },
    {
        src: "https://p1-arco.byteimg.com/tos-cn-i-uwbnlip3yd/a8c8cdb109cb051163646151a4a5083b.png~tplv-uwbnlip3yd-webp.webp", 
        title:"我是标题",
        description: "描述描述描述"
    },
    {
        src: "https://p1-arco.byteimg.com/tos-cn-i-uwbnlip3yd/a8c8cdb109cb051163646151a4a5083b.png~tplv-uwbnlip3yd-webp.webp", 
        title:"我是标题",
        description: "描述描述描述"
    },
    {
        src: "https://p1-arco.byteimg.com/tos-cn-i-uwbnlip3yd/a8c8cdb109cb051163646151a4a5083b.png~tplv-uwbnlip3yd-webp.webp", 
        title:"我是标题",
        description: "描述描述描述"
    },
    {
        src: "https://p1-arco.byteimg.com/tos-cn-i-uwbnlip3yd/a8c8cdb109cb051163646151a4a5083b.png~tplv-uwbnlip3yd-webp.webp", 
        title:"我是标题",
        description: "描述描述描述"
    },
]
</script>