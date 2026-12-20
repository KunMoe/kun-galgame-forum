<script setup lang="ts">
import type { UserContent, UserSearchHit } from '#shared/utils/api/schemas'
import { settle } from '#shared/utils/api/problem'
import { toKunUser } from '~/utils/userRef'

const props = defineProps<{
  userId: string
  user: UserSearchHit | null
}>()

const api = useApiClient()
const kunUser = computed<KunUser>(() =>
  props.user
    ? toKunUser(props.user)
    : { id: Number(props.userId), name: `用户 ID ${props.userId}`, avatar: '' }
)

type CountKey = {
  [K in keyof UserContent]: K extends `${string}_count` ? K : never
}[keyof UserContent]

const STAT_LABELS: { key: Exclude<CountKey, 'total_count'>; label: string }[] =
  [
    { key: 'topic_count', label: '话题' },
    { key: 'reply_count', label: '回复' },
    { key: 'topic_comment_count', label: '话题评论' },
    { key: 'rating_count', label: '评分' },
    { key: 'resource_count', label: '资源' },
    { key: 'website_count', label: '收录的网站（清除时转给本站，不删除）' },
    { key: 'toolset_count', label: '工具' },
    { key: 'toolset_resource_count', label: '工具资源' },
    { key: 'community_post_count', label: '社区评论' },
    { key: 'poll_count', label: '投票' },
    { key: 'lottery_count', label: '抽奖' },
    { key: 'quiz_count', label: '题目' },
    { key: 'collection_count', label: '收藏夹' },
    { key: 'draft_count', label: '草稿' },
    { key: 'todo_count', label: '待办' },
    { key: 'chat_message_count', label: '私聊消息' },
    { key: 'message_count', label: '通知' },
    { key: 'interaction_count', label: '点赞、收藏等互动' }
  ]

const content = ref<UserContent | null>(null)
const isLoading = ref(false)
const purgedTotal = ref<number | null>(null)

const isPermOpen = ref(false)
const isPurgeOpen = ref(false)

const countText = (value: number | null) => (value === null ? '?' : value)

const nonZero = computed(() => {
  const c = content.value
  return c ? STAT_LABELS.filter((item) => c[item.key] !== 0) : []
})

const breakdown = computed(() => {
  const c = content.value
  if (!c) {
    return ''
  }
  return STAT_LABELS.filter((item) => c[item.key])
    .map((item) => `${item.label} ${c[item.key]}`)
    .join('、')
})

const isEmpty = computed(
  () =>
    content.value?.total_count === 0 && content.value.community_post_count === 0
)

const loadContent = async () => {
  isLoading.value = true
  const result = await settle(
    api.GET('/admin/user-contents/{user_id}', {
      params: { path: { user_id: props.userId } }
    })
  )
  isLoading.value = false
  if (!result.ok) {
    reportProblem(result.problem)
    return
  }
  content.value = result.data
}

const handlePurged = async () => {
  const total = content.value?.total_count ?? 0
  purgedTotal.value = total
  useMessage(`已清除 ${kunUser.value.name} 的 ${total} 项内容`, 'success')
  await loadContent()
}
</script>

<template>
  <div class="border-default-200 flex flex-col gap-3 rounded-lg border p-3">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex min-w-0 items-center gap-2">
        <UserHoverCard v-if="user" :user-id="kunUser.id">
          <KunUserChip :user="kunUser" />
        </UserHoverCard>
        <template v-else>
          <KunAvatar :user="kunUser" />
          <div class="min-w-0">
            <p class="font-medium">用户 ID {{ userId }}</p>
            <p class="text-default-500 text-xs">
              按 ID 查找。名字搜不到时多半是已被封禁或注销
            </p>
          </div>
        </template>
        <span v-if="user" class="text-default-400 text-xs"
          >ID {{ userId }}</span
        >
      </div>

      <div class="flex shrink-0 items-center gap-2">
        <KunButton size="sm" variant="flat" @click="isPermOpen = true">
          <KunIcon name="lucide:shield-check" />
          调整权限
        </KunButton>
        <KunButton
          v-if="!content"
          size="sm"
          variant="flat"
          color="primary"
          :loading="isLoading"
          :disabled="isLoading"
          @click="loadContent"
        >
          <KunIcon name="lucide:list" />
          看看 TA 发了什么
        </KunButton>
      </div>
    </div>

    <AdminPermissionUserPanel v-model="isPermOpen" :user="kunUser" />

    <div v-if="user?.bio" class="text-default-500 line-clamp-2 text-sm">
      {{ user.bio }}
    </div>

    <template v-if="content">
      <p v-if="isEmpty" class="text-default-500 text-sm">
        这个用户在本论坛没有任何内容。
      </p>
      <div v-else class="flex flex-wrap gap-2 text-sm">
        <KunChip
          v-for="item in nonZero"
          :key="item.key"
          size="sm"
          variant="flat"
          color="primary"
        >
          {{ item.label }} {{ countText(content[item.key]) }}
        </KunChip>
      </div>

      <div
        v-if="!isEmpty || purgedTotal !== null"
        class="flex flex-wrap items-center justify-between gap-3"
      >
        <span class="text-default-700 text-sm">
          {{
            purgedTotal !== null
              ? `已清除 ${purgedTotal} 项内容`
              : content.is_protected
                ? '这是版主或管理员的账号，不能一键清除'
                : `一共 ${content.total_count} 项内容`
          }}
        </span>

        <KunButton
          color="danger"
          :loading="isLoading"
          :disabled="isLoading || content.is_protected || isEmpty"
          @click="isPurgeOpen = true"
        >
          <KunIcon name="lucide:trash-2" />
          一键清除全部内容
        </KunButton>
      </div>

      <AdminUserPurgeDialog
        v-model="isPurgeOpen"
        :user-id="userId"
        :name="kunUser.name"
        :content="content"
        :breakdown="breakdown"
        @purged="handlePurged"
      />
    </template>
  </div>
</template>
