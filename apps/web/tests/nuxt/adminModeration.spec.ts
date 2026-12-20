// @vitest-environment nuxt
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { mountSuspended } from '@nuxt/test-utils/runtime'
import type { ReviewItem, ReviewItemSummary } from '#shared/utils/api/schemas'
import Moderation from '~/pages/admin/moderation.vue'

const doc = (value: string) => ({
  object: 'document',
  children: [{ object: 'paragraph', children: [{ object: 'text', value }] }]
})

const person = (id: string, name: string) => ({
  object: 'user' as const,
  id,
  name,
  avatar: null,
  avatar_frame: null
})

const summary = (id: string, excerpt: string): ReviewItemSummary => ({
  object: 'review_item',
  id,
  subject_kind: 'forum_reply',
  subject_id: `9${id}`,
  opened_by: 'reports',
  state: 'pending',
  priority: 1,
  severity: 1,
  classifier_score: null,
  report_weight_sum: 1,
  reach_count: null,
  context_note: null,
  subject_preview: {
    object: 'review_preview',
    state: 'visible',
    title: '',
    excerpt,
    parent_title: '某个话题',
    creator: person('42', '作者甲')
  },
  claimant: null,
  claimed_at: null,
  decider: null,
  decided_at: null,
  created_at: '2026-12-01T00:00:00Z'
})

const detail = (row: ReviewItemSummary, body: string): ReviewItem =>
  ({
    ...row,
    reports: [
      {
        object: 'review_report',
        id: `r${row.id}`,
        reporter: person('7', '举报人'),
        report_reason: {
          object: 'report_reason',
          key: 'spam',
          display_name: '广告'
        },
        note: '一直在发广告',
        snapshot: null,
        subject_url: null,
        weight: 1,
        created_at: '2026-12-01T00:00:00Z'
      }
    ],
    subject: {
      object: 'review_subject',
      state: 'visible',
      title: '',
      content: doc(body),
      page_path: `/topic/1?reply=${row.id}`,
      parent_title: '某个话题',
      parent_path: '/topic/1',
      authored_at: '2026-11-30T00:00:00Z',
      thread: [
        {
          object: 'review_thread_post',
          thread_role: 'topic',
          state: 'visible',
          title: '某个话题',
          post_floor: null,
          content: doc('楼主的正文'),
          author: person('1', '楼主'),
          page_path: '/topic/1',
          authored_at: null
        }
      ]
    },
    subject_author: null
  }) as unknown as ReviewItem

const first = summary('501', '第一条被举报的回复')
const second = summary('502', '第二条被举报的回复')
const items = [first, second]
const details: Record<string, ReviewItem> = {
  '501': detail(first, '第一条被举报的回复全文'),
  '502': detail(second, '第二条被举报的回复全文')
}

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json' }
  })

const stubApi = () => {
  const patches: { id: string; body: unknown }[] = []
  const fetchSpy = vi.fn(async (request: Request) => {
    const url = new URL(request.url)
    const one = url.pathname.match(/\/admin\/review-items\/(\d+)$/)
    if (one && request.method === 'PATCH') {
      const body = await request.json()
      patches.push({ id: one[1]!, body })
      return json({ ...details[one[1]!], ...body })
    }
    if (one) {
      return json(details[one[1]!])
    }
    if (url.pathname.endsWith('/admin/review-items')) {
      return json({ object: 'list', total: 2, total_relation: 'eq', items })
    }
    if (url.pathname.endsWith('/report-reasons')) {
      return json({
        object: 'list',
        items: [{ object: 'report_reason', key: 'spam', display_name: '广告' }]
      })
    }
    return json({ status: 404, title: 'Not Found' }, 404)
  })
  vi.stubGlobal('fetch', fetchSpy)
  return { fetchSpy, patches }
}

// The permission middleware sends a signed-out visitor to /auth/required, so
// the page would render without the ?item= it was opened with.
const signInAsModerator = () => {
  usePersistUserStore().setUserInfo({
    id: 3,
    sub: 'u-3',
    name: 'mod',
    avatar: '',
    avatarMin: '',
    moemoepoint: 0,
    roles: ['moderator'],
    isCheckIn: false,
    dailyToolsetUploadBytes: 0,
    adultConfirmed: true,
    nsfwDisplay: 'show'
  })
  useState<string[] | null>('kun-perm-mine').value = ['trust.review']
}

// A selection is a router.replace that runs the route middleware before the
// query changes, so the detail shows some ticks after the click.
const shows = (wrapper: { text: () => string }, text: string) =>
  vi.waitFor(() => expect(wrapper.text()).toContain(text))

const press = (key: string) =>
  window.dispatchEvent(new KeyboardEvent('keydown', { key }))

beforeEach(signInAsModerator)

afterEach(() => {
  vi.unstubAllGlobals()
  usePersistUserStore().resetUser()
  useState<string[] | null>('kun-perm-mine').value = null
})

describe('admin moderation inbox', () => {
  it('opens an item beside the list with its thread, and steps with J and K', async () => {
    stubApi()
    const wrapper = await mountSuspended(Moderation, {
      route: '/admin/moderation'
    })
    await flushPromises()

    expect(wrapper.text()).toContain('第一条被举报的回复')
    expect(wrapper.text()).toContain('从左边选一条开始处理')

    await wrapper.find('[data-review-item="501"]').trigger('click')
    await shows(wrapper, '楼主的正文')
    const opened = wrapper.text()
    expect(opened).toContain('第一条被举报的回复全文')
    expect(opened).toContain('一直在发广告')
    expect(opened).toContain('这条内容违规吗？')

    press('j')
    await shows(wrapper, '第二条被举报的回复全文')

    press('k')
    await shows(wrapper, '第一条被举报的回复全文')
  })

  it('dismisses a report and moves on to the next open item', async () => {
    const { patches } = stubApi()
    const wrapper = await mountSuspended(Moderation, {
      route: '/admin/moderation?item=501'
    })
    await shows(wrapper, '这条内容违规吗？')

    // The 不违规 tab of the list comes first; the verdict button is the last.
    const button = (text: string) =>
      wrapper
        .findAll('button')
        .filter((b) => b.text().trim() === text)
        .at(-1)
    await button('不违规')!.trigger('click')
    await button('确认：不违规，驳回举报')!.trigger('click')

    await shows(wrapper, '第二条被举报的回复全文')
    expect(patches).toEqual([{ id: '501', body: { state: 'dismissed' } }])
  })
})
