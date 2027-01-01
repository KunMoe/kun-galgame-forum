import type { KunChatReaction } from '@kungal/ui-vue'
import type {
  ChatConversationDetail,
  ChatDialog,
  ChatMember,
  ChatMessage,
  ChatUser
} from './chat'

export type ChatGroupVisibility = 'private' | 'public'

export interface ChatGroupPermissions {
  send: boolean
  send_media: boolean
  send_links: boolean
  react: boolean
  invite: boolean
  pin: boolean
  edit_info: boolean
  edit_tag: boolean
}

export interface ChatAdminRights {
  change_info: boolean
  delete_messages: boolean
  ban_members: boolean
  invite: boolean
  pin: boolean
  manage_tags: boolean
  add_admins: boolean
}

export interface ChatGroupInfo {
  visibility: ChatGroupVisibility
  handle: string | null
  join_requires_approval: boolean
  history_visible_to_new_members: boolean
  new_member_limits: boolean
  slow_mode_seconds: number
  permissions: ChatGroupPermissions
  features: { typing: boolean; read_by: boolean }
  suspended: boolean
  last_update_seq: number
}

export interface ChatGroupState {
  conversation_id: string
  title: string
  photo_url: string | null
  member_count: number
  last_update_seq: number
  last_seq: number
  join_request_count: number
  me: ChatDialog
}

export type ChatGroupUpdateKind =
  | 'new_message'
  | 'edit_message'
  | 'delete_messages'
  | 'message_reactions'
  | 'pinned_messages'
  | 'member'
  | 'conversation'

export interface ChatGroupUpdate {
  object: 'group_update'
  update_seq: number
  kind: ChatGroupUpdateKind
  data: Record<string, unknown>
  message: ChatMessage | null
  last_message: ChatMessage | null
  reactions?: KunChatReaction[]
  omitted: boolean
  created_at: string
}

export interface ChatGroupPush {
  type: 'group_updates'
  conversation_id: string
  updates: ChatGroupUpdate[]
  users: ChatUser[]
}

export interface ChatGroupUpdatesPage {
  object: 'group_update_list'
  updates: ChatGroupUpdate[]
  users: ChatUser[]
  last_update_seq: number
  has_more: boolean
  too_long: boolean
}

export type ChatGroupStanding = 'none' | 'requested' | 'invited' | 'member'

export interface ChatGroupPreview {
  object: 'group_preview'
  conversation_id: string
  title: string
  about: string | null
  photo_url: string | null
  member_count: number
  visibility: ChatGroupVisibility
  handle: string | null
  requires_approval: boolean
  standing: ChatGroupStanding
  suspended?: boolean
}

export interface ChatGroupPage {
  object: 'list'
  items: ChatGroupPreview[]
  next_cursor?: string
}

export interface ChatGroupJoin {
  object: 'group_join'
  conversation_id: string
  status: 'joined' | 'requested'
}

export interface ChatInviteResult {
  user_id: string
  status: 'added' | 'invited' | 'refused'
}

export interface ChatCreatedGroup extends ChatConversationDetail {
  invited: ChatInviteResult[]
}

export interface ChatGroupSettingsPatch {
  title?: string
  about?: string
  photo_image_hash?: string
  visibility?: ChatGroupVisibility
  handle?: string
  join_requires_approval?: boolean
  history_visible_to_new_members?: boolean
  new_member_limits?: boolean
  slow_mode_seconds?: number
  permissions?: Partial<ChatGroupPermissions>
}

export interface ChatMemberPatch {
  role?: 'admin' | 'member'
  admin_rights?: ChatAdminRights
  tag?: string
}

interface ListOf<T> {
  object: 'list'
  items: T[]
  users: ChatUser[]
  next_cursor?: string
}

export type ChatMemberPage = ListOf<ChatMember>

export interface ChatInviteLink {
  object: 'invite_link'
  id: string
  code: string
  creator_id: string
  title: string | null
  requires_approval: boolean
  usage_limit: number | null
  usage_count: number
  expires_at: string | null
  created_at: string
}
export type ChatInviteLinkList = ListOf<ChatInviteLink>

export type ChatJoinRequestList = ListOf<{
  user_id: string
  invite_link_id: string | null
  created_at: string
}>

export type ChatBanList = ListOf<{
  user_id: string
  banned_by_id: string
  reason: string | null
  expires_at: string | null
  created_at: string
}>

export type ChatAdminActionKind =
  | 'member_removed'
  | 'member_banned'
  | 'member_unbanned'
  | 'member_restricted'
  | 'role_changed'
  | 'rights_changed'
  | 'tag_changed'
  | 'group_suspended'
  | 'group_reinstated'
  | 'owner_changed'
  | 'messages_deleted'
  | 'message_pinned'
  | 'message_unpinned'
  | 'group_changed'
  | 'invite_link_created'
  | 'invite_link_revoked'
  | 'join_approved'
  | 'join_declined'

export interface ChatSettingChange {
  field: string
  from: unknown
  to: unknown
}

export type ChatAdminLog = ListOf<{
  id: string
  actor_id: string
  action: ChatAdminActionKind
  target_user_id: string | null
  data: Record<string, unknown>
  created_at: string
}>
