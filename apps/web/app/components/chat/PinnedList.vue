<script setup lang="ts">
import type { ChatMessage } from '#shared/types/chat'

defineProps<{ messages: ChatMessage[] }>()
const emit = defineEmits<{ jump: [seq: number] }>()
const person = useChatPerson()
</script>

<template>
  <KunNull v-if="!messages.length" description="还没有置顶消息" />
  <div v-else class="flex flex-col">
    <button
      v-for="m in messages"
      :key="m.id"
      type="button"
      class="hover:bg-default-100 flex w-full items-start gap-3 rounded-lg px-2 py-2 text-left transition-colors"
      @click="emit('jump', m.seq)"
    >
      <KunIcon name="lucide:pin" class="text-primary mt-1 size-4 shrink-0" />
      <span class="min-w-0 flex-1 text-sm">
        <b>{{ person(m.sender_id).name }}</b>
        <span class="text-default-600 line-clamp-2 break-words">
          {{ m.text || '图片' }}
        </span>
      </span>
    </button>
  </div>
</template>
