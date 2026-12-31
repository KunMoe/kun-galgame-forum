<script setup lang="ts">
import type { ChatConversation } from '#shared/types/chat'
import { chatProblemMessage } from '#shared/utils/api/chat'

const props = defineProps<{ conversation: ChatConversation }>()

const chat = useChatStore()
const act = useChatActions()
const busy = ref<'accept' | 'decline' | null>(null)

const accept = async () => {
  busy.value = 'accept'
  const r = await act.accept(props.conversation.id)
  if (r.ok) {
    await chat.open(props.conversation.id)
  } else {
    useMessage(chatProblemMessage(r.problem), 'warn')
  }
  busy.value = null
}

const decline = async () => {
  busy.value = 'decline'
  const r = await act.clearHistory(props.conversation.id, true)
  busy.value = null
  if (!r.ok) {
    useMessage(chatProblemMessage(r.problem), 'warn')
    return
  }
  await navigateTo('/messages')
}
</script>

<template>
  <div
    class="bg-default-100 flex min-h-0 flex-1 flex-col items-center justify-center gap-3 p-6 text-center"
  >
    <KunAvatar
      :user="{
        id: 0,
        name: conversation.title ?? '',
        avatar: conversation.photo_url ?? ''
      }"
      size="xl"
      :is-navigation="false"
    />
    <p class="text-lg font-semibold">{{ conversation.title }}</p>
    <p v-if="conversation.about" class="text-default-600 max-w-md text-sm">
      {{ conversation.about }}
    </p>
    <p class="text-default-500 text-sm">
      你被邀请加入这个群聊，现在有
      {{ conversation.member_count }} 名成员。接受后才能看到消息。
    </p>
    <div class="flex gap-2">
      <KunButton
        variant="flat"
        :loading="busy === 'decline'"
        :disabled="busy === 'accept'"
        @click="decline"
      >
        拒绝
      </KunButton>
      <KunButton
        color="primary"
        :loading="busy === 'accept'"
        :disabled="busy === 'decline'"
        @click="accept"
      >
        接受邀请
      </KunButton>
    </div>
  </div>
</template>
