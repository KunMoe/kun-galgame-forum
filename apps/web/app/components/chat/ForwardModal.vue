<script setup lang="ts">
import type { ChatConversation } from '#shared/types/chat'
import { chatProblemMessage } from '#shared/utils/api/chat'

const props = defineProps<{ from: string; seqs: number[] | null }>()
const emit = defineEmits<{ close: []; done: [] }>()

const chat = useChatStore()
const act = useChatActions()
const keyword = ref('')
const sending = ref<string | null>(null)

const open = computed({
  get: () => !!props.seqs?.length,
  set: (v) => {
    if (!v) {
      emit('close')
    }
  }
})
watch(open, (v) => {
  if (v) {
    keyword.value = ''
    void chat.loadFolder('inbox')
  }
})

const nameOf = (c: ChatConversation) => {
  if (c.peer_id && c.peer_id === chat.model.me) {
    return '收藏夹'
  }
  return c.title ?? (c.peer_id ? (chat.model.users[c.peer_id]?.name ?? '') : '')
}
const pictureOf = (c: ChatConversation) =>
  c.photo_url ?? (c.peer_id ? (chat.model.users[c.peer_id]?.avatar ?? '') : '')

const targets = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  return chat
    .list('inbox')
    .filter((c) => c.me.member !== false && nameOf(c).toLowerCase().includes(q))
})

const send = async (c: ChatConversation) => {
  if (!props.seqs) {
    return
  }
  sending.value = c.id
  const r = await act.forward(c.id, props.from, props.seqs)
  sending.value = null
  if (!r.ok) {
    useMessage(chatProblemMessage(r.problem), 'warn')
    return
  }
  useMessage(`已转发给 ${nameOf(c)}`, 'success')
  emit('done')
  if (c.id !== props.from) {
    await navigateTo(`/messages/${c.id}`)
  }
}
</script>

<template>
  <KunModal
    v-model="open"
    :title="`转发 ${seqs?.length ?? 0} 条消息`"
    inner-class-name="w-full max-w-sm"
  >
    <div class="flex h-[60dvh] max-h-[480px] flex-col gap-3">
      <KunInput
        v-model="keyword"
        placeholder="搜索对话"
        aria-label="搜索对话"
      />
      <div class="min-h-0 flex-1 overflow-y-auto">
        <button
          v-for="c in targets"
          :key="c.id"
          type="button"
          class="hover:bg-default-100 flex w-full items-center gap-3 rounded-lg px-2 py-2 text-left transition-colors disabled:opacity-50"
          :disabled="!!sending"
          @click="send(c)"
        >
          <KunAvatar
            :user="{ id: 0, name: nameOf(c), avatar: pictureOf(c) }"
            size="md"
            :is-navigation="false"
          />
          <KunIcon
            v-if="c.kind === 'group'"
            name="lucide:users"
            class="text-default-500 size-4 shrink-0"
          />
          <span class="min-w-0 flex-1 truncate text-sm font-medium">
            {{ nameOf(c) }}
          </span>
          <KunIcon
            v-if="sending === c.id"
            name="lucide:loader-circle"
            class="size-4 shrink-0 animate-spin"
          />
        </button>
        <KunNull v-if="!targets.length" description="没有找到对话" />
      </div>
    </div>
  </KunModal>
</template>
