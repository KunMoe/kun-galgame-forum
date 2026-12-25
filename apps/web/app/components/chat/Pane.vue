<script setup lang="ts">
import {
  formatKunChatMarkdown,
  parseKunChatMarkdown,
  type KunChatFormattedText,
  type KunChatMessageAction,
  type KunChatReplyQuote
} from '@kungal/ui-vue'
import type { ChatMessage } from '#shared/types/chat'
import type { ApiResult } from '#shared/utils/api/problem'
import { chatProblemMessage } from '#shared/utils/api/chat'
import { isChatAdmin } from '~/utils/chatGroupModel'
import type { ChatGroupInfoTab } from '~/components/chat/group/InfoModal.vue'

const props = defineProps<{ id: string }>()

const EDIT_WINDOW = 48 * 3600 * 1000
const READ_BY_WINDOW = 7 * 24 * 3600 * 1000

const chat = useChatStore()
const act = useChatActions()
const groupAct = useChatGroupActions()
const {
  attachments,
  attach: addFiles,
  collect,
  remove: removeAttachment,
  retry: retryAttachment
} = useChatAttachments()

const conv = computed(() => chat.model.conversations[props.id] ?? null)
const win = computed(() => chat.model.windows[props.id] ?? null)
const peer = computed(() =>
  conv.value?.peer_id ? (chat.model.users[conv.value.peer_id] ?? null) : null
)
const typing = computed(() => chat.typing[props.id] ?? [])
const pinned = computed(
  () =>
    conv.value?.pinned_messages ??
    win.value?.items.filter((m) => m.pinned_at && m.seq > 0) ??
    []
)
const isGroup = computed(() => conv.value?.kind === 'group')
const admin = computed(() => isChatAdmin(conv.value?.me.role ?? 'member'))
const may = useChatGroupRights(conv)
const infoOpen = ref(false)
const infoTab = ref<ChatGroupInfoTab>('profile')
const readersOf = ref<ChatMessage | null>(null)
const joinRequests = computed(() =>
  admin.value ? (chat.model.groups[props.id]?.join_request_count ?? 0) : 0
)
const mentions = computed(() => conv.value?.me.unread_mention_count ?? 0)

const showInfo = (tab: ChatGroupInfoTab) => {
  infoTab.value = tab
  infoOpen.value = true
}

const incomingRequest = computed(
  () =>
    !!conv.value &&
    !isGroup.value &&
    !conv.value.me.accepted &&
    conv.value.last_message?.sender_id !== chat.model.me
)

const openedReadSeq = ref<number | null>(null)
const draft = ref('')
const replyTo = ref<ChatMessage | null>(null)
const quote = ref<KunChatReplyQuote | null>(null)
const editing = ref<ChatMessage | null>(null)
const list = ref<{
  scrollToSeq: (seq: number) => boolean
  scrollToBottom: () => void
} | null>(null)
const composer = ref<{ insertText: (text: string) => void } | null>(null)
const loadingOlder = ref(false)
const loadingNewer = ref(false)
const requestBusy = ref<'accept' | 'delete' | null>(null)
const deleting = ref<ChatMessage | null>(null)
const reporting = ref<ChatMessage | null>(null)

let savedDraft = ''

const persistDraft = async (id: string) => {
  if (draft.value === savedDraft || !chat.model.conversations[id]) {
    return
  }
  savedDraft = draft.value
  await act.saveDraft(
    id,
    parseKunChatMarkdown(draft.value),
    replyTo.value?.seq ?? null
  )
}

