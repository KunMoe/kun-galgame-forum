<script setup lang="ts">
import {
  formatKunChatMarkdown,
  parseKunChatMarkdown,
  type KunChatFormattedText,
  type KunChatMessageAction,
  type KunChatReactionClickDetail,
  type KunChatReplyQuote
} from '@kungal/ui-vue'
import type {
  ChatForwardOrigin,
  ChatMessage,
  ChatPollDraft,
  ChatUser
} from '#shared/types/chat'
import type { ApiResult } from '#shared/utils/api/problem'
import { chatProblemMessage } from '#shared/utils/api/chat'
import {
  KUN_CHAT_PICKED_ACTIONS,
  KUN_CHAT_QUICK_REACTIONS
} from '~/constants/chatGroup'
import { isChatAdmin } from '~/utils/chatGroupModel'
import type { ChatGroupInfoTab } from '~/components/chat/group/InfoModal.vue'

const props = defineProps<{ id: string; at?: number | null }>()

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
const admin = computed(
  () => !!conv.value?.me.staff || isChatAdmin(conv.value?.me.role ?? 'member')
)
const may = useChatGroupRights(conv)
const {
  items: mentionItems,
  loading: mentionLoading,
  search: searchMembers
} = useChatMentionSearch(() => props.id)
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
const deleting = ref<ChatMessage[]>([])
const missing = ref(false)
const selecting = ref(false)
const selected = ref<number[]>([])
const recent = useChatRecentReactions()
const sendMenu = ref<{ x: number; y: number } | null>(null)
const searchOpen = ref(false)
const pollOpen = ref(false)
const scheduleOpen = ref(false)
const scheduledOpen = ref(false)
const ttlOpen = ref(false)
const votersOf = ref<{ message: ChatMessage; option: number } | null>(null)
const repliesTo = ref<ChatMessage | null>(null)
const forwarding = ref<number[] | null>(null)
const reactorsOf = ref<{ message: ChatMessage; reaction?: string } | null>(null)
const seen = ref<{
  id: string
  count: number
  users: ChatUser[]
  loading: boolean
} | null>(null)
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

const enter = async (id: string) => {
  await chat.open(id)
  const c = chat.model.conversations[id]
  missing.value = !c && props.id === id
  openedReadSeq.value = c?.me.last_read_seq ?? 0
  draft.value = c?.me.draft
    ? formatKunChatMarkdown(c.me.draft.text, c.me.draft.entities)
    : ''
  savedDraft = draft.value
  // The list only reports messages it has not shown before, so a mark made by
  // hand on a conversation read to its end was never taken off.
  if (c?.me.marked_unread && props.id === id) {
    void act.read(id, Math.max(1, c.me.last_read_seq))
  }
  if (c && props.at && props.id === id) {
    await nextTick()
    await show(props.at)
  }
}

