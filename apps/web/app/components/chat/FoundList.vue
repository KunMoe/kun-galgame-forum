<script setup lang="ts">
import type { ChatFound, ChatMessage } from '#shared/types/chat'

const props = defineProps<{
  id: string
  // What to look for; null = nothing yet.
  query: Record<string, string> | null
  emptyText: string
}>()
const emit = defineEmits<{ jump: [seq: number]; counted: [n: number] }>()

const act = useChatActions()
const person = useChatPerson()
const items = ref<ChatMessage[]>([])
const cursor = ref<string | undefined>()
const loading = ref(false)
const asked = ref(false)

let run = 0
const load = async (more = false) => {
  const q = props.query
  if (!q) {
    items.value = []
    asked.value = false
    return
  }
  const mine = ++run
  loading.value = true
  const r: ChatFound | null = await act.search(props.id, {
    ...q,
    ...(more && cursor.value ? { cursor: cursor.value } : {})
  })
  if (mine !== run) {
    return
  }
  loading.value = false
  asked.value = true
  items.value = more ? [...items.value, ...(r?.items ?? [])] : (r?.items ?? [])
  cursor.value = r?.next_cursor
  emit('counted', items.value.length)
}
watch(
  () => JSON.stringify([props.id, props.query]),
  () => void load(),
  { immediate: true }
)

const preview = (m: ChatMessage) =>
  m.text || (m.media?.type === 'sticker' ? '贴纸' : '图片')
</script>

<template>
  <div class="flex flex-col">
    <KunLoading v-if="loading && !items.length" />
    <KunNull v-else-if="asked && !items.length" :description="emptyText" />
    <button
      v-for="m in items"
      :key="m.id"
      type="button"
      class="hover:bg-default-100 flex w-full items-start gap-3 rounded-lg px-2 py-2 text-left transition-colors"
      @click="emit('jump', m.seq)"
    >
      <KunAvatar :user="person(m.sender_id)" size="md" :is-navigation="false" />
      <span class="min-w-0 flex-1">
        <span class="flex items-baseline gap-2">
          <span class="truncate text-sm font-medium">
            {{ person(m.sender_id).name }}
          </span>
          <span class="text-default-500 ml-auto shrink-0 text-xs">
            {{ formatTimeDifference(m.created_at) }}
          </span>
        </span>
        <span class="text-default-600 line-clamp-2 text-sm break-words">
          {{ preview(m) }}
        </span>
      </span>
    </button>
    <KunButton
      v-if="cursor"
      variant="light"
      size="sm"
      class-name="mx-auto my-2"
      :loading="loading"
      @click="load(true)"
    >
      加载更多
    </KunButton>
  </div>
</template>
