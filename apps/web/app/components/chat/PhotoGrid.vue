<script setup lang="ts">
import type { ChatMessage } from '#shared/types/chat'

const props = defineProps<{ id: string }>()
const emit = defineEmits<{ jump: [seq: number] }>()

const act = useChatActions()
const items = ref<ChatMessage[] | null>(null)
const cursor = ref<string | undefined>()

const load = async (more = false) => {
  const r = await act.search(props.id, {
    media: 'photo',
    ...(more && cursor.value ? { cursor: cursor.value } : {})
  })
  items.value = [...(more ? (items.value ?? []) : []), ...(r?.items ?? [])]
  cursor.value = r?.next_cursor
}
onMounted(() => void load())
</script>

<template>
  <KunLoading v-if="!items" />
  <KunNull v-else-if="!items.length" description="还没有图片" />
  <div v-else class="flex flex-col gap-2">
    <div class="grid grid-cols-3 gap-1 sm:grid-cols-4">
      <button
        v-for="m in items"
        :key="m.id"
        type="button"
        class="aspect-square overflow-hidden rounded-md"
        aria-label="跳到这张图片"
        @click="emit('jump', m.seq)"
      >
        <img
          :src="m.media?.url ?? ''"
          alt=""
          loading="lazy"
          decoding="async"
          class="size-full object-cover transition-transform hover:scale-105"
        />
      </button>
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
  </div>
</template>
