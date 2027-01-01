import type {
  ChatAdminActionKind,
  ChatAdminRights,
  ChatGroupPermissions,
  ChatRole
} from '#shared/types/chat'

export const KUN_CHAT_GROUP_TITLE_LIMIT = 128
export const KUN_CHAT_GROUP_ABOUT_LIMIT = 255
export const KUN_CHAT_INVITE_BATCH = 100
export const KUN_CHAT_HANDLE_LIMIT = 32

export const KUN_CHAT_ROLE_LABEL: Record<ChatRole, string> = {
  owner: '群主',
  admin: '管理员',
  member: '成员'
}

export const KUN_CHAT_PERMISSION_ITEMS: {
  key: keyof ChatGroupPermissions
  label: string
}[] = [
  { key: 'send', label: '发送消息' },
  { key: 'send_media', label: '发送图片' },
  { key: 'send_links', label: '发送链接' },
  { key: 'react', label: '表情回应' },
  { key: 'invite', label: '邀请新成员' },
  { key: 'pin', label: '置顶消息' },
  { key: 'edit_info', label: '修改群名、简介和头像' },
  { key: 'edit_tag', label: '设置自己的标签' }
]

export const KUN_CHAT_TAG_LIMIT = 16

export const KUN_CHAT_ADMIN_RIGHT_ITEMS: {
  key: keyof ChatAdminRights
  label: string
}[] = [
  { key: 'change_info', label: '修改群资料和设置' },
  { key: 'delete_messages', label: '删除成员的消息' },
  { key: 'ban_members', label: '禁言、移出和封禁成员' },
  { key: 'invite', label: '管理邀请链接和入群申请' },
  { key: 'pin', label: '置顶消息' },
  { key: 'manage_tags', label: '设置成员的标签' },
  { key: 'add_admins', label: '添加新的管理员' }
]

export const KUN_CHAT_DEFAULT_RIGHTS: ChatAdminRights = {
  change_info: true,
  delete_messages: true,
  ban_members: true,
  invite: true,
  pin: true,
  manage_tags: true,
  add_admins: false
}

export const KUN_CHAT_SLOW_MODE_OPTIONS = [
  { value: 0, label: '关闭' },
  { value: 5, label: '5 秒' },
  { value: 10, label: '10 秒' },
  { value: 30, label: '30 秒' },
  { value: 60, label: '1 分钟' },
  { value: 300, label: '5 分钟' },
  { value: 900, label: '15 分钟' },
  { value: 3600, label: '1 小时' }
]

const HOUR = 3600 * 1000

export const KUN_CHAT_DURATION_OPTIONS = [
  { value: HOUR, label: '1 小时' },
  { value: 24 * HOUR, label: '1 天' },
  { value: 7 * 24 * HOUR, label: '7 天' },
  { value: 30 * 24 * HOUR, label: '30 天' },
  { value: 0, label: '永久' }
]

export const KUN_CHAT_ADMIN_ACTION_LABEL: Record<ChatAdminActionKind, string> =
  {
    member_removed: '移出了成员',
    member_banned: '封禁了',
    member_unbanned: '解除了封禁',
    member_restricted: '调整了禁言',
    role_changed: '调整了角色',
    rights_changed: '调整了管理员权限',
    tag_changed: '修改了标签',
    group_suspended: '停用了群聊',
    group_reinstated: '恢复了群聊',
    owner_changed: '转让了群主',
    messages_deleted: '删除了消息',
    message_pinned: '置顶了消息',
    message_unpinned: '取消了置顶',
    group_changed: '修改了群设置',
    invite_link_created: '创建了邀请链接',
    invite_link_revoked: '撤销了邀请链接',
    join_approved: '通过了入群申请',
    join_declined: '拒绝了入群申请'
  }

export const KUN_CHAT_SETTING_SWITCH: Record<string, string> = {
  join_requires_approval: '加入需要管理员审核',
  history_visible_to_new_members: '新成员可以看到以前的消息',
  new_member_limits: '新成员入群 10 分钟内不能发图片和链接'
}

// Entries from before chat 1.5.0 name only what kind of setting changed.
export const KUN_CHAT_OLD_LOG_FIELD: Record<string, string> = {
  title: '修改了群名',
  about: '修改了群简介',
  photo_image_hash: '修改了群头像',
  message_ttl_seconds: '修改了自动删除',
  group: '修改了加入方式、成员权限或发言限制（这条旧记录没有保存具体内容）'
}

// The owner's own Telegram row.
export const KUN_CHAT_QUICK_REACTIONS = [
  'heart',
  'love',
  'sob',
  'like',
  'dislike',
  'fire',
  'clap'
]

export const KUN_CHAT_REACTION_CATEGORY: Record<string, string> = {
  smileys: '笑脸',
  people: '人物',
  nature: '动物和自然',
  food: '食物',
  activity: '活动',
  travel: '出行',
  objects: '物品',
  symbols: '符号',
  flags: '旗帜'
}

export const KUN_CHAT_PICKED_ACTIONS: Record<
  string,
  { label: string; icon: string; color?: 'danger' }
> = {
  copy: { label: '复制', icon: 'lucide:copy' },
  forward: { label: '转发', icon: 'lucide:forward' },
  delete: { label: '删除', icon: 'lucide:trash-2', color: 'danger' }
}

export const KUN_CHAT_POLL_QUESTION_LIMIT = 300
export const KUN_CHAT_POLL_OPTION_LIMIT = 100
export const KUN_CHAT_POLL_OPTIONS = 12

export const KUN_CHAT_TTL_OPTIONS = [
  { value: 0, label: '关闭' },
  { value: 86400, label: '1 天后' },
  { value: 604800, label: '7 天后' },
  { value: 2592000, label: '30 天后' }
]

export const KUN_CHAT_SCHEDULE_FAILURE: Record<string, string> = {
  not_in_conversation: '你已不在这个对话里',
  blocked: '你们之间有拉黑关系',
  restricted: '你在这个群里被禁言了',
  group_suspended: '这个群已被停用',
  not_permitted: '你没有权限发送这条消息',
  invalid: '消息内容已不能发送'
}

export const KUN_CHAT_DEPARTURE_TEXT: Record<string, string> = {
  removed: '你已被移出群聊',
  banned: '你已被群聊封禁',
  dissolved: '群聊已被解散',
  unavailable: '你已不在群聊中'
}
