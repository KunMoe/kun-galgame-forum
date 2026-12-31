import type {
  ReviewItemPatch,
  ReviewItemSummary,
  ReviewPreview,
  ReviewThreadPost
} from '#shared/utils/api/schemas'
import { nextmoe } from '~/config/nextmoe'

type ChipColor = 'warning' | 'primary' | 'danger' | 'default' | 'success'

export type ReviewState = ReviewItemSummary['state']
export type DispositionAction = NonNullable<ReviewItemPatch['action']>

export const TRUST_REVIEW_STATE: Record<
  ReviewState,
  { label: string; color: ChipColor }
> = {
  pending: { label: '待处理', color: 'warning' },
  claimed: { label: '处理中', color: 'primary' },
  actioned: { label: '已判违规', color: 'danger' },
  dismissed: { label: '不违规', color: 'default' }
}

export const TRUST_REVIEW_TABS = [
  { value: 'pending', textValue: '待处理' },
  { value: 'claimed', textValue: '处理中' },
  { value: 'actioned', textValue: '已判违规' },
  { value: 'dismissed', textValue: '不违规' },
  { value: 'all', textValue: '全部' }
] as const

export type ReviewTab = (typeof TRUST_REVIEW_TABS)[number]['value']

export const TRUST_REVIEW_ORIGIN: Record<
  string,
  { label: string; icon: string }
> = {
  reports: { label: '用户举报', icon: 'lucide:flag' },
  ai_text: { label: 'AI 发现文字有问题', icon: 'lucide:bot' },
  ai_image: { label: 'AI 发现图片有问题', icon: 'lucide:image' },
  community_forward: { label: '评论服务转来', icon: 'lucide:messages-square' },
  mislabel: { label: '内容分级标错', icon: 'lucide:tag' },
  manual: { label: '管理员手动提交', icon: 'lucide:user-pen' },
  ai_sample: { label: 'AI 随机抽查', icon: 'lucide:dices' }
}

export const trustOrigin = (origin: string) =>
  TRUST_REVIEW_ORIGIN[origin] ?? {
    label: '其他来源',
    icon: 'lucide:circle-help'
  }

export const TRUST_SUBJECT_KIND: Record<string, string> = {
  forum_topic: '话题',
  forum_reply: '回复',
  forum_comment: '话题评论',
  forum_topic_poll: '投票',
  forum_topic_lottery: '抽奖',
  forum_todo: '待办',
  galgame: 'Galgame',
  galgame_comment: '游戏评论',
  galgame_rating: '游戏评价',
  galgame_resource: '游戏资源',
  galgame_collection: '收藏夹',
  galgame_quiz: '游戏题目',
  galgame_quiz_answer: '题目作答',
  galgame_toolset: '工具',
  galgame_toolset_resource: '工具资源',
  community_post: '社区评论',
  user: '用户资料'
}

export const trustKindLabel = (kind: string) =>
  TRUST_SUBJECT_KIND[kind] ?? '其他内容'

export const TRUST_SUBJECT_STATE: Record<
  ReviewPreview['state'],
  { label: string; color: ChipColor }
> = {
  visible: { label: '大家都能看到', color: 'success' },
  hidden: { label: '已隐藏', color: 'warning' },
  deleted: { label: '已删除（原文仍保留）', color: 'default' },
  gone: { label: '已不存在', color: 'default' }
}

export const trustThreadLabel = (post: ReviewThreadPost) => {
  switch (post.thread_role) {
    case 'topic':
      return '所在话题'
    case 'reply':
      return post.post_floor ? `它所在的 ${post.post_floor} 楼` : '它所在的回复'
    default:
      return '它回复的评论'
  }
}

// What each action does is decided by the enforcement callback
// (apps/api/internal/platform/trust/enforce): only hide and remove touch content, and
// only for the kinds registered in internal/app/moderation.go plus community posts.
const AUTO_KINDS = new Set([
  'forum_topic',
  'forum_reply',
  'forum_comment',
  'galgame_comment',
  'community_post'
])

export type ActionEffect = 'auto' | 'manual' | 'record'

export const TRUST_ACTION_EFFECT: Record<
  ActionEffect,
  { label: string; color: ChipColor }
> = {
  auto: { label: '立即生效', color: 'success' },
  manual: { label: '需要你手动处理', color: 'warning' },
  record: { label: '只留记录', color: 'default' }
}

export interface TrustAction {
  value: DispositionAction
  label: string
  icon: string
  effect: ActionEffect
  hint: string
}

export const trustActionsFor = (kind: string): TrustAction[] => {
  const auto = AUTO_KINDS.has(kind)
  const manualHint =
    '论坛不能自动处理这类内容，这里只会留下记录。请打开内容页面，亲自隐藏或删除它。'
  return [
    {
      value: 'hide',
      label: '隐藏内容',
      icon: 'lucide:eye-off',
      effect: auto ? 'auto' : 'manual',
      hint: auto ? '其他人立刻看不到它了，作者本人还能看到。' : manualHint
    },
    {
      value: 'remove',
      label: '删除内容',
      icon: 'lucide:trash-2',
      effect: auto ? 'auto' : 'manual',
      hint: !auto
        ? manualHint
        : kind === 'forum_topic'
          ? '话题不会被真正删除，而是隐藏起来。需要彻底删除的话，请到「被隐藏的话题」里操作。'
          : '内容立刻被删除，其他人和作者都看不到了。'
    },
    {
      value: 'warn_user',
      label: '警告作者',
      icon: 'lucide:message-square-warning',
      effect: 'record',
      hint: '只在这条审核记录里记一笔，作者不会收到任何通知。'
    },
    {
      value: 'restrict',
      label: '限制作者',
      icon: 'lucide:user-minus',
      effect: 'record',
      hint: `只在这条审核记录里记一笔，不会真的限制这个账号。要禁言或封号，请到 ${nextmoe.admin} 操作。`
    },
    {
      value: 'escalate_idp',
      label: '这是坏账号，需要封号',
      icon: 'lucide:user-x',
      effect: 'record',
      hint: `适合广告号、批量注册的小号这类「账号本身有问题」的情况。论坛没有封号功能，这里只留记录，也不会通知任何人；请你亲自到 ${nextmoe.admin} 封禁或注销这个账号，封禁会对所有 NextMoe 站点同时生效。`
    },
    {
      value: 'none',
      label: '违规，但不处理',
      icon: 'lucide:circle-check',
      effect: 'record',
      hint: '确认举报属实，但这次对内容和作者都不做任何处理，只留记录。'
    }
  ]
}

export const trustSubjectHref = (
  kind: string,
  id: string
): string | undefined => {
  switch (kind) {
    case 'forum_topic':
      return `/topic/${id}`
    case 'galgame':
      return `/galgame/${id}`
    case 'user':
      return `/user/${id}`
    default:
      return undefined
  }
}
