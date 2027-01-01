import type {
  ChatAdminLog,
  ChatAdminRights,
  ChatGroupPermissions,
  ChatSettingChange
} from '#shared/types/chat'
import {
  KUN_CHAT_ADMIN_RIGHT_ITEMS,
  KUN_CHAT_OLD_LOG_FIELD,
  KUN_CHAT_PERMISSION_ITEMS,
  KUN_CHAT_SETTING_SWITCH,
  KUN_CHAT_SLOW_MODE_OPTIONS,
  KUN_CHAT_TTL_OPTIONS
} from '~/constants/chatGroup'

type Item = ChatAdminLog['items'][number]

const ABOUT_SHOWN = 60
const PERMISSION = 'permissions.'

const quoted = (v: unknown): string => {
  const text = [...String(v ?? '')]
  return `「${text.slice(0, ABOUT_SHOWN).join('')}${text.length > ABOUT_SHOWN ? '…' : ''}」`
}

const optionLabel = (
  options: { value: number; label: string }[],
  value: unknown
): string => options.find((o) => o.value === value)?.label ?? `${value} 秒`

const settingText = ({ field, from, to }: ChatSettingChange): string => {
  if (field.startsWith(PERMISSION)) {
    const key = field.slice(PERMISSION.length) as keyof ChatGroupPermissions
    const label = KUN_CHAT_PERMISSION_ITEMS.find((i) => i.key === key)?.label
    return `${to ? '允许' : '不再允许'}普通成员${label ?? key}`
  }
  const label = KUN_CHAT_SETTING_SWITCH[field]
  if (label) {
    return `${to ? '开启' : '关闭'}了「${label}」`
  }
  switch (field) {
    case 'title':
      return from
        ? `群名从${quoted(from)}改为${quoted(to)}`
        : `群名改为${quoted(to)}`
    case 'about':
      return to ? `群简介改为${quoted(to)}` : '清空了群简介'
    case 'photo':
      if (!to) {
        return '移除了群头像'
      }
      return from ? '更换了群头像' : '设置了群头像'
    case 'visibility':
      return to === 'public' ? '从私密群改为公开群' : '从公开群改为私密群'
    case 'handle':
      if (!to) {
        return `取消了群链接 /groups/${from}`
      }
      return from
        ? `群链接从 /groups/${from} 改为 /groups/${to}`
        : `群链接设为 /groups/${to}`
    case 'slow_mode_seconds':
      return to
        ? `慢速模式设为 ${optionLabel(KUN_CHAT_SLOW_MODE_OPTIONS, to)}`
        : '关闭了慢速模式'
    case 'message_ttl_seconds':
      return to
        ? `之后的消息在 ${optionLabel(KUN_CHAT_TTL_OPTIONS, to)}自动删除`
        : '关闭了自动删除'
    default:
      return field
  }
}

const until = (what: string, at: unknown): string =>
  typeof at !== 'string' || isForever(at)
    ? `永久${what}`
    : `${what}到 ${formatDate(at, { isShowYear: true, isPrecise: true })}`

export const chatAdminActionDetails = ({ action, data }: Item): string[] => {
  switch (action) {
    case 'group_changed':
      return Array.isArray(data.changes)
        ? (data.changes as ChatSettingChange[]).map(settingText)
        : [
            ...new Set(
              ((data.fields as string[] | undefined) ?? [])
                .map((f) => KUN_CHAT_OLD_LOG_FIELD[f])
                .filter((v) => v !== undefined)
            )
          ]
    case 'role_changed':
      return [data.role === 'admin' ? '设为管理员' : '取消管理员']
    case 'rights_changed': {
      const rights = (data.admin_rights ?? {}) as Partial<ChatAdminRights>
      const held = KUN_CHAT_ADMIN_RIGHT_ITEMS.filter((i) => rights[i.key])
      return [
        held.length
          ? `现在可以：${held.map((i) => i.label).join('、')}`
          : '现在没有任何管理权限'
      ]
    }
    case 'tag_changed':
      return [data.tag ? `改为${quoted(data.tag)}` : '去掉了标签']
    case 'member_restricted':
      return [
        data.restricted_until
          ? until('禁言', data.restricted_until)
          : '解除了禁言'
      ]
    case 'member_banned':
      return [
        until('封禁', data.expires_at),
        ...(data.reason ? [`理由：${data.reason}`] : [])
      ]
    case 'messages_deleted':
      return [`共 ${(data.seqs as number[] | undefined)?.length ?? 0} 条`]
    default:
      return []
  }
}
