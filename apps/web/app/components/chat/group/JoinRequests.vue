<script setup lang="ts">
import type { ChatJoinRequestList } from '#shared/types/chat'

const props = defineProps<{ id: string }>()

const chat = useChatStore()
const act = useChatGroupActions()
const person = useChatPerson()

const items = ref<ChatJoinRequestList['items'] | null>(null)
const busy = ref<string | null>(null)

const load = async () => {
  const r = await act.requests(props.id)
  items.value = r?.items ?? []
}
onMounted(load)
watch(
  () => chat.model.groups[props.id]?.join_request_count,
  (now, before) => {
    if ((now ?? 0) > (before ?? 0)) {
      void load()
    }
  }
)

const decide = async (userId: string, approve: boolean) => {
  busy.value = userId
  const ok = await act.decide(props.id, userId, approve)
  busy.value = null
  if (ok) {
    items.value = items.value?.filter((i) => i.user_id !== userId) ?? null
  }
}
</script>

<template>
  <KunLoading v-if="!items" />
  <KunNull v-else-if="!items.length" description="没有待处理的入群申请" />
  <ul v-else class="flex flex-col">
    <li
      v-for="i in items"
      :key="i.user_id"
      class="flex items-center gap-3 py-2"
    >
      <KunAvatar :user="person(i.user_id)" size="md" />
      <div class="min-w-0 flex-1">
        <p class="truncate text-sm font-medium">{{ person(i.user_id).name }}</p>
        <p class="text-default-500 text-xs">
          {{ formatTimeDifference(i.created_at) }} ·
          {{ i.invite_link_id ? '通过邀请链接' : '来自公开群列表' }}
        </p>
      </div>
      <KunButton
        size="sm"
        variant="light"
        :disabled="busy === i.user_id"
        @click="decide(i.user_id, false)"
      >
        拒绝
      </KunButton>
      <KunButton
        size="sm"
        color="primary"
        :loading="busy === i.user_id"
        @click="decide(i.user_id, true)"
      >
        通过
      </KunButton>
    </li>
  </ul>
</template>
