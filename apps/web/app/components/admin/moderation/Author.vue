<script setup lang="ts">
import type { ReviewAuthor } from '#shared/utils/api/schemas'
import { KUN_USER_ROLE_MAP } from '~/constants/user'
import { toKunUser } from '~/utils/userRef'

const props = defineProps<{
  author: ReviewAuthor
  isUserSubject?: boolean
}>()

const emit = defineEmits<{
  showHistory: []
}>()

const profile = computed(() => props.author.profile)
const accountAdminURL = computed(
  () => `${useRuntimeConfig().public.oauthAdminUrl}/users`
)

const counts = computed(() => {
  const c = profile.value.counts
  return [
    { label: '话题', value: c.topic_count },
    { label: '回复', value: c.reply_count },
    { label: '话题评论', value: c.topic_comment_count },
    { label: '社区评论', value: c.community_comment_count },
    { label: '资源', value: c.galgame_resource_count },
    { label: '评价', value: c.galgame_rating_count },
    { label: '工具', value: c.toolset_count },
    { label: '关注者', value: c.follower_count }
  ].filter((item) => item.value !== null)
})

const pastText = (value: number | null) => (value === null ? '—' : value)
</script>

<template>
  <div class="border-default-200 space-y-2.5 rounded-lg border p-3 text-sm">
    <div class="flex flex-wrap items-center gap-2">
      <span class="text-default-500 text-xs font-semibold">
        {{ isUserSubject ? '被举报的用户' : '作者' }}
      </span>
      <UserHoverCard :user-id="Number(profile.id)">
        <KunUserChip :user="toKunUser(profile)" size="sm" />
      </UserHoverCard>
      <span class="text-default-400 text-xs">ID {{ profile.id }}</span>
      <KunChip v-if="!author.is_account_active" color="danger" size="xs">
        已封禁或已注销
      </KunChip>
      <KunChip
        v-for="role in profile.roles"
        :key="role"
        color="primary"
        variant="flat"
        size="xs"
      >
        {{ KUN_USER_ROLE_MAP[role] ?? role }}
      </KunChip>
    </div>

    <div class="text-default-500 flex flex-wrap gap-x-3 gap-y-1 text-xs">
      <span class="flex items-center gap-1">
        注册于
        <KunTime :time="profile.created_at" type="date" show-year />
      </span>
      <span>萌萌点 {{ profile.moemoepoint }}</span>
      <span v-for="item in counts" :key="item.label">
        {{ item.label }} {{ item.value }}
      </span>
    </div>

    <p
      v-if="profile.bio"
      class="text-default-600 line-clamp-3 text-xs break-words whitespace-pre-wrap"
    >
      {{ profile.bio }}
    </p>

    <div class="flex flex-wrap items-center gap-2 text-xs">
      <span class="text-default-500">以前被举报的处理结果</span>
      <KunChip
        :color="author.past_actioned_count ? 'danger' : 'default'"
        variant="flat"
        size="xs"
      >
        违规 {{ pastText(author.past_actioned_count) }} 次
      </KunChip>
      <KunChip variant="flat" size="xs">
        不违规 {{ pastText(author.past_dismissed_count) }} 次
      </KunChip>
    </div>

    <div class="flex flex-wrap gap-2">
      <KunButton
        size="xs"
        variant="flat"
        color="primary"
        @click="emit('showHistory')"
      >
        <KunIcon name="lucide:history" />
        只看此用户的审核记录
      </KunButton>
      <KunButton
        size="xs"
        variant="flat"
        :href="`/user/${profile.id}`"
        target="_blank"
      >
        <KunIcon name="lucide:user" />
        个人主页
      </KunButton>
      <KunButton
        size="xs"
        variant="flat"
        color="danger"
        :href="accountAdminURL"
        target="_blank"
      >
        <KunIcon name="lucide:external-link" />
        去 {{ nextmoe.admin }} 封号
      </KunButton>
    </div>
  </div>
</template>
