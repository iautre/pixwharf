<template>
  <div class="p-8 max-w-2xl mx-auto space-y-6">
    <div>
      <h1 class="text-lg font-semibold text-zinc-900">API 接口</h1>
      <p class="text-sm text-zinc-500 mt-0.5">接入上传服务的接口地址</p>
    </div>

    <!-- 外部接入 -->
    <div class="bg-white rounded-xl border border-zinc-100">
      <div class="px-6 py-4 border-b border-zinc-50">
        <h2 class="text-sm font-semibold text-zinc-900">外部接入（按 AppKey）</h2>
        <p class="text-xs text-zinc-400 mt-0.5">通过应用 Key + Secret 鉴权，适合第三方集成</p>
      </div>
      <div class="px-6 py-4 space-y-2">
        <CopyRow label="GET  获取 STS Token" :value="`${origin}/sts/:appKey`" />
        <CopyRow label="POST 保存上传结果" :value="`${origin}/sts/:appKey`" />
        <CopyRow label="POST 直接上传文件" :value="`${origin}/upload/:appKey`" />
      </div>
    </div>

    <!-- 管理端 -->
    <div class="bg-white rounded-xl border border-zinc-100">
      <div class="px-6 py-4 border-b border-zinc-50">
        <h2 class="text-sm font-semibold text-zinc-900">管理端（需登录）</h2>
        <p class="text-xs text-zinc-400 mt-0.5">用登录后的 Bearer Token 鉴权，管理自己的文件</p>
      </div>
      <div class="px-6 py-4 space-y-2">
        <CopyRow label="GET  获取 STS Token（默认应用）" :value="`${origin}/api/file/sts`" />
        <CopyRow label="GET  获取 STS Token（指定应用）" :value="`${origin}/api/file/sts?appId={id}`" />
        <CopyRow label="POST 保存上传结果" :value="`${origin}/api/file/sts`" />
        <CopyRow label="GET  文件列表" :value="`${origin}/api/file`" />
        <CopyRow label="DELETE 删除文件" :value="`${origin}/api/file/:key`" />
      </div>
    </div>

    <!-- 驱动管理 -->
    <div class="bg-white rounded-xl border border-zinc-100">
      <div class="px-6 py-4 border-b border-zinc-50">
        <h2 class="text-sm font-semibold text-zinc-900">驱动管理</h2>
      </div>
      <div class="px-6 py-4 space-y-2">
        <CopyRow label="GET    驱动列表" :value="`${origin}/api/driver`" />
        <CopyRow label="POST   添加驱动" :value="`${origin}/api/driver`" />
        <CopyRow label="PUT    更新驱动" :value="`${origin}/api/driver/:id`" />
        <CopyRow label="DELETE 删除驱动" :value="`${origin}/api/driver/:id`" />
      </div>
    </div>

    <!-- 应用管理 -->
    <div class="bg-white rounded-xl border border-zinc-100">
      <div class="px-6 py-4 border-b border-zinc-50">
        <h2 class="text-sm font-semibold text-zinc-900">应用管理</h2>
      </div>
      <div class="px-6 py-4 space-y-2">
        <CopyRow label="GET    应用列表" :value="`${origin}/api/app`" />
        <CopyRow label="POST   添加应用" :value="`${origin}/api/app`" />
        <CopyRow label="PUT    更新应用" :value="`${origin}/api/app/:id`" />
        <CopyRow label="DELETE 删除应用" :value="`${origin}/api/app/:id`" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import CopyRow from '../CopyRow.vue'
const origin = window.location.origin
</script>
