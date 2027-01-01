import type {
  ChatConversationDetail,
  ChatDialog,
  ChatGroupInfo,
  ChatGroupState,
  ChatGroupUpdate,
  ChatMessage
} from '#shared/types/chat'

export const ME = '2'
export const GROUP = '40'

const AT = '2026-12-25T08:00:00Z'

export const dialog = (patch: Partial<ChatDialog> = {}): ChatDialog => ({
  role: 'member',
  accepted: true,
  last_read_seq: 10,
  unread_count: 0,
  marked_unread: false,
  cleared_through_seq: 0,
  visible_from_seq: 1,
  muted_until: null,
  archived: false,
  pinned_rank: null,
  draft: null,
  notification_level: 'all',
  unread_mention_count: 0,
  restricted_until: null,
  next_send_at: null,
  ...patch
})

export const info = (patch: Partial<ChatGroupInfo> = {}): ChatGroupInfo => ({
  visibility: 'private',
  handle: null,
  join_requires_approval: false,
  history_visible_to_new_members: true,
  new_member_limits: true,
  slow_mode_seconds: 0,
  permissions: {
    send: true,
    send_media: true,
    send_links: true,
    react: true,
    invite: true,
    pin: false,
    edit_info: false,
    edit_tag: true
  },
  features: { typing: true, read_by: true },
  suspended: false,
  last_update_seq: 100,
  ...patch
})

export const groupState = (
  patch: Partial<ChatGroupState> = {}
): ChatGroupState => ({
  conversation_id: GROUP,
  title: '大汤锅',
  photo_url: null,
  member_count: 3,
  last_update_seq: 100,
  last_seq: 10,
  join_request_count: 0,
  me: dialog(),
  ...patch
})

export const message = (
  seq: number,
  patch: Partial<ChatMessage> = {}
): ChatMessage => ({
  id: `m${seq}`,
  conversation_id: GROUP,
  seq,
  sender_id: '3',
  kind: 'message',
  text: `text ${seq}`,
  entities: [],
  media: null,
  media_group_id: null,
  reply_to: null,
  reply_quote: null,
  service_action: null,
  context: null,
  reactions: [],
  client_message_id: null,
  silent: false,
  pinned_at: null,
  edited_at: null,
  created_at: AT,
  ...patch
})

export const detail = (
  patch: Partial<ChatConversationDetail> = {}
): ChatConversationDetail => ({
  object: 'conversation',
  id: GROUP,
  kind: 'group',
  title: '大汤锅',
  about: null,
  photo_image_hash: null,
  photo_url: null,
  peer_id: null,
  member_count: 3,
  last_seq: 10,
  peer_read_seq: 0,
  created_at: AT,
  me: dialog(),
  last_message: message(10),
  group: info(),
  members: [
    { user_id: '9', role: 'owner', joined_at: AT, restricted_until: null }
  ],
  pinned_seqs: [],
  pinned_messages: [],
  users: [],
  ...patch
})

export const update = (
  updateSeq: number,
  kind: ChatGroupUpdate['kind'],
  data: Record<string, unknown>,
  patch: Partial<ChatGroupUpdate> = {}
): ChatGroupUpdate => ({
  object: 'group_update',
  update_seq: updateSeq,
  kind,
  data,
  message: null,
  last_message: null,
  omitted: false,
  created_at: AT,
  ...patch
})

export const sent = (
  updateSeq: number,
  seq: number,
  patch: Partial<ChatMessage> = {}
) => update(updateSeq, 'new_message', { seq }, { message: message(seq, patch) })
