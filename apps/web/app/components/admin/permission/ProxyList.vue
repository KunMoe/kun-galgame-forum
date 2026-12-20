<script setup lang="ts">
import { KUN_PROXY_PERMISSIONS } from '~/constants/permission'
</script>

<template>
  <KunCard
    :is-hoverable="false"
    :is-transparent="false"
    content-class="space-y-3"
  >
    <div>
      <h2 class="text-lg font-semibold">由 NextMoe 决定的权限（这里改不了）</h2>
      <p class="text-default-500 text-sm">
        下面这些操作，最终由
        NextMoe（未萌）判断一个人能不能做，论坛这里只是照着显示。想调整的话，需要到
        NextMoe 那边修改。
      </p>
    </div>

    <div class="space-y-2">
      <div
        v-for="item in KUN_PROXY_PERMISSIONS"
        :key="item.key"
        class="border-default-100 flex flex-wrap items-center justify-between gap-2 rounded-lg border px-3 py-2"
      >
        <div class="flex items-center gap-2">
          <KunIcon name="lucide:external-link" class="text-default-400" />
          <span class="text-sm font-medium">{{ item.label }}</span>
        </div>
        <span class="text-default-500 text-xs">{{ item.note }}</span>
      </div>
    </div>

    <KunInfo
      color="info"
      description="这里只是列出来方便查看，勾选状态不能修改。"
    />
  </KunCard>
</template>
