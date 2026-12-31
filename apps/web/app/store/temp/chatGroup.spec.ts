// @vitest-environment nuxt
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import type { ChatGroupUpdate, ChatPush } from '#shared/types/chat'
import {
  detail,
  dialog,
  GROUP,
  groupState,
  info,
  ME,
  message,
  sent,
  update
} from '~~/tests/fixtures/chatGroup'
import { useChatStore } from './chat'

let calls: string[] = []
let bodies: Record<string, unknown> = {}
let routes: Record<string, (url: URL) => unknown> = {}

const state = (groups = [groupState()], extra = {}) => ({
  object: 'chat_state',
  last_update_seq: 7,
  unread_conversation_count: 0,
  unread_message_count: 0,
  request_count: 0,
  may_create_group: false,
  groups,
  ...extra
})

const stream = (updates: ChatGroupUpdate[], extra = {}) => ({
  object: 'group_update_list',
  updates,
  users: [],
  last_update_seq: updates.at(-1)?.update_seq ?? 100,
  has_more: false,
  too_long: false,
  ...extra
})

const page = (...seqs: number[]) => ({
  object: 'list',
  items: seqs.map((s) => message(s)),
  users: [],
  has_more_before: false,
  has_more_after: false
})

const CONV = `chat/conversations/${GROUP}`

beforeEach(() => {
  setActivePinia(createPinia())
  calls = []
  bodies = {}
  routes = {
    'chat/state': () => state(),
    'chat/conversations': () => ({ object: 'list', items: [], users: [] }),
    'chat/updates': () => ({
      object: 'update_list',
      updates: [],
      messages: [],
      conversations: [],
      users: [],
      last_update_seq: 7,
      has_more: false,
      too_long: false
    }),
    [CONV]: () => detail(),
    [`${CONV}/messages`]: () => page(9, 10),
    [`${CONV}/updates`]: () => stream([]),
    'me/notification-preferences': () => ({
      object: 'notification_preferences',
      muted_types: []
    })
  }
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = new URL(input instanceof Request ? input.url : String(input))
      const path = url.pathname.split('/').slice(3).join('/')
      calls.push(path + url.search)
      if (typeof init?.body === 'string') {
        bodies[path] = JSON.parse(init.body)
      }
      const body = routes[path]?.(url)
      return new Response(
        JSON.stringify(body ?? { status: 404, code: 'NOT_FOUND' }),
        {
          status: body ? 200 : 404,
          headers: { 'Content-Type': 'application/json' }
        }
      )
    })
  )
  vi.useFakeTimers({
    toFake: [
      'setTimeout',
      'clearTimeout',
      'setInterval',
      'clearInterval',
      'Date'
    ]
  })
})

