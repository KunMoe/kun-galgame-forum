<script setup lang="ts">
import type { ChatConversation } from '#shared/types/chat'
import { isChatAdmin } from '~/utils/chatGroupModel'

export type ChatGroupInfoTab =
  | 'profile'
  | 'members'
  | 'links'
  | 'requests'
  | 'settings'
  | 'bans'
  | 'log'

const props = defineProps<{ conversation: ChatConversation }>()
const open = defineModel<boolean>({ default: false })
const tab = defineModel<ChatGroupInfoTab>('tab', { default: 'profile' })

const chat = useChatStore()
const admin = computed(() => isChatAdmin(props.conversation.me.role))
const waiting = computed(
  () => chat.model.groups[props.conversation.id]?.join_request_count ?? 0
)

const tabs = computed(() => [
  { value: 'profile', textValue: '资料' },
  { value: 'members', textValue: '成员' },
  ...(admin.value
    ? [
        { value: 'links', textValue: '邀请链接' },
        {
          value: 'requests',
          textValue: waiting.value ? `入群申请 ${waiting.value}` : '入群申请'
        },
        { value: 'settings', textValue: '设置' },
        { value: 'bans', textValue: '封禁' },
        { value: 'log', textValue: '操作记录' }
      ]
    : [])
])

watch(admin, (is) => {
  if (!is && tab.value !== 'members') {
    tab.value = 'profile'
  }
})
</script>

<template>
  <KunModal
    v-model="open"
    :title="conversation.title ?? '群聊'"
    inner-class-name="w-full max-w-2xl"
  >
    <KunTab
      v-model="tab"
      :items="tabs"
      variant="underlined"
      color="primary"
      size="sm"
    />
    <div class="mt-4 h-[60dvh] max-h-[560px] overflow-y-auto pr-1">
      <ChatGroupProfile
        v-if="tab === 'profile'"
        :conversation="conversation"
        @close="open = false"
      />
      <ChatGroupMembers
        v-else-if="tab === 'members'"
        :conversation="conversation"
      />
      <ChatGroupInviteLinks v-else-if="tab === 'links'" :id="conversation.id" />
      <ChatGroupJoinRequests
        v-else-if="tab === 'requests'"
        :id="conversation.id"
      />
      <ChatGroupSettings
        v-else-if="tab === 'settings'"
        :conversation="conversation"
      />
      <ChatGroupBans v-else-if="tab === 'bans'" :id="conversation.id" />
      <ChatGroupAdminLog v-else-if="tab === 'log'" :id="conversation.id" />
    </div>
  </KunModal>
</template>
