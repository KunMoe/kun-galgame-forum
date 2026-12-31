import type {
  KunChatEntity,
  KunChatMessage,
  KunChatReaction,
  KunChatReactionOption,
  KunChatUser
} from '@kungal/ui-vue'
import type {
  ChatAdminRights,
  ChatGroupInfo,
  ChatGroupPush,
  ChatGroupState
} from './chatGroup'

// NextMoe chat's wire shapes (/v2/chat, relayed at /api/v1/chat). Nullability
// follows infra's internal/platform/chat/dto, not docs/chat/openapi.yaml: the
// generated schema marks every list nullable (none ever is) and no object
// nullable (last_message, draft, media and the rest are).

export interface ChatForwardOrigin {
  user_id: string
  conversation_id: string | null
  seq: number | null
  sent_at: string
}

export interface ChatPoll {
  options: { id: number; text: string; votes: number }[]
  total_voters: number
  multiple: boolean
  anonymous: boolean
  closes_at: string | null
  closed: boolean
  chosen: number[]
}

export interface ChatPollDraft {
  options: string[]
  multiple: boolean
  anonymous: boolean
}

export interface ChatScheduledMessage {
  object: 'scheduled_message'
  id: string
  conversation_id: string
  text: string
  is_poll: boolean
  silent: boolean
  send_at: string
  failed_reason: string | null
  created_at: string
}

export type ChatMessage = Omit<KunChatMessage, 'forward_from'> & {
  sender_role?: 'owner' | 'admin' | 'member' | null
  sender_tag?: string | null
  reply_count?: number
  forward_from?: ChatForwardOrigin | null
  poll?: ChatPoll | null
  expires_at?: string | null
}
export type ChatUser = KunChatUser

export interface ChatDraft {
  text: string
  entities: KunChatEntity[]
  reply_to_seq: number | null
  updated_at: string
}

export type ChatRole = 'owner' | 'admin' | 'member'
export type ChatNotificationLevel = 'all' | 'mentions'

export interface ChatDialog {
  role: ChatRole
  accepted: boolean
  last_read_seq: number
  unread_count: number
  marked_unread: boolean
  cleared_through_seq: number
  visible_from_seq: number
  muted_until: string | null
  archived: boolean
  pinned_rank: number | null
  draft: ChatDraft | null
  notification_level: ChatNotificationLevel
  unread_mention_count: number
  restricted_until: string | null
  next_send_at: string | null
  tag?: string | null
  admin_rights?: ChatAdminRights | null
  // false: a site administrator looking at a group they are not in.
  member?: boolean
  staff?: boolean
}

export interface ChatConversation {
  object: 'conversation'
  id: string
  kind: 'direct' | 'group'
  title: string | null
  about: string | null
  photo_image_hash: string | null
  photo_url: string | null
  peer_id: string | null
  member_count: number
  last_seq: number
  peer_read_seq: number
  created_at: string
  me: ChatDialog
  last_message: ChatMessage | null
  group: ChatGroupInfo | null
  message_ttl_seconds?: number
  members?: ChatMember[]
  pinned_seqs?: number[]
  pinned_messages?: ChatMessage[]
}

export interface ChatMember {
  user_id: string
  role: ChatRole
  joined_at: string
  restricted_until: string | null
  tag?: string | null
  admin_rights?: ChatAdminRights | null
}

export interface ChatConversationDetail extends ChatConversation {
  members: ChatMember[]
  pinned_seqs: number[]
  pinned_messages: ChatMessage[]
  users: ChatUser[]
}

export type ChatFolder = 'inbox' | 'archive' | 'requests'

export interface ChatConversationPage {
  object: 'list'
  items: ChatConversation[]
  users: ChatUser[]
  next_cursor?: string
}

export interface ChatMessagePage {
  object: 'list'
  items: ChatMessage[]
  users: ChatUser[]
  has_more_before: boolean
  has_more_after: boolean
}

export interface ChatState {
  object: 'chat_state'
  last_update_seq: number
  unread_conversation_count: number
  unread_message_count: number
  request_count: number
  may_create_group?: boolean
  groups?: ChatGroupState[]
}

export type ChatUpdateKind =
  | 'new_message'
  | 'edit_message'
  | 'delete_messages'
  | 'read_inbox'
  | 'read_outbox'
  | 'message_reactions'
  | 'pinned_messages'
  | 'dialog'
  | 'hide_messages'
  | 'clear_history'
  | 'member'
  | 'conversation'
  | 'group_joined'
  | 'group_left'
  | 'mention'

export interface ChatUpdate {
  object: 'update'
  update_seq: number
  kind: ChatUpdateKind
  conversation_id: string
  data: Record<string, unknown>
  created_at: string
}

export interface ChatUpdatesPage {
  object: 'update_list'
  updates: ChatUpdate[]
  messages: ChatMessage[]
  conversations: ChatConversation[]
  users: ChatUser[]
  last_update_seq: number
  has_more: boolean
  too_long: boolean
}

export type ChatAllow = 'all' | 'following' | 'none'

export interface ChatSettings {
  object: 'chat_settings'
  allow_incoming: ChatAllow
  accept_requests: boolean
  allow_group_invites: ChatAllow
}

export interface ChatRealtimeToken {
  object: 'realtime_token'
  token: string
  expires_at: string
  url: string
}

export interface ChatPhoto {
  object: 'chat_image'
  type: 'photo'
  image_hash: string
  width: number
  height: number
  thumbhash?: string
  url: string
}

export type ChatReportReason =
  | 'spam'
  | 'harassment'
  | 'sexual'
  | 'violence'
  | 'illegal'
  | 'other'

export interface ChatReactionList {
  object: 'list'
  items: KunChatReactionOption[]
}

export interface ChatReactionsBody {
  object: 'message_reactions'
  message_id: string
  reactions: KunChatReaction[]
}

export interface ChatFound {
  object: 'list'
  items: ChatMessage[]
  users: ChatUser[]
  next_cursor?: string
}

export interface ChatReactorPage {
  object: 'list'
  items: { user_id: string; reaction: string; created_at: string }[]
  users: ChatUser[]
  next_cursor?: string
}

export interface ChatVoterPage {
  object: 'list'
  items: { user_id: string; created_at: string }[]
  users: ChatUser[]
  next_cursor?: string
}

export interface ChatForwarded {
  object: 'list'
  items: ChatMessage[]
  users: ChatUser[]
}

export interface ChatReadState {
  object: 'read_state'
  conversation_id: string
  last_read_seq: number
  unread_count: number
  unread_mention_count: number
}

export interface ChatDeleted {
  object: 'deleted_messages'
  seqs: number[]
  for_everyone: boolean
}

export type * from './chatGroup'

export type WithUsers<T> = T & { users?: ChatUser[] }

export type ChatPush =
  | {
      type: 'update'
      update: ChatUpdate
      message?: ChatMessage
      reactions?: KunChatReaction[]
    }
  | { type: 'typing'; conversation_id: string; user_id: string }
  | ChatGroupPush
  | ({ type: 'group_read' } & Omit<ChatReadState, 'object'>)
  | { type: 'group_join_requests'; conversation_id: string; count: number }
  | {
      type: 'group_peer_read'
      conversation_id: string
      user_id: string
      max_seq: number
    }
