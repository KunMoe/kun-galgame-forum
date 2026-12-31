<script setup lang="ts">
import type { ChatMessage, ChatReactorPage } from '#shared/types/chat'

const props = defineProps<{
  message: ChatMessage | null
  reaction?: string | null
}>()
const emit = defineEmits<{ close: [] }>()

const chat = useChatStore()
const act = useChatActions()
const person = useChatPerson()
const tab = ref('all')
const items = ref<ChatReactorPage['items'] | null>(null)
const cursor = ref<string | undefined>()

const open = computed({
  get: () => !!props.message,
  set: (v) => {
    if (!v) {
      emit('close')
    }
  }
})
const emojiOf = (key: string) =>
  chat.reactions.find((r) => r.key === key)?.emoji ?? key
const tabs = computed(() => {
  const list = props.message?.reactions ?? []
  const total = list.reduce((n, r) => n + r.count, 0)
  return [
    { value: 'all', textValue: `全部 ${total}` },
    ...list.map((r) => ({
      value: r.reaction,
      textValue: `${emojiOf(r.reaction)} ${r.count}`
    }))
  ]
})

const load = async (more = false) => {
  const m = props.message
  if (!m) {
    return
  }
  const r = await act.reactors(m.id, {
    ...(tab.value === 'all' ? {} : { reaction: tab.value }),
    ...(more && cursor.value ? { cursor: cursor.value } : {})
  })
  items.value = more
    ? [...(items.value ?? []), ...(r?.items ?? [])]
    : (r?.items ?? [])
  cursor.value = r?.next_cursor
}
watch(
  () => props.message,
  () => {
    items.value = null
    tab.value = props.reaction ?? 'all'
    void load()
  }
)
watch(tab, () => {
  items.value = null
  void load()
})
</script>

<template>
  <KunModal v-model="open" title="谁回应了" inner-class-name="w-full max-w-sm">
    <KunTab
      v-model="tab"
      :items="tabs"
      variant="underlined"
      color="primary"
      size="sm"
    />
    <div class="mt-3 h-80 overflow-y-auto">
      <KunLoading v-if="!items" />
      <template v-else>
        <div
          v-for="i in items"
          :key="i.user_id"
          class="flex items-center gap-3 py-2 text-sm"
        >
          <KunAvatar :user="person(i.user_id)" size="sm" />
          <span class="min-w-0 flex-1 truncate">
            {{ person(i.user_id).name }}
          </span>
          <span class="text-lg leading-none">{{ emojiOf(i.reaction) }}</span>
        </div>
        <KunButton
          v-if="cursor"
          variant="light"
          size="sm"
          class-name="mx-auto"
          @click="load(true)"
        >
          加载更多
        </KunButton>
      </template>
    </div>
  </KunModal>
</template>