afterEach(() => {
  useChatStore().stop()
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

const started = async (open = false) => {
  const chat = useChatStore()
  await chat.start(ME)
  await chat.loadFolder('inbox')
  if (open) {
    await chat.open(GROUP)
  }
  await vi.advanceTimersByTimeAsync(0)
  calls = []
  return chat
}

const push = (...updates: ChatGroupUpdate[]): ChatPush => ({
  type: 'group_updates',
  conversation_id: GROUP,
  updates,
  users: []
})

const everyKind = (from: number, seqFrom: number): ChatGroupUpdate[] => [
  sent(from, seqFrom),
  sent(from + 1, seqFrom + 1, { sender_id: ME }),
  update(
    from + 2,
    'edit_message',
    { seq: seqFrom },
    { message: message(seqFrom, { text: 'edited' }) }
  ),
  update(
    from + 3,
    'message_reactions',
    { seq: seqFrom, user_id: '3', reaction: 'heart' },
    { reactions: [{ reaction: 'heart', count: 1, reacted: false }] }
  ),
  update(
    from + 4,
    'pinned_messages',
    { seqs: [seqFrom], pinned: true },
    { message: message(seqFrom) }
  ),
  update(
    from + 5,
    'delete_messages',
    { seqs: [seqFrom] },
    { last_message: message(seqFrom + 1) }
  ),
  update(from + 6, 'member', {
    user_id: '5',
    action: 'joined',
    role: 'member',
    member_count: 4
  }),
  update(from + 7, 'member', {
    user_id: '5',
    action: 'role_changed',
    role: 'admin',
    member_count: 4
  }),
  update(from + 8, 'conversation', { member_count: 5 }),
  update(from + 9, 'conversation', {
    title: '大汤锅',
    group: info({ last_update_seq: from + 9 })
  })
]

const windowSeqs = () =>
  useChatStore().model.windows[GROUP]?.items.map((m) => m.seq)

describe('applying group updates', () => {
  it.each([
    ['the open group', true],
    ['a group that is not loaded', false]
  ])('makes no request for 100 updates of all kinds: %s', async (_, open) => {
    const chat = await started(open)
    for (let i = 0; i < 10; i++) {
      for (const u of everyKind(101 + i * 10, 11 + i * 2)) {
        chat.push(push(u))
      }
    }
    await vi.advanceTimersByTimeAsync(30_000)
    expect(calls).toEqual([])
    expect(chat.model.groups[GROUP]).toMatchObject({
      last_update_seq: 200,
      last_seq: 30,
      member_count: 5
    })
  })

  it('takes several updates in one push', async () => {
    const chat = await started(true)
    chat.push(push(sent(101, 11), sent(102, 12)))
    expect(windowSeqs()).toEqual([9, 10, 11, 12])
  })
})

describe('typing', () => {
  it('shows others and not the one typing', async () => {
    const chat = await started(true)
    const typing = (userId: string): ChatPush => ({
      type: 'typing',
      conversation_id: GROUP,
      user_id: userId
    })
    chat.push(typing(ME))
    chat.push(typing('3'))
    expect(chat.typing[GROUP]?.map((t) => t.user_id)).toEqual(['3'])
  })
})

describe('a gap', () => {
  it('in the open group reads the stream after a wait, not before', async () => {
    const chat = await started(true)
    routes[`${CONV}/updates`] = () =>
      stream([sent(101, 11), sent(102, 12), sent(103, 13)])
    chat.push(push(sent(103, 13)))
    expect(windowSeqs()).toEqual([9, 10])
    await vi.advanceTimersByTimeAsync(499)
    expect(calls).toEqual([])
    await vi.advanceTimersByTimeAsync(3_100)
    expect(calls).toEqual([`${CONV}/updates?after=100&limit=100`])
    expect(windowSeqs()).toEqual([9, 10, 11, 12, 13])
    expect(chat.model.groups[GROUP]!.me.unread_count).toBe(3)
  })

  it('closes by itself when the missing update still arrives', async () => {
    const chat = await started(true)
    chat.push(push(sent(102, 12)))
    chat.push(push(sent(101, 11)))
    await vi.advanceTimersByTimeAsync(5_000)
    expect(calls).toEqual([])
    expect(windowSeqs()).toEqual([9, 10, 11, 12])
  })

  it('in another group is left alone until it is opened', async () => {
    const chat = await started(true)
    chat.openId = null
    chat.push(push(sent(103, 13)))
    await vi.advanceTimersByTimeAsync(10_000)
    expect(calls).toEqual([])
    expect(chat.model.groups[GROUP]!.me.unread_count).toBe(3)

    routes[`${CONV}/updates`] = () =>
      stream([sent(101, 11), sent(102, 12), sent(103, 13)])
    await chat.open(GROUP)
    expect(calls).toContain(`${CONV}/updates?after=100&limit=100`)
    expect(windowSeqs()).toEqual([9, 10, 11, 12, 13])
    expect(chat.model.groups[GROUP]!.me.unread_count).toBe(3)
  })

  it('older than the kept stream reloads the newest page', async () => {
    const chat = await started(true)
    routes[`${CONV}/updates`] = () =>
      stream([], { too_long: true, last_update_seq: 900 })
    routes[CONV] = () =>
      detail({ last_seq: 500, group: info({ last_update_seq: 900 }) })
    routes[`${CONV}/messages`] = () => page(499, 500)
    chat.push(push(sent(900, 500)))
    await vi.advanceTimersByTimeAsync(3_600)
    expect(windowSeqs()).toEqual([499, 500])
    calls = []
    chat.push(push(sent(901, 501)))
    await vi.advanceTimersByTimeAsync(5_000)
    expect(calls).toEqual([])
    expect(windowSeqs()).toEqual([499, 500, 501])
  })
})

describe('an open group', () => {
  it('reads its stream every minute and stops when left', async () => {
    const chat = await started(true)
    await vi.advanceTimersByTimeAsync(60_000)
    expect(calls).toEqual([`${CONV}/updates?after=100&limit=100`])
    chat.openId = null
    await vi.advanceTimersByTimeAsync(180_000)
    expect(calls).toHaveLength(1)
  })

  it('fetches a withheld edit of a loaded message once, a little later', async () => {
    const chat = await started(true)
    routes[`${CONV}/messages`] = () => ({
      ...page(),
      items: [message(9, { text: 'new 9' }), message(10, { text: 'new 10' })]
    })
    chat.push(
      push(
        update(101, 'edit_message', { seq: 9 }, { omitted: true }),
        update(102, 'edit_message', { seq: 10 }, { omitted: true })
      )
    )
    expect(calls).toEqual([])
    await vi.advanceTimersByTimeAsync(3_000)
    expect(calls).toEqual([`${CONV}/messages?around_seq=9&limit=50`])
    expect(chat.model.windows[GROUP]!.items.map((m) => m.text)).toEqual([
      'new 9',
      'new 10'
    ])
  })

  const readingAnswers = () => {
    routes[`${CONV}/read`] = () => ({
      object: 'read_state',
      conversation_id: GROUP,
      last_read_seq: 11,
      unread_count: 0,
      unread_mention_count: 0
    })
    return () => calls.filter((c) => c.endsWith('/read')).length
  }

  it('reports reading at once, then every 1.5 seconds, then on leaving', async () => {
    const chat = await started(true)
    const reads = readingAnswers()
    chat.reads.report(GROUP, 11)
    chat.reads.report(GROUP, 12)
    chat.reads.report(GROUP, 14)
    chat.reads.report(GROUP, 13)
    expect(reads()).toBe(1)
    await vi.advanceTimersByTimeAsync(1_400)
    expect(reads()).toBe(1)
    await vi.advanceTimersByTimeAsync(100)
    expect(reads()).toBe(2)
    expect(bodies[`${CONV}/read`]).toEqual({ max_seq: 14 })
    chat.reads.report(GROUP, 15)
    chat.reads.flush(GROUP)
    expect(reads()).toBe(3)
    chat.reads.flush(GROUP)
    expect(reads()).toBe(3)
  })

  it('reports reading every 15 seconds in a large group', async () => {
    const chat = await started(true)
    const reads = readingAnswers()
    chat.model.conversations[GROUP]!.group!.features.read_by = false
    chat.reads.report(GROUP, 11)
    chat.reads.report(GROUP, 12)
    await vi.advanceTimersByTimeAsync(14_900)
    expect(reads()).toBe(1)
    await vi.advanceTimersByTimeAsync(100)
    expect(reads()).toBe(2)
  })

  it('turns the tick double when someone else has read', async () => {
    const chat = await started(true)
    const at = () => chat.model.conversations[GROUP]!.peer_read_seq
    const read = (user_id: string, max_seq: number) =>
      chat.push({
        type: 'group_peer_read',
        conversation_id: GROUP,
        user_id,
        max_seq
      })
    const before = at()
    read(ME, 50)
    expect(at()).toBe(before)
    read('3', 20)
    expect(at()).toBe(20)
    read('4', 12)
    expect(at()).toBe(20)
  })
})

describe('the badge', () => {
  it('counts groups here and keeps the direct part of the server', async () => {
    routes['chat/state'] = () =>
      state([groupState({ me: dialog({ unread_count: 2 }) })], {
        unread_conversation_count: 3
      })
    const chat = await started()
    expect(chat.unreadConversations).toBe(3)
    chat.push({
      type: 'group_read',
      conversation_id: GROUP,
      last_read_seq: 10,
      unread_count: 0,
      unread_mention_count: 0
    })
    expect(chat.unreadConversations).toBe(2)
    chat.push(push(sent(101, 11)))
    expect(chat.unreadConversations).toBe(3)
    expect(calls).toEqual([])
  })
})

describe('leaving a group', () => {
  const left = (updateSeq: number, reason: string): ChatPush => ({
    type: 'update',
    update: {
      object: 'update',
      update_seq: updateSeq,
      kind: 'group_left',
      conversation_id: GROUP,
      data: { reason },
      created_at: ''
    }
  })

  it('drops the group and says why, without a request', async () => {
    const chat = await started(true)
    chat.push(left(8, 'removed'))
    await vi.advanceTimersByTimeAsync(10_000)
    expect(chat.departure).toEqual({
      id: GROUP,
      title: '大汤锅',
      reason: 'removed'
    })
    expect(chat.model.groups[GROUP]).toBeUndefined()
    expect(chat.model.conversations[GROUP]).toBeUndefined()
    expect(calls).toEqual([])
  })

  it('a dissolved group is told twice and keeps its name', async () => {
    const chat = await started(true)
    chat.push(push(update(101, 'conversation', { deleted: true })))
    chat.push(left(8, 'dissolved'))
    await vi.advanceTimersByTimeAsync(10_000)
    expect(chat.departure).toMatchObject({
      title: '大汤锅',
      reason: 'dissolved'
    })
    expect(calls).toEqual([])
  })

  it('an invitation read from the stream shows up as a request', async () => {
    routes['chat/state'] = () => state([])
    const chat = await started()
    routes['chat/updates'] = () => ({
      object: 'update_list',
      updates: [
        {
          object: 'update',
          update_seq: 8,
          kind: 'group_joined',
          conversation_id: GROUP,
          data: { accepted: false, by_user_id: '9' },
          created_at: ''
        }
      ],
      messages: [],
      conversations: [
        detail({ last_message: null, me: dialog({ accepted: false }) })
      ],
      users: [],
      last_update_seq: 8,
      has_more: false,
      too_long: false
    })
    await chat.sync()
    expect(chat.list('requests').map((c) => c.id)).toEqual([GROUP])
    expect(calls).toEqual(['chat/updates?after=7&limit=100&groups=true'])
  })

  it('joining one fetches it once', async () => {
    routes['chat/state'] = () => state([])
    const chat = await started()
    chat.push({
      type: 'update',
      update: {
        object: 'update',
        update_seq: 8,
        kind: 'group_joined',
        conversation_id: GROUP,
        data: { accepted: true, by_user_id: '9' },
        created_at: ''
      }
    })
    await vi.advanceTimersByTimeAsync(0)
    expect(calls).toEqual([`${CONV}?groups=true`])
    expect(chat.model.groups[GROUP]?.title).toBe('大汤锅')
    expect(chat.list('inbox').map((c) => c.id)).toContain(GROUP)
  })
})
