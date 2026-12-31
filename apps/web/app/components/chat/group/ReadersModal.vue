<script setup lang="ts">
import type { ChatMessage } from '#shared/types/chat'

const props = defineProps<{ message: ChatMessage | null }>()
const emit = defineEmits<{ close: [] }>()

const act = useChatGroupActions()
const person = useChatPerson()
const readers = ref<string[] | null>(null)

const open = computed({
  get: () => !!props.message,
  set: (v) => {
    if (!v) {
      emit('close')
    }
  }
})

watch(
  () => props.message,
  async (m) => {
    readers.value = null
    if (!m) {
      return
    }
    const r = await act.readBy(m.id)
    if (r) {
      readers.value = r.items.map((i) => i.user_id)
    } else {
      emit('close')
    }
  }
)
</script>

<template>
  <KunModal v-model="open" title="谁读过" inner-class-name="w-full max-w-sm">
    <KunLoading v-if="!readers" />
    <KunNull v-else-if="!readers.length" description="还没有人读过" />
    <ul v-else class="max-h-80 overflow-y-auto">
      <li
        v-for="id in readers"
        :key="id"
        class="flex items-center gap-3 py-2 text-sm"
      >
        <KunAvatar :user="person(id)" size="sm" />
        {{ person(id).name }}
      </li>
    </ul>
  </KunModal>
</template>
