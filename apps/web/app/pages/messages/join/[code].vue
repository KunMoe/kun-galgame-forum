<script setup lang="ts">
import type { ChatGroupPreview } from '#shared/types/chat'
import { chatProblemMessage } from '#shared/utils/api/chat'

definePageMeta({ middleware: 'auth' })

if (!useRuntimeConfig().public.chatEnabled) {
  throw createError({ statusCode: 404, statusMessage: 'Page Not Found' })
}
useKunDisableSeo('加入群聊')

const code = useRoute().params.code as string
const act = useChatGroupActions()
const group = ref<ChatGroupPreview | null>(null)
const failure = ref('')

onMounted(async () => {
  const r = await act.invite(code)
  if (r.ok) {
    group.value = r.data
  } else {
    failure.value =
      r.problem.status === 404
        ? '这个邀请链接已失效，请向群成员要一个新的'
        : chatProblemMessage(r.problem)
  }
})
</script>

<template>
  <div class="mx-auto flex w-full max-w-lg flex-col gap-4 py-10">
    <h1 class="text-center text-xl font-semibold">加入群聊</h1>
    <ChatGroupPreviewCard v-if="group" :group="group" :code="code" />
    <KunNull v-else-if="failure" :description="failure" />
    <KunLoading v-else />
  </div>
</template>