watch(
  () => props.id,
  async (id, previous) => {
    if (previous) {
      void persistDraft(previous)
      void chat.reads.flush(previous)
    }
    openedReadSeq.value = null
    missing.value = false
    selecting.value = false
    selected.value = []
    replyTo.value = null
    quote.value = null
    editing.value = null
    attachments.value = []
    await enter(id)
  },
  { immediate: true }
)
// Joining from the group's own address changes no route, so nothing else
// would open it.
watch(
  () => missing.value && !!conv.value,
  (joined) => {
    if (joined) {
      missing.value = false
      openedReadSeq.value = null
      void enter(props.id)
    }
  }
)
onBeforeUnmount(() => {
  void persistDraft(props.id)
  void chat.reads.flush(props.id)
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
  const out: KunChatMessageAction[] = may.write ? ['reply', 'quote'] : []
  if (m.reply_count) {
    out.push({ key: 'replies', count: m.reply_count })
  }
  if (own && m.text && !m.poll && may.write && age < EDIT_WINDOW) {
    out.push('edit')
  }
  if (conv.value?.me.accepted && may.pin) {
    out.push(m.pinned_at ? 'unpin' : 'pin')
  }
  if (m.text) {
    out.push('copy')
  }
  if (isGroup.value) {
    out.push('copy-link')
  }
  if (m.poll && !m.poll.closed && (own || may.deleteFor(false))) {
    out.push({ key: 'close-poll', label: '结束投票', icon: 'lucide:lock' })
  }
  if (conv.value?.me.member !== false && !m.poll) {
    out.push('forward')
  }
  if (m.reactions.length) {
    out.push({ key: 'reactors', label: '谁回应了', icon: 'lucide:smile' })
  }
  if (may.deleteFor(own)) {
    out.push('delete')
  }
  out.push('select')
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
        deleting.value = [m]
      }
      break
    case 'replies':
      repliesTo.value = m
      searchOpen.value = true
      break
    case 'copy-link':
      await navigator.clipboard.writeText(chatMessageUrl(props.id, m.seq))
      useMessage('已复制消息链接', 'success')
      break
    case 'forward':
      forwarding.value = [m.seq]
      break
    case 'close-poll':
      await act.closePoll(m.id)
      break
    case 'reactors':
      reactorsOf.value = { message: m }
      break
    case 'select':
      selecting.value = true
      selected.value = [m.seq]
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

const show = async (seq: number) => {
  if (!list.value?.scrollToSeq(seq)) {
    await jump(seq)
  }
}

watch(
  () => props.at,
  (at, before) => {
    if (at && at !== before && win.value) {
      void show(at)
    }
  }
)

const picked = computed(() => {
  const want = new Set(selected.value)
  return (win.value?.items ?? []).filter((m) => m.seq > 0 && want.has(m.seq))
})
const endSelecting = () => {
  selecting.value = false
  selected.value = []
}
const mayDeletePicked = computed(
  () =>
    picked.value.length > 0 &&
    picked.value.every((m) => may.deleteFor(m.sender_id === chat.model.me))
)
const copyPicked = async () => {
  await navigator.clipboard.writeText(
    picked.value
      .filter((m) => m.text)
      .map((m) => `${chat.model.users[m.sender_id]?.name ?? ''}：${m.text}`)
      .join('\n')
  )
  useMessage('已复制', 'success')
  endSelecting()
}

const pickedActions = computed(() =>
  [
    { key: 'copy', disabled: !picked.value.some((m) => m.text) },
    ...(conv.value?.me.member === false
      ? []
      : [
          {
            key: 'forward',
            disabled: !picked.value.length || picked.value.some((m) => m.poll)
          }
        ]),
    { key: 'delete', disabled: !mayDeletePicked.value }
  ].map((a) => ({ ...KUN_CHAT_PICKED_ACTIONS[a.key]!, ...a }))
)
const onPicked = (key: string) => {
  if (key === 'copy') {
    void copyPicked()
  } else if (key === 'forward') {
    forwarding.value = [...selected.value]
  } else if (key === 'delete') {
    deleting.value = picked.value
  }
}

const showReactors = (message: ChatMessage, d: KunChatReactionClickDetail) => {
  reactorsOf.value = { message, reaction: d.reaction.reaction }
}

const openOrigin = (from: ChatForwardOrigin) =>
  from.conversation_id && from.seq
    ? navigateTo(`/messages/${from.conversation_id}?seq=${from.seq}`)
    : from.user_id
      ? openProfile(from.user_id)
      : undefined

// Who read the message whose menu is open. Asked for the caller's own
// messages in a group small enough to keep it.
const loadSeen = async (m: ChatMessage) => {
  const fresh = Date.now() - Date.parse(m.created_at) < READ_BY_WINDOW
  if (
    m.sender_id !== chat.model.me ||
    m.seq <= 0 ||
    !fresh ||
    !conv.value?.group?.features.read_by
  ) {
    seen.value = null
    return
  }
  seen.value = { id: m.id, count: 0, users: [], loading: true }
  const r = await groupAct.readBy(m.id)
  if (seen.value?.id === m.id) {
    seen.value = r
      ? { id: m.id, count: r.items.length, users: r.users, loading: false }
      : null
  }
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

const saved = computed(
  () => !!conv.value?.peer_id && conv.value.peer_id === chat.model.me
)

const sendPoll = async (question: string, poll: ChatPollDraft) => {
  notify(await act.send(props.id, { text: question, entities: [] }, { poll }))
}

const extras = computed(() => [
  ...(saved.value
    ? []
    : [{ key: 'poll', label: '发起投票', icon: 'lucide:list-checks' }]),
  { key: 'silent', label: '静音发送', icon: 'lucide:bell-off' },
  { key: 'schedule', label: '定时发送', icon: 'lucide:calendar-clock' }
])
const onExtra = async (key: string) => {
  if (key === 'poll') {
    pollOpen.value = true
    return
  }
  if (!draft.value.trim()) {
    useMessage('先写好要发的文字', 'info')
    return
  }
  if (key === 'schedule') {
    scheduleOpen.value = true
    return
  }
  const body = parseKunChatMarkdown(draft.value)
  draft.value = ''
  await send(body, true)
}

const scheduleAt = async (sendAt: string) => {
  const body = parseKunChatMarkdown(draft.value)
  const r = await act.schedule(props.id, {
    text: body.text,
    entities: body.entities,
    send_at: sendAt,
    ...(replyTo.value ? { reply_to_seq: replyTo.value.seq } : {})
  })
  if (r) {
    draft.value = ''
    replyTo.value = null
    quote.value = null
    useMessage(
      `会在 ${formatDate(r.send_at, { isPrecise: true })} 发送`,
      'success'
    )
  }
}

const send = async (body: KunChatFormattedText, silent = false) => {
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
      notify(await act.send(id, body, { replyTo: reply, quote: q, silent }))
    }
    return
  }
  for (const [i, photo] of photos.entries()) {
    const last = i === photos.length - 1
    notify(
      await act.send(id, last ? body : { text: '', entities: [] }, {
        replyTo: i === 0 ? reply : null,
        quote: i === 0 ? q : null,
        media: { type: 'photo', ...photo },
        silent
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
      :title="saved ? '收藏夹' : (conv.title ?? undefined)"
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
          @scheduled="scheduledOpen = true"
          @ttl="ttlOpen = true"
          @search="
            () => {
              repliesTo = null
              searchOpen = true
            }
          "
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
      :mention-count="mentions"
      :quick-reactions="KUN_CHAT_QUICK_REACTIONS"
      :recent-reactions="recent.keys.value"
      :selecting="selecting"
      v-model:selected="selected"
      :seen="seen"
      @menu-open="loadSeen"
      @menu-close="seen = null"
      @seen-click="(m: ChatMessage) => (readersOf = m)"
      @reaction-click="showReactors"
      @forward-click="openOrigin"
      @vote="(m: ChatMessage, options: number[]) => act.vote(m.id, options)"
      @poll-voters="
        (m: ChatMessage, option: number) => (votersOf = { message: m, option })
      "
      @jump-mention="jumpToMention"
      @action="onAction"
      @react="
        (m: ChatMessage, r: string | null) => {
          recent.use(r)
          void act.react(m, r).then(notify)
        }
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

    <p
      v-if="may.waitSeconds"
      class="bg-content1 border-default-200 text-default-500 border-t px-3 py-1.5 text-sm"
    >
      慢速模式：{{ may.waitSeconds }} 秒后可以发言
    </p>

    <KunChatSelectionBar
      v-if="!isGroup || conv.me.accepted"
      :visible="selecting"
      :count="selected.length"
      :actions="pickedActions"
      @close="endSelecting"
      @action="onPicked"
    >
      <KunChatComposer
        ref="composer"
        v-model="draft"
        v-model:reply-to="replyTo"
        v-model:quote="quote"
        v-model:editing="editing"
        :users="chat.users"
        :mention-items="isGroup ? mentionItems : undefined"
        :mention-loading="mentionLoading"
        :attachments="attachments"
        accept="image/*"
        :disabled="!!blocked"
        :disabled-text="blocked"
        @send="(body: KunChatFormattedText) => send(body)"
        @edit="edit"
        @edit-last="editLast"
        @attach="attach"
        @remove-attachment="removeAttachment"
        @retry-attachment="retryAttachment"
        @typing="sendTyping"
        @mention-query="searchMembers"
        @send-menu="
          (_: Event, button: HTMLElement) => {
            const at = button.getBoundingClientRect()
            sendMenu = { x: at.right, y: at.top }
          }
        "
      >
        <template #prefix>
          <ChatEmojiPicker
            @emoji="(text: string) => composer?.insertText(text)"
            @sticker="sendSticker"
          />
          <KunDropdown
            :items="extras"
            position="top-start"
            @select="(item) => onExtra(item.key)"
          >
            <template #trigger>
              <KunButton
                :is-icon-only="true"
                variant="light"
                rounded="full"
                class="size-10 shrink-0"
                aria-label="更多发送方式"
              >
                <KunIcon name="lucide:plus" class="text-xl" />
              </KunButton>
            </template>
          </KunDropdown>
        </template>
      </KunChatComposer>
    </KunChatSelectionBar>
    <KunContextMenu
      :visible="!!sendMenu"
      :position="sendMenu ?? undefined"
      :items="extras.filter((i) => i.key !== 'poll')"
      @select="(item) => onExtra(item.key)"
      @close="sendMenu = null"
    />

    <ChatDeleteModal
      :messages="deleting"
      :conversation-id="conv.id"
      @close="deleting = []"
      @done="endSelecting"
    />
    <ChatSearchModal
      :id="conv.id"
      v-model="searchOpen"
      :replies-to="repliesTo"
      @jump="show"
    />
    <ChatPollModal v-model="pollOpen" @send="sendPoll" />
    <ChatScheduleModal v-model="scheduleOpen" @pick="scheduleAt" />
    <ChatScheduledModal :id="conv.id" v-model="scheduledOpen" />
    <ChatTtlModal
      :id="conv.id"
      v-model="ttlOpen"
      :seconds="conv.message_ttl_seconds ?? 0"
    />
    <ChatVotersModal
      :message="votersOf?.message ?? null"
      :option="votersOf?.option ?? 0"
      @close="votersOf = null"
    />
    <ChatForwardModal
      :from="conv.id"
      :seqs="forwarding"
      @close="forwarding = null"
      @done="
        () => {
          forwarding = null
          endSelecting()
        }
      "
    />
    <ChatReactorsModal
      :message="reactorsOf?.message ?? null"
      :reaction="reactorsOf?.reaction"
      @close="reactorsOf = null"
    />
    <template v-if="isGroup">
      <ChatGroupInfoModal
        v-model="infoOpen"
        v-model:tab="infoTab"
        :conversation="conv"
        @jump="show"
      />
      <ChatGroupReadersModal :message="readersOf" @close="readersOf = null" />
    </template>
    <ChatReportModal :message="reporting" @close="reporting = null" />
  </div>
  <ChatMissing v-else-if="missing" :id="id" :key="id" />
  <div v-else class="flex h-full items-center justify-center">
    <KunLoading />
  </div>
</template>
