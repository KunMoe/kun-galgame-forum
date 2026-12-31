import type { ForumPermission } from '~/composables/useCan'

export const KUN_ADMIN_OVERVIEW_STATS_MODEL_ITEM = [
  'topic_count',
  'reply_count',
  'topic_comment_count',
  'work_count',
  'galgame_resource_count',
  'galgame_comment_count',
  'website_count',
  'website_comment_count',
  'direct_message_count'
] as const

export type StatsModelType =
  (typeof KUN_ADMIN_OVERVIEW_STATS_MODEL_ITEM)[number]

export interface ChartItem {
  label: string
  color: string
}

export const KUN_ADMIN_OVERVIEW_STATS_MODEL_MAP: Record<
  StatsModelType,
  ChartItem
> = {
  topic_count: { label: '话题', color: '#7828C8' },
  reply_count: { label: '话题回复', color: '#17C964' },
  topic_comment_count: { label: '话题评论', color: '#F31260' },
  work_count: { label: 'Galgame', color: '#FF4ECD' },
  galgame_resource_count: { label: 'Galgame 资源', color: '#F5A524' },
  galgame_comment_count: { label: 'Galgame 评论', color: '#7EE7FC' },
  website_count: { label: 'Galgame 网站', color: '#7ccf00' },
  website_comment_count: { label: 'Galgame 网站评论', color: '#ff637e' },
  direct_message_count: { label: '聊天消息', color: '#ff8904' }
} as const

export type AdminQueue = 'moderation' | 'submissions' | 'section-request'

export interface KunAdminPageAsideItem {
  name: string
  label: string
  description: string
  icon: string
  group: AdminNavGroup
  router?: string
  permissions?: ForumPermission[]
  role?: 'admin'
  to?: string
  queue?: AdminQueue
}

export const KUN_ADMIN_NAV_GROUPS = [
  { key: 'queue', label: '待处理' },
  { key: 'content', label: '内容与用户' },
  { key: 'site', label: '站点内容' },
  { key: 'record', label: '操作记录' },
  { key: 'system', label: '系统' }
] as const

export type AdminNavGroup = (typeof KUN_ADMIN_NAV_GROUPS)[number]['key']

export const KUN_ADMIN_PAGE_ASIDE_NAV_ITEM: KunAdminPageAsideItem[] = [
  {
    name: 'moderation',
    label: '举报与内容审核',
    description: '用户举报和 AI 发现的问题内容，逐条判断是否违规',
    icon: 'lucide:shield-alert',
    group: 'queue',
    router: 'moderation',
    permissions: ['trust.review'],
    queue: 'moderation'
  },
  {
    name: 'submissions',
    label: 'Galgame 投稿审核',
    description: '用户提交的新 Galgame，决定是否公开',
    icon: 'lucide:clipboard-check',
    group: 'queue',
    router: 'submissions',
    permissions: ['galgame.claim.review'],
    queue: 'submissions'
  },
  {
    name: 'section-request',
    label: '分区调整申请',
    description: '作者或 AI 认为话题放错了分区，决定是否移动',
    icon: 'lucide:arrow-right-left',
    group: 'queue',
    router: 'section-request',
    permissions: ['topic.edit_any'],
    queue: 'section-request'
  },
  {
    name: 'user',
    label: '用户管理',
    description: '查找用户，调整个人权限，或一键清除广告号发的所有内容',
    icon: 'lucide:user',
    group: 'content',
    router: 'user',
    permissions: ['user.purge_content']
  },
  {
    name: 'topic',
    label: '被隐藏的话题',
    description: '所有被隐藏的话题，可以彻底删除',
    icon: 'lucide:eye-off',
    group: 'content',
    router: 'topic',
    permissions: ['topic.view_hidden']
  },
  {
    name: 'topic-section',
    label: '话题分区',
    description: '修改分区的名称、介绍、图标、头图和排列顺序',
    icon: 'lucide:columns-3',
    group: 'content',
    router: 'topic-section',
    permissions: ['topic.manage_sections']
  },
  {
    name: 'friend-link',
    label: '友情链接',
    description: '添加、修改、删除和排序友情链接',
    icon: 'lucide:link',
    group: 'site',
    router: 'friend-link',
    permissions: [
      'friend_link.create',
      'friend_link.edit',
      'friend_link.delete'
    ]
  },
  {
    name: 'website',
    label: 'Galgame 网站资料库',
    description: 'Galgame 网站资料库的分类和标签',
    icon: 'lucide:globe',
    group: 'site',
    router: 'website',
    permissions: ['website.create', 'website.edit', 'website.delete']
  },
  {
    name: 'doc',
    label: '文档',
    description: '站内文档的新建、编辑、置顶和排序',
    icon: 'lucide:file-text',
    group: 'site',
    router: 'doc',
    permissions: ['doc.create', 'doc.edit', 'doc.delete']
  },
  {
    name: 'update',
    label: '更新日志与待办',
    description: '发布更新日志，管理网站的待办事项',
    icon: 'lucide:list-checks',
    group: 'site',
    to: '/update/todo',
    permissions: ['update_log.create', 'update_log.edit', 'update_log.delete']
  },
  {
    name: 'resource-deletions',
    label: '资源删除记录',
    description: '每一条被删除的 Galgame 资源：谁删的、为什么、删之前是什么',
    icon: 'lucide:trash-2',
    group: 'record',
    router: 'resource-deletions',
    role: 'admin'
  },
  {
    name: 'merge-folds',
    label: '作品合并记录',
    description: '两部重复的作品合并时，本站搬动了哪些数据',
    icon: 'lucide:git-merge',
    group: 'record',
    router: 'merge-folds',
    role: 'admin'
  },
  {
    name: 'overview',
    label: '数据统计',
    description: '全站内容总量和每天新增的数量',
    icon: 'lucide:chart-area',
    group: 'system',
    router: 'overview',
    permissions: ['admin.dashboard']
  },
  {
    name: 'annual-recap',
    label: '年终总结',
    description: '多少人看过、公开、抽过奖，以及大家写给网站的反馈和建议',
    icon: 'lucide:party-popper',
    group: 'system',
    router: 'annual-recap',
    permissions: ['admin.dashboard']
  },
  {
    name: 'permission',
    label: '权限设置',
    description: '决定创作者、版主、管理员各自能做什么',
    icon: 'lucide:shield-check',
    group: 'system',
    router: 'permission',
    role: 'admin'
  },
  {
    name: 'setting',
    label: '网站设置',
    description: '功能开关、App 版本、服务器配置',
    icon: 'lucide:settings',
    group: 'system',
    router: 'setting',
    role: 'admin'
  }
]
