<template>
  <div class="w-full space-y-6 px-8 py-9 md:px-10">
    <section class="border border-line bg-white">
      <div class="px-5 py-4 border-b border-line">
        <h2 class="text-sm font-semibold">外部接入（appKey 兼容接口）</h2>
        <p class="mt-1 text-xs text-gray-500">旧版客户端使用的 appKey 协议地址，保持兼容。</p>
      </div>
      <div class="divide-y divide-line">
        <CopyRow label="GET    获取 STS 凭证" :value="`${origin}/sts/:key`" />
        <CopyRow label="POST   登记已上传对象" :value="`${origin}/sts/:key`" />
        <CopyRow label="POST   直接上传文件" :value="`${origin}/upload/:key`" />
        <CopyRow label="GET    文件外链" :value="`${origin}/:key/:type`" />
      </div>
    </section>

    <section class="border border-line bg-white">
      <div class="px-5 py-4 border-b border-line">
        <h2 class="text-sm font-semibold">文件与凭证（RESTful）</h2>
      </div>
      <div class="divide-y divide-line">
        <CopyRow label="GET    查询 STS 凭证" :value="`${origin}/api/sts-tokens`" />
        <CopyRow label="POST   创建文件（multipart）" :value="`${origin}/api/files`" />
        <CopyRow label="GET    文件列表（分页 / 搜索 / 标签）" :value="`${origin}/api/files?page=1&size=40&q=&tag=`" />
        <CopyRow label="GET    文件详情" :value="`${origin}/api/files/:key`" />
        <CopyRow label="PATCH  更新文件信息" :value="`${origin}/api/files/:key`" />
        <CopyRow label="DELETE 删除文件" :value="`${origin}/api/files/:key`" />
        <CopyRow label="POST   AI 识别建议" :value="`${origin}/api/files/:key/ai-suggestions`" />
        <CopyRow label="POST   生成图片规格（all / ids / keys）" :value="`${origin}/api/file-processes`" />
      </div>
    </section>

    <section class="border border-line bg-white">
      <div class="px-5 py-4 border-b border-line">
        <h2 class="text-sm font-semibold">驱动管理</h2>
      </div>
      <div class="divide-y divide-line">
        <CopyRow label="GET    驱动列表" :value="`${origin}/api/drivers`" />
        <CopyRow label="POST   添加驱动" :value="`${origin}/api/drivers`" />
        <CopyRow label="PATCH  更新驱动" :value="`${origin}/api/drivers/:id`" />
        <CopyRow label="DELETE 删除驱动" :value="`${origin}/api/drivers/:id`" />
      </div>
    </section>

    <section class="border border-line bg-white">
      <div class="px-5 py-4 border-b border-line">
        <h2 class="text-sm font-semibold">应用管理</h2>
      </div>
      <div class="divide-y divide-line">
        <CopyRow label="GET    应用列表" :value="`${origin}/api/apps`" />
        <CopyRow label="POST   添加应用" :value="`${origin}/api/apps`" />
        <CopyRow label="PATCH  更新应用" :value="`${origin}/api/apps/:id`" />
        <CopyRow label="DELETE 删除应用" :value="`${origin}/api/apps/:id`" />
      </div>
    </section>

    <section class="border border-line bg-white">
      <div class="px-5 py-4 border-b border-line">
        <h2 class="text-sm font-semibold">驱动迁移</h2>
      </div>
      <div class="divide-y divide-line">
        <CopyRow label="GET    任务列表" :value="`${origin}/api/migrations`" />
        <CopyRow label="POST   创建任务" :value="`${origin}/api/migrations`" />
        <CopyRow label="GET    任务详情（轮询进度）" :value="`${origin}/api/migrations/:id`" />
        <CopyRow label="PATCH  取消任务" :value="`${origin}/api/migrations/:id`" />
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import CopyRow from '../CopyRow.vue'
const origin = window.location.origin
</script>
