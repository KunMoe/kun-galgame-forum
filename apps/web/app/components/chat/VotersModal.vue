<script setup lang="ts">
import type { ChatMessage, ChatVoterPage } from '#shared/types/chat'

const props = defineProps<{ message: ChatMessage | null; option: number }>()
const emit = defineEmits<{ close: [] }>()

const act = useChatActions()
const person = useChatPerson()
const items = ref<ChatVoterPage['items'] | null>(null)
const cursor = ref<string | undefined>()

const open = computed({
  get: () => !!props.message,
  set: (v) => {
    if (!v) {
      emit('close')
    }
  }
})
const title = computed(
  () =>
    props.message?.poll?.options.find((o) => o.id === props.option)?.text ?? ''
)
const load = async (more = false) => {
  if (!props.message) {
    return
  }
  const r = await act.voters(
    props.message.id,
    props.option,
    more ? cursor.value : undefined
  )
  items.value = [...(more ? (items.value ?? []) : []), ...(r?.items ?? [])]
  cursor.value = r?.next_cursor
}
watch(
  () => [props.message, props.option],
  () => {
    items.value = null
    void load()
  }
)
</script>

<template>
  <KunModal v-model="open" :title="title" inner-class-name="w-full max-w-sm">
    <div class="h-80 overflow-y-auto">
      <KunLoading v-if="!items" />
      <KunNull v-else-if="!items.length" description="还没有人选" />
      <template v-else>
        <div
          v-for="i in items"
          :key="i.user_id"
          class="flex items-center gap-3 py-2 text-sm"
        >
          <KunAvatar :user="person(i.user_id)" size="sm" />
          <span class="truncate">{{ person(i.user_id).name }}</span>
        </div>
        <KunButton v-if="cursor" variant="light" size="sm" @click="load(true)">
          加载更多
        </KunButton>
      </template>
    </div>
  </KunModal>
</template>
