<script setup lang="ts">
import type { ChatGroupPreview } from '#shared/types/chat'

const props = defineProps<{
  group: ChatGroupPreview
  code?: string
  staff?: boolean
}>()

const act = useChatGroupActions()
const standing = ref(props.group.standing)
const busy = ref(false)

watch(
  () => props.group.standing,
  (v) => (standing.value = v)
)

const join = async () => {
  busy.value = true
  const r = props.code
    ? await act.joinInvite(props.code)
    : await act.join(props.group.conversation_id)
  busy.value = false
  if (!r) {
    return
  }
  if (r.status === 'requested') {
    standing.value = 'requested'
    useMessage('申请已提交，等管理员通过后就能进群', 'success')
    return
  }
  await navigateTo(`/messages/${r.conversation_id}`)
}
</script>

<template>
  <div
    class="border-default-200 bg-content1 flex items-center gap-3 rounded-lg border p-3"
  >
    <KunAvatar
      :user="{ id: 0, name: group.title, avatar: group.photo_url ?? '' }"
      size="xl"
      :is-navigation="false"
    />
    <div class="min-w-0 flex-1">
      <p class="truncate font-medium">{{ group.title }}</p>
      <p v-if="group.about" class="text-default-600 line-clamp-2 text-sm">
        {{ group.about }}
      </p>
      <p class="text-default-500 text-xs">
        {{ group.member_count }} 名成员
        <template v-if="group.requires_approval"> · 需要审核</template>
        <template v-if="group.visibility === 'private'"> · 私密群</template>
        <template v-if="group.suspended"> · 已停用</template>
      </p>
    </div>
    <KunButton
      v-if="staff && standing !== 'member'"
      variant="light"
      :href="`/messages/${group.conversation_id}`"
    >
      管理
    </KunButton>
    <KunButton
      v-if="standing === 'member' || standing === 'invited'"
      variant="flat"
      :href="`/messages/${group.conversation_id}`"
    >
      {{ standing === 'member' ? '打开' : '查看邀请' }}
    </KunButton>
    <KunButton v-else-if="standing === 'requested'" variant="flat" disabled>
      已申请
    </KunButton>
    <KunButton
      v-else-if="group.visibility === 'public' || code"
      color="primary"
      :loading="busy"
      @click="join"
    >
      {{ group.requires_approval ? '申请加入' : '加入' }}
    </KunButton>
  </div>
</template>
