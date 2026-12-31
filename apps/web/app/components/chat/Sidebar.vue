<script setup lang="ts">
import type { ChatConversation, ChatFolder } from '#shared/types/chat'
import { chatFolderOf, chatMuted } from '~/utils/chatModel'

const props = defineProps<{ openId: string | null }>()

const chat = useChatStore()
const folder = ref<ChatFolder>('inbox')
const showSettings = ref(false)
const showCreate = ref(false)

const tabs = computed(() => [
  { value: 'inbox', textValue: '全部' },
  {
    value: 'requests',
    textValue: chat.state?.request_count
      ? `消息请求 ${chat.state.request_count}`
      : '消息请求'
  },
  { value: 'archive', textValue: '已归档' }
])

watch(folder, (f) => void chat.loadFolder(f), { immediate: true })

const openFolder = computed(() => {
  const c = props.openId ? chat.model.conversations[props.openId] : undefined
  return c ? chatFolderOf(c) : null
})
watch(
  openFolder,
  (f) => {
    if (f) {
      folder.value = f
    }
  },
  { immediate: true }
)

const items = computed(() => chat.list(folder.value))

const saved = (c: ChatConversation) => c.peer_id === chat.model.me
const titleOf = (c: ChatConversation) =>
  saved(c) ? '收藏夹' : (c.title ?? undefined)

const peer = (c: ChatConversation) =>
  c.peer_id ? (chat.model.users[c.peer_id] ?? null) : null

const senderLabel = (c: ChatConversation) => {
  const m = c.last_message
  if (!m || m.kind !== 'message') {
    return null
  }
  if (m.sender_id === chat.model.me) {
    return '你'
  }
  return c.kind === 'group'
    ? (chat.model.users[m.sender_id]?.name ?? null)
    : null
}

const draftOf = (c: ChatConversation) =>
  c.me.draft && c.id !== props.openId
    ? { text: c.me.draft.text, entities: c.me.draft.entities }
    : null

// The number of a group that only alerts for mentions is grey: it is not what
// lights the badge.
const quiet = (c: ChatConversation) =>
  chatMuted(c) || c.me.notification_level === 'mentions'

const statusOf = (c: ChatConversation) => {
  const m = c.last_message
  if (!m || saved(c) || m.kind === 'service' || m.sender_id !== chat.model.me) {
    return undefined
  }
  return m.seq <= c.peer_read_seq ? 'read' : 'sent'
}

const emptyText = computed(() => {
  switch (folder.value) {
    case 'requests':
      return '没有待处理的消息请求'
    case 'archive':
      return '没有归档的对话'
    default:
      return '还没有私信，去用户主页打个招呼吧'
  }
})
</script>

<template>
  <div class="bg-content1 flex h-full flex-col">
    <div class="border-default-200 border-b px-3 pt-3">
      <div class="mb-2 flex items-center justify-between">
        <h1 class="text-lg font-semibold">私信</h1>
        <div class="flex items-center">
          <KunButton
            variant="light"
            size="sm"
            :is-icon-only="true"
            :href="`/messages?to=${chat.model.me}`"
            aria-label="收藏夹"
            title="收藏夹：给自己留的消息"
          >
            <KunIcon name="lucide:bookmark" class="size-4" />
          </KunButton>
          <KunButton
            v-if="chat.state?.may_create_group"
            variant="light"
            size="sm"
            :is-icon-only="true"
            aria-label="新建群聊"
            title="新建群聊"
            @click="showCreate = true"
          >
            <KunIcon name="lucide:message-circle-plus" class="size-4" />
          </KunButton>
          <KunButton
            variant="light"
            size="sm"
            :is-icon-only="true"
            href="/messages/groups"
            aria-label="公开群"
            title="公开群"
          >
            <KunIcon name="lucide:compass" class="size-4" />
          </KunButton>
          <KunButton
            variant="light"
            size="sm"
            :is-icon-only="true"
            aria-label="私信设置"
            @click="showSettings = true"
          >
            <KunIcon name="lucide:settings" class="size-4" />
          </KunButton>
        </div>
      </div>
      <KunTab
        v-model="folder"
        :items="tabs"
        variant="underlined"
        color="primary"
        size="sm"
      />
    </div>

    <div class="flex min-h-0 flex-1 flex-col gap-0.5 overflow-y-auto p-1.5">
      <KunChatConversationItem
        v-for="c in items"
        :key="c.id"
        class="shrink-0"
        :href="`/messages/${c.id}`"
        :kind="c.kind"
        :user="peer(c)"
        :title="titleOf(c)"
        :avatar="c.photo_url"
        :last-message="c.last_message"
        :last-message-sender="senderLabel(c)"
        :users="chat.users"
        :current-user-id="chat.model.me"
        :typing="chat.typing[c.id] ?? []"
        :draft="draftOf(c)"
        :unread-count="c.id === props.openId ? 0 : c.me.unread_count"
        :mention-count="c.me.unread_mention_count"
        :marked-unread="c.me.marked_unread"
        :muted="quiet(c)"
        :pinned="c.me.pinned_rank !== null"
        :status="statusOf(c)"
        :selected="c.id === props.openId"
      />

      <KunNull
        v-if="!items.length && chat.folders[folder].loaded"
        :description="emptyText"
      />

      <KunButton
        v-if="chat.folders[folder].next"
        variant="light"
        size="sm"
        class-name="mx-auto my-2 shrink-0"
        :loading="chat.folders[folder].loading"
        @click="chat.loadFolder(folder, true)"
      >
        加载更多
      </KunButton>
    </div>

    <ChatSettingsModal v-model="showSettings" />
    <ChatGroupCreateModal v-model="showCreate" />
  </div>
</template>
