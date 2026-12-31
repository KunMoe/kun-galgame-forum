<script setup lang="ts">
import type { ChatGroupPreview } from '#shared/types/chat'

const props = defineProps<{ id: string }>()

const act = useChatGroupActions()
const group = ref<ChatGroupPreview | null>(null)
const asked = ref(false)

onMounted(async () => {
  const r = await act.preview(props.id)
  group.value = r.ok ? r.data : null
  asked.value = true
})
</script>

<template>
  <div class="flex h-full flex-col items-center justify-center gap-4 p-6">
    <KunLoading v-if="!asked" />
    <template v-else-if="group">
      <p class="text-default-600 text-sm">加入这个群后就能看到消息</p>
      <ChatGroupPreviewCard :group="group" class="w-full max-w-md" />
    </template>
    <KunNull v-else description="这个对话不存在，或者你没有加入" />
  </div>
</template>
