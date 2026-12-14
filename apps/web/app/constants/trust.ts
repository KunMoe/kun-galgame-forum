import type {
  ReviewItemPatch,
  ReviewItemSummary
} from '#shared/utils/api/schemas'
import { nextmoe } from '~/config/nextmoe'

type ChipColor = 'warning' | 'primary' | 'danger' | 'default'

export type ReviewState = ReviewItemSummary['state']
export type DispositionAction = NonNullable<ReviewItemPatch['action']>

export const TRUST_REVIEW_STATE: Record<
  ReviewState,
  { label: string; color: ChipColor }
> = {
  pending: { label: '待处理', color: 'warning' },
  claimed: { label: '处理中', color: 'primary' },
  actioned: { label: '已处置', color: 'danger' },
  dismissed: { label: '已驳回', color: 'default' }
}

export const TRUST_REVIEW_ORIGIN: Record<string, string> = {
  reports: '用户举报',
  ai_text: 'AI 文本',
  ai_image: 'AI 图片',
  community_forward: '社区转入',
  mislabel: '分级纠错',
  manual: '人工新建',
  ai_sample: 'AI 抽样校准'
}

// What each action does is decided by the enforcement callback
// (apps/api/internal/trust/enforce): only hide and remove touch content, and
// only for the kinds registered in internal/app/app.go plus community posts.
const AUTO_KINDS = '话题、回复、话题评论、游戏评论和社区评论'

export const TRUST_ACTIONS: {
  value: DispositionAction
  label: string
  hint: string
}[] = [
  {
    value: 'hide',
    label: '隐藏内容',
    hint: `对${AUTO_KINDS}自动生效，其他用户将看不到它。其余类型（如 Galgame、资源、用户资料）只做记录，需要到对应页面手动处理。`
  },
  {
    value: 'remove',
    label: '删除内容',
    hint: `对${AUTO_KINDS}自动生效，其中话题按隐藏处理。其余类型只做记录，需要到对应页面手动处理。`
  },
  {
    value: 'warn_user',
    label: '警告作者（仅记录）',
    hint: '目前只记录在审核单里，不会给作者发送任何通知。'
  },
  {
    value: 'restrict',
    label: '限制用户（仅记录）',
    hint: `目前只记录在审核单里，不会自动限制该用户。需要封禁账号请前往${nextmoe.admin}。`
  },
  {
    value: 'escalate_idp',
    label: '转交账号中心处理（仅记录）',
    hint: `表示问题出在账号本身（如广告号、恶意注册），应由账号中心在${nextmoe.admin}封禁或注销，那里的操作对所有站点同时生效。目前只做记录，不会自动通知账号中心，请另行联系平台管理员。`
  },
  {
    value: 'none',
    label: '不处置（仅记录）',
    hint: '认定举报成立，但不对内容和作者做任何操作。'
  }
]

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
  user: '用户'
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
