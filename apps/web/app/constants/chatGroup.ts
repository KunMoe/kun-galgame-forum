import type {
  ChatAdminActionKind,
  ChatAdminRights,
  ChatGroupPermissions,
  ChatRole
} from '#shared/types/chat'

export const KUN_CHAT_GROUP_TITLE_LIMIT = 128
export const KUN_CHAT_GROUP_ABOUT_LIMIT = 255
export const KUN_CHAT_INVITE_BATCH = 100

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

export const KUN_CHAT_DEPARTURE_TEXT: Record<string, string> = {
  removed: '你已被移出群聊',
  banned: '你已被群聊封禁',
  dissolved: '群聊已被解散',
  unavailable: '你已不在群聊中'
}
