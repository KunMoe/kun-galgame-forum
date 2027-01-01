import { describe, expect, it } from 'vitest'
import type { ChatAdminLog } from '#shared/types/chat'
import { chatAdminActionDetails } from './chatGroupLog'

type Item = ChatAdminLog['items'][number]

const lines = (action: Item['action'], data: Record<string, unknown>) =>
  chatAdminActionDetails({
    id: '1',
    actor_id: '1',
    action,
    target_user_id: null,
    data,
    created_at: '2026-12-31T00:00:00Z'
  })

const change = (field: string, from: unknown, to: unknown) =>
  lines('group_changed', { changes: [{ field, from, to }] })[0]

describe('chatAdminActionDetails', () => {
  it('says what each group setting became', () => {
    expect(change('title', '旧', '新')).toBe('群名从「旧」改为「新」')
    expect(change('about', '旧', null)).toBe('清空了群简介')
    expect(change('photo', false, true)).toBe('设置了群头像')
    expect(change('visibility', 'private', 'public')).toBe('从私密群改为公开群')
    expect(change('handle', '', 'kungal')).toBe('群链接设为 /groups/kungal')
    expect(change('handle', 'kungal', '')).toBe('取消了群链接 /groups/kungal')
    expect(change('join_requires_approval', false, true)).toBe(
      '开启了「加入需要管理员审核」'
    )
    expect(change('permissions.pin', true, false)).toBe(
      '不再允许普通成员置顶消息'
    )
    expect(change('slow_mode_seconds', 0, 30)).toBe('慢速模式设为 30 秒')
    expect(change('message_ttl_seconds', 0, 86400)).toBe(
      '之后的消息在 1 天后自动删除'
    )
  })

  it('keeps one line for each change, and shows a field it does not know', () => {
    expect(
      lines('group_changed', {
        changes: [
          { field: 'slow_mode_seconds', from: 30, to: 0 },
          { field: 'later_setting', from: 1, to: 2 }
        ]
      })
    ).toEqual(['关闭了慢速模式', 'later_setting'])
  })

  it('reads entries from before the details were kept', () => {
    expect(
      lines('group_changed', { fields: ['photo_image_hash', 'photo_url'] })
    ).toEqual(['修改了群头像'])
    expect(lines('group_changed', {})).toEqual([])
  })

  it('tells how long, and what a member became', () => {
    expect(lines('member_restricted', { restricted_until: null })).toEqual([
      '解除了禁言'
    ])
    expect(
      lines('member_restricted', { restricted_until: '9999-12-31T00:00:00Z' })
    ).toEqual(['永久禁言'])
    expect(
      lines('member_banned', { expires_at: null, reason: '广告' })
    ).toEqual(['永久封禁', '理由：广告'])
    expect(lines('role_changed', { role: 'member' })).toEqual(['取消管理员'])
    expect(lines('tag_changed', { tag: null })).toEqual(['去掉了标签'])
    expect(lines('messages_deleted', { seqs: [1, 2] })).toEqual(['共 2 条'])
  })
})
