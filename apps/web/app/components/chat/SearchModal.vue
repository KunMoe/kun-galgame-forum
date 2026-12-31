<script setup lang="ts">
import { refDebounced } from '@vueuse/core'
import type { ChatMessage } from '#shared/types/chat'

const props = defineProps<{
  id: string
  // Set to list the answers to this message instead of searching by words.
  repliesTo?: ChatMessage | null
}>()
const open = defineModel<boolean>({ default: false })
const emit = defineEmits<{ jump: [seq: number] }>()

const words = ref('')
const settled = refDebounced(words, 300)
const query = computed((): Record<string, string> | null => {
  if (props.repliesTo) {
    return { reply_to_seq: String(props.repliesTo.seq) }
  }
  const q = settled.value.trim()
  return q ? { q } : null
})

watch(open, (v) => {
  if (v) {
    words.value = ''
  }
})

const jump = (seq: number) => {
  open.value = false
  emit('jump', seq)
}
</script>

<template>
  <KunModal
    v-model="open"
    :title="repliesTo ? '回复' : '搜索消息'"
    inner-class-name="w-full max-w-lg"
  >
    <div class="flex h-[60dvh] max-h-[560px] flex-col gap-3">
      <KunInput
        v-if="!repliesTo"
        v-model="words"
        placeholder="输入消息里的文字"
        aria-label="搜索消息"
        autofocus
      />
      <p
        v-else
        class="border-primary text-default-600 line-clamp-2 border-l-2 pl-2 text-sm"
      >
        {{ repliesTo.text || '图片' }}
      </p>
      <div class="min-h-0 flex-1 overflow-y-auto">
        <ChatFoundList
          v-if="open"
          :id="id"
          :query="query"
          empty-text="没有找到消息"
          @jump="jump"
        />
      </div>
    </div>
  </KunModal>
</template>