watch(
  () => props.id,
  async (id, previous) => {
    if (previous) {
      void persistDraft(previous)
      chat.reads.flush(previous)
    }
    openedReadSeq.value = null
    replyTo.value = null
    quote.value = null
    editing.value = null
    attachments.value = []
    await chat.open(id)
    const c = chat.model.conversations[id]
    openedReadSeq.value = c?.me.last_read_seq ?? 0
    draft.value = c?.me.draft
      ? formatKunChatMarkdown(c.me.draft.text, c.me.draft.entities)
      : ''
    savedDraft = draft.value
  },
  { immediate: true }
)
onBeforeUnmount(() => {
  void persistDraft(props.id)
  chat.reads.flush(props.id)
})
onMounted(() => void chat.loadReactions())

const notify = <T,>(r: ApiResult<T> | undefined) => {
  if (r && !r.ok) {
    useMessage(chatProblemMessage(r.problem), 'warn')
  }
  return r
}

const actions = (m: ChatMessage, own: boolean): KunChatMessageAction[] => {
  if (m.status === 'failed') {
    return ['retry', 'delete']
  }
  const age = Date.now() - Date.parse(m.created_at)
  const out: KunChatMessageAction[] = may.write
    ? ['reply', 'quote', 'copy']
    : ['copy']
  if (own && m.text && may.write && age < EDIT_WINDOW) {
    out.push('edit')
  }
  if (conv.value?.me.accepted && may.pin) {
    out.push(m.pinned_at ? 'unpin' : 'pin')
  }
  if (conv.value?.group?.features.read_by && age < READ_BY_WINDOW) {
    out.push({ key: 'read-by', label: '谁读过', icon: 'lucide:eye' })
  }
  if (may.deleteFor(own)) {
    out.push('delete')
  }
  if (!own) {
    out.push('report')
  }
  return out
}

const onAction = async (
  action: string,
  m: ChatMessage,
  detail: { quote?: KunChatReplyQuote }
) => {
  switch (action) {
    case 'reply':
    case 'quote':
      editing.value = null
      replyTo.value = m
      quote.value = detail.quote ?? null
      break
    case 'edit':
      editing.value = m
      break
    case 'pin':
    case 'unpin':
      notify(await act.pin(props.id, m.seq, action === 'pin'))
      break
    case 'retry':
      notify(await act.retry(m))
      break
    case 'delete':
      if (m.status === 'failed') {
        act.discard(m)
      } else {
        deleting.value = m
      }
      break
    case 'report':
      reporting.value = m
      break
    case 'read-by':
      readersOf.value = m
      break
  }
}

const jumpToMention = async () => {
  const r = await groupAct.mentions(props.id)
  const target = r?.seqs[0]
  if (target === undefined) {
    return
  }
  if (!list.value?.scrollToSeq(target)) {
    await jump(target)
  }
  await groupAct.readMentions(props.id, [target])
}

const attach = (picked: File[]) => {
  if (!may.sendMedia) {
    useMessage('这个群不允许普通成员发送图片', 'warn')
    return
  }
  addFiles(picked)
}

// The composer has already emptied itself when it emits.
const giveBack = async (
  body: KunChatFormattedText,
  reply: ChatMessage | null,
  q: KunChatReplyQuote | null
) => {
  await nextTick()
  draft.value = formatKunChatMarkdown(body.text, body.entities)
  replyTo.value = reply
  quote.value = q
}

const send = async (body: KunChatFormattedText) => {
  const id = props.id
  const reply = replyTo.value
  const q = quote.value
  if (may.waitSeconds > 0) {
    useMessage(`慢速模式：还需等待 ${may.waitSeconds} 秒`, 'warn')
    await giveBack(body, reply, q)
    return
  }
  savedDraft = ''
  const { photos, failed } = await collect(() => props.id === id)
  if (failed) {
    useMessage('有图片上传失败，点击图片可重试', 'warn')
  }
  if (!photos.length) {
    if (body.text) {
      notify(await act.send(id, body, { replyTo: reply, quote: q }))
    }
    return
  }
  for (const [i, photo] of photos.entries()) {
    const last = i === photos.length - 1
    notify(
      await act.send(id, last ? body : { text: '', entities: [] }, {
        replyTo: i === 0 ? reply : null,
        quote: i === 0 ? q : null,
        media: { type: 'photo', ...photo }
      })
    )
  }
}

