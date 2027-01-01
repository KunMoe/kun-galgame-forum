<script setup lang="ts">
import type { ChatGroupPreview } from '#shared/types/chat'
import { chatProblemMessage } from '#shared/utils/api/chat'

definePageMeta({ middleware: 'auth' })

if (!useRuntimeConfig().public.chatEnabled) {
  throw createError({ statusCode: 404, statusMessage: 'Page Not Found' })
}
useKunDisableSeo('加入群聊')

const route = useRoute()
const act = useChatGroupActions()
const group = ref<ChatGroupPreview | null>(null)
const failure = ref('')

onMounted(async () => {
  const r = await act.preview(String(route.params.id))
  if (!r.ok) {
    failure.value =
      r.problem.status === 404 || r.problem.status === 422
        ? '这个群不存在，或者不是公开群'
        : chatProblemMessage(r.problem)
    return
  }
  if (r.data.standing === 'member' || r.data.standing === 'invited') {
    await navigateTo(`/messages/${r.data.conversation_id}`, { replace: true })
    return
  }
  group.value = r.data
})
</script>

<template>
  <div class="mx-auto flex w-full max-w-lg flex-col gap-4 py-10">
    <template v-if="group">
      <h1 class="text-center text-xl font-semibold">加入群聊</h1>
      <ChatGroupPreviewCard :group="group" />
    </template>
    <KunNull v-else-if="failure" :description="failure" />
    <KunLoading v-else />
  </div>
</template>
