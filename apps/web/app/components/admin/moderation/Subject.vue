<script setup lang="ts">
import type { ReviewSubject, UserRef } from '#shared/utils/api/schemas'
import { trustKindLabel, trustThreadLabel } from '~/constants/trust'

defineProps<{
  kind: string
  subject: ReviewSubject | null
  author?: UserRef | null
  href?: string
}>()
</script>

<template>
  <div class="space-y-2">
    <div
      v-if="!subject"
      class="border-default-200 text-default-500 rounded-lg border border-dashed p-3 text-sm"
    >
      论坛读不到这类内容（{{
        trustKindLabel(kind)
      }}），只能参考下面的举报说明和判断依据。
      <KunLink v-if="href" :to="href" target="_blank" class-name="inline">
        打开原页面看看
      </KunLink>
    </div>

    <div
      v-else-if="subject.state === 'gone'"
      class="border-default-200 text-default-500 rounded-lg border border-dashed p-3 text-sm"
    >
      这条内容已经被删除或不存在了。如果举报的问题仍然存在，可以参考下面举报人保存的截取内容。
    </div>

    <template v-else>
      <div v-if="subject.thread.length" class="space-y-2">
        <AdminModerationPost
          v-for="(post, index) in subject.thread"
          :key="index"
          :label="trustThreadLabel(post)"
          :title="post.title"
          :document="post.content"
          :state="post.state"
          :author="post.author"
          :authored-at="post.authored_at"
          :path="post.page_path"
          collapsible
        />
        <div class="text-default-400 flex items-center gap-1 pl-3 text-xs">
          <KunIcon name="lucide:corner-down-right" class="size-3.5" />
          被审核的内容是对上面的回应
        </div>
      </div>

      <AdminModerationPost
        :label="`被审核的${trustKindLabel(kind)}`"
        :title="subject.title"
        :document="subject.content"
        :state="subject.state"
        :author="author"
        :authored-at="subject.authored_at"
        :path="subject.page_path ?? href"
        highlight
      />
      <p
        v-if="subject.parent_title && !subject.thread.length"
        class="text-default-500 text-xs"
      >
        位于
        <KunLink
          v-if="subject.parent_path"
          :to="subject.parent_path"
          target="_blank"
          class-name="inline"
        >
          {{ subject.parent_title }}
        </KunLink>
        <span v-else>{{ subject.parent_title }}</span>
      </p>
    </template>
  </div>
</template>