const stickers = useStickerPacks()

const sendSticker = async (src: string) => {
  const image = stickers.image(src)
  if (!image) {
    return
  }
  if (may.waitSeconds > 0) {
    useMessage(`慢速模式：还需等待 ${may.waitSeconds} 秒`, 'warn')
    return
  }
  const reply = replyTo.value
  const q = quote.value
  replyTo.value = null
  quote.value = null
  notify(
    await act.send(
      props.id,
      { text: '', entities: [] },
      {
        replyTo: reply,
        quote: q,
        media: {
          type: 'sticker',
          image_hash: image.hash,
          width: image.width,
          height: image.height,
          thumbhash: image.thumbhash,
          url: src
        }
      }
    )
  )
}

const edit = async (body: KunChatFormattedText, target: ChatMessage) =>
  notify(await act.edit(target, body))

const editLast = () => {
  const mine = [...(win.value?.items ?? [])]
    .reverse()
    .find((m) => m.sender_id === chat.model.me && m.text && m.seq > 0)
  if (mine) {
    editing.value = mine
  }
}

const older = async () => {
  loadingOlder.value = true
  await chat.loadOlder(props.id)
  loadingOlder.value = false
}
const newer = async () => {
  loadingNewer.value = true
  await chat.loadNewer(props.id)
  loadingNewer.value = false
}
const jump = async (target: number) => {
  if (target < (conv.value?.me.visible_from_seq ?? 1)) {
    useMessage('这条消息发送时你还没有入群，无法查看', 'info')
    return
  }
  await chat.jump(props.id, target)
  await nextTick()
  list.value?.scrollToSeq(target)
}
const latest = async () => {
  await chat.latest(props.id)
  await nextTick()
  list.value?.scrollToBottom()
}

const accept = async () => {
  requestBusy.value = 'accept'
  notify(await act.accept(props.id))
  requestBusy.value = null
}
const declineRequest = async () => {
  requestBusy.value = 'delete'
  const r = notify(await act.clearHistory(props.id, true))
  requestBusy.value = null
  if (r?.ok) {
    await navigateTo('/messages')
  }
}

const openProfile = (uid: string) => navigateTo(`/user/${uid}`)
const onTitleClick = () => {
  if (isGroup.value) {
    showInfo('profile')
  } else if (peer.value && !peer.value.deleted) {
    void openProfile(peer.value.id)
  }
}

const blocked = computed(() =>
  peer.value?.deleted ? '对方已注销，无法再发送消息' : may.blocked
)
const sendTyping = () => {
  if (!isGroup.value || conv.value?.group?.features.typing) {
    act.sendTyping(props.id)
  }
}
</script>

