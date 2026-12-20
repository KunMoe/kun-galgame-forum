// @vitest-environment nuxt
import { describe, expect, it } from 'vitest'
import { mountSuspended } from '@nuxt/test-utils/runtime'
import type {
  ReviewAuthor,
  ReviewItemSummary,
  ReviewSubject
} from '#shared/utils/api/schemas'
import Subject from './Subject.vue'
import Author from './Author.vue'
import QueueItem from './QueueItem.vue'

const paragraph = (value: string) => ({
  object: 'document' as const,
  children: [
    {
      object: 'paragraph' as const,
      children: [{ object: 'text' as const, value }]
    }
  ]
})

const person = (id: string, name: string) => ({
  object: 'user' as const,
  id,
  name,
  avatar: null,
  avatar_frame: null
})

const subject: ReviewSubject = {
  object: 'review_subject',
  state: 'hidden',
  title: '',
  content: paragraph('被举报的评论'),
  page_path: '/topic/7?comment=9',
  parent_title: '某个话题',
  parent_path: '/topic/7',
  authored_at: '2026-09-01T12:00:00Z',
  thread: [
    {
      object: 'review_thread_post',
      thread_role: 'topic',
      state: 'visible',
      title: '某个话题',
      post_floor: null,
      content: paragraph('话题正文'),
      author: person('1', '楼主'),
      page_path: '/topic/7',
      authored_at: '2026-08-30T12:00:00Z'
    },
    {
      object: 'review_thread_post',
      thread_role: 'reply',
      state: 'visible',
      title: '',
      post_floor: 4,
      content: paragraph('四楼的回复'),
      author: person('2', '四楼'),
      page_path: '/topic/7?reply=4',
      authored_at: null
    },
    {
      object: 'review_thread_post',
      thread_role: 'parent_comment',
      state: 'deleted',
      title: '',
      post_floor: null,
      content: paragraph('被回应的评论'),
      author: person('3', '评论者'),
      page_path: null,
      authored_at: null
    }
  ]
}

const author: ReviewAuthor = {
  object: 'review_author',
  is_account_active: false,
  past_actioned_count: 2,
  past_dismissed_count: 5,
  profile: {
    object: 'user',
    id: '42',
    name: '作者甲',
    avatar: null,
    bio: '',
    about_html: null,
    avatar_frame: null,
    roles: [],
    created_at: '2025-01-01T00:00:00Z',
    moemoepoint: 7,
    counts: {
      topic_count: 1,
      poll_count: 0,
      lottery_count: 0,
      reply_count: 3,
      topic_comment_count: 0,
      community_comment_count: null,
      published_galgame_count: 0,
      contributed_galgame_count: 0,
      published_galgame_today_count: 0,
      galgame_rating_count: 0,
      galgame_resource_count: 0,
      toolset_count: 0,
      toolset_resource_count: 0,
      received_upvote_count: 0,
      received_like_count: 0,
      received_dislike_count: 0,
      topic_today_count: 0,
      follower_count: null,
      following_count: null
    }
  }
}

const row: ReviewItemSummary = {
  object: 'review_item',
  id: '501',
  subject_kind: 'forum_comment',
  subject_id: '9',
  opened_by: 'reports',
  state: 'pending',
  priority: 2,
  severity: 2,
  classifier_score: null,
  report_weight_sum: 1.5,
  reach_count: null,
  context_note: null,
  subject_preview: {
    object: 'review_preview',
    state: 'hidden',
    title: '',
    excerpt: '被举报的评论',
    parent_title: '某个话题',
    creator: person('42', '作者甲')
  },
  claimant: null,
  claimed_at: null,
  decider: null,
  decided_at: null,
  created_at: '2026-09-01T12:00:00Z'
}

describe('AdminModerationSubject', () => {
  it('reads the reported comment against the topic, reply and comment it answers', async () => {
    const wrapper = await mountSuspended(Subject, {
      props: { kind: 'forum_comment', subject }
    })
    const text = wrapper.text()
    for (const want of [
      '所在话题',
      '话题正文',
      '它所在的 4 楼',
      '四楼的回复',
      '它回复的评论',
      '被回应的评论',
      '被审核的话题评论',
      '被举报的评论',
      '已隐藏',
      '已删除（原文仍保留）'
    ]) {
      expect(text).toContain(want)
    }
    expect(text.indexOf('话题正文')).toBeLessThan(text.indexOf('被举报的评论'))
  })

  it('says when the content is gone, and when the forum cannot read it', async () => {
    const gone = await mountSuspended(Subject, {
      props: {
        kind: 'forum_reply',
        subject: { ...subject, state: 'gone', thread: [] }
      }
    })
    expect(gone.text()).toContain('已经被删除或不存在')

    const unreadable = await mountSuspended(Subject, {
      props: { kind: 'chat_message', subject: null }
    })
    expect(unreadable.text()).toContain('论坛读不到这类内容')
  })
})

describe('AdminModerationAuthor', () => {
  it("shows the author's past results and asks for the rest of their items", async () => {
    const wrapper = await mountSuspended(Author, { props: { author } })
    const text = wrapper.text()
    for (const want of [
      '作者甲',
      '已封禁或已注销',
      '回复 3',
      '萌萌点 7',
      '违规 2 次',
      '不违规 5 次'
    ]) {
      expect(text).toContain(want)
    }
    expect(text).not.toContain('社区评论')
    const button = wrapper
      .findAll('button')
      .find((b) => b.text().includes('只看此用户的审核记录'))
    await button!.trigger('click')
    expect(wrapper.emitted('showHistory')).toEqual([[]])
  })

  it('shows a dash when the history is unknown, and names a reported user', async () => {
    const wrapper = await mountSuspended(Author, {
      props: {
        author: { ...author, past_actioned_count: null },
        isUserSubject: true
      }
    })
    expect(wrapper.text()).toContain('违规 — 次')
    expect(wrapper.text()).toContain('被举报的用户')
  })
})

describe('AdminModerationQueueItem', () => {
  it('lets a moderator triage from the list: what was said, by whom, and where', async () => {
    const wrapper = await mountSuspended(QueueItem, {
      props: { item: row, selected: false }
    })
    const text = wrapper.text()
    for (const want of [
      '话题评论',
      '已隐藏',
      '被举报的评论',
      '用户举报',
      '作者甲',
      '在「某个话题」'
    ]) {
      expect(text).toContain(want)
    }
    await wrapper.trigger('click')
    expect(wrapper.emitted('select')).toHaveLength(1)
  })

  it('falls back to the evidence note when the forum cannot read the content', async () => {
    const wrapper = await mountSuspended(QueueItem, {
      props: {
        item: {
          ...row,
          opened_by: 'ai_text',
          context_note: '命中的片段',
          subject_preview: null
        },
        selected: true
      }
    })
    expect(wrapper.text()).toContain('命中的片段')
    expect(wrapper.text()).toContain('AI 发现文字有问题')
    expect(wrapper.attributes('aria-current')).toBe('true')
  })
})