<template>
  <div v-if="conv" class="flex h-full min-h-0 flex-col">
    <KunChatHeader
      :user="peer"
      :kind="conv.kind"
      :title="conv.title ?? undefined"
      :avatar="conv.photo_url"
      :subtitle="isGroup ? `${conv.member_count} 名成员` : undefined"
      :typing="typing"
      :users="chat.users"
      @back="navigateTo('/messages')"
      @title-click="onTitleClick"
    >
      <template #actions>
        <ChatDialogMenu
          v-if="!isGroup || conv.me.accepted"
          :conversation="conv"
          @info="showInfo('profile')"
        />
      </template>
    </KunChatHeader>

    <button
      v-if="joinRequests"
      type="button"
      class="bg-primary/10 text-primary-700 hover:bg-primary/20 flex w-full items-center justify-center gap-2 px-3 py-2 text-sm transition-colors"
      @click="showInfo('requests')"
    >
      <KunIcon name="lucide:user-plus" class="size-4" />
      {{ joinRequests }} 人申请加入群聊
    </button>

    <KunChatPinnedBar
      v-if="pinned.length"
      :messages="pinned"
      :unpinnable="conv.me.accepted && may.pin"
      @jump="(seq: number) => list?.scrollToSeq(seq) || jump(seq)"
      @unpin="(seq: number) => act.pin(conv!.id, seq, false).then(notify)"
    />

    <KunChatRequestBar
      v-if="incomingRequest"
      :user="peer"
      :actions="['accept', 'delete']"
      :loading="requestBusy"
      @accept="accept"
      @delete="declineRequest"
    />

    <ChatGroupInvitation
      v-if="isGroup && !conv.me.accepted"
      :conversation="conv"
    />
    <KunChatMessageList
      v-else-if="win && openedReadSeq !== null"
      ref="list"
      :key="conv.id"
      class="bg-default-100 min-h-0 flex-1"
      :messages="win.items"
      :users="chat.users"
      :current-user-id="chat.model.me"
      :kind="conv.kind"
      :last-read-seq="openedReadSeq"
      :peer-read-seq="conv.peer_read_seq"
      :reaction-options="chat.reactions"
      :actions="actions"
      :has-older="win.hasOlder"
      :has-newer="win.hasNewer"
      :loading-older="loadingOlder"
      :loading-newer="loadingNewer"
      @action="onAction"
      @react="
        (m: ChatMessage, r: string | null) => act.react(m, r).then(notify)
      "
      @retry="(m: ChatMessage) => act.retry(m)?.then(notify)"
      @read="(seq: number) => act.read(conv!.id, seq)"
      @load-older="older"
      @load-newer="newer"
      @jump="jump"
      @latest="latest"
      @user-click="openProfile"
    >
      <template #footer>
        <KunChatTyping
          v-if="typing.length"
          :events="typing"
          :users="chat.users"
          :kind="conv.kind"
        />
      </template>
    </KunChatMessageList>
    <div v-else class="bg-default-100 flex flex-1 items-center justify-center">
      <KunLoading />
    </div>

    <div
      v-if="mentions || may.waitSeconds"
      class="bg-content1 border-default-200 flex items-center justify-between gap-2 border-t px-3 py-1.5 text-sm"
    >
      <span class="text-default-500">
        {{ may.waitSeconds ? `慢速模式：${may.waitSeconds} 秒后可以发言` : '' }}
      </span>
      <KunButton
        v-if="mentions"
        size="sm"
        variant="flat"
        color="primary"
        @click="jumpToMention"
      >
        <KunIcon name="lucide:at-sign" class="size-4" />
        {{ mentions }} 条提到你
      </KunButton>
    </div>

    <KunChatComposer
      v-if="!isGroup || conv.me.accepted"
      ref="composer"
      v-model="draft"
      v-model:reply-to="replyTo"
      v-model:quote="quote"
      v-model:editing="editing"
      :users="chat.users"
      :attachments="attachments"
      accept="image/*"
      :disabled="!!blocked"
      :disabled-text="blocked"
      @send="send"
      @edit="edit"
      @edit-last="editLast"
      @attach="attach"
      @remove-attachment="removeAttachment"
      @retry-attachment="retryAttachment"
      @typing="sendTyping"
    >
      <template #prefix>
        <ChatEmojiPicker
          @emoji="(text: string) => composer?.insertText(text)"
          @sticker="sendSticker"
        />
      </template>
    </KunChatComposer>

    <ChatDeleteModal
      :message="deleting"
      :conversation-id="conv.id"
      @close="deleting = null"
    />
    <template v-if="isGroup">
      <ChatGroupInfoModal
        v-model="infoOpen"
        v-model:tab="infoTab"
        :conversation="conv"
      />
      <ChatGroupReadersModal :message="readersOf" @close="readersOf = null" />
    </template>
    <ChatReportModal :message="reporting" @close="reporting = null" />
  </div>
  <div v-else class="flex h-full items-center justify-center">
    <KunLoading />
  </div>
</template>
