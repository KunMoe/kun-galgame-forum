// @vitest-environment nuxt
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { effectScope } from 'vue'
import { GROUP, ME, message } from '~~/tests/fixtures/chatGroup'
import { useChatMentionSearch } from './useChatMentionSearch'

const user = (id: string, name: string) => ({ id, name, avatar: '' })
let calls: string[] = []

beforeEach(() => {
  setActivePinia(createPinia())
  calls = []
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: string) => {
      const url = new URL(input)
      calls.push(url.search)
      return new Response(
        JSON.stringify({
          object: 'list',
          items: [{ user_id: '3' }, { user_id: '8' }, { user_id: ME }],
          users: [user('3', 'Kun'), user('8', 'Kuro'), user(ME, 'Ku')]
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } }
      )
    })
  )
  const chat = useChatStore()
  chat.model.me = ME
  chat.model.users = { '3': user('3', 'Kun'), '4': user('4', 'Ame') }
  chat.model.windows[GROUP] = {
    items: [message(1), message(2, { sender_id: '4' })],
    hasOlder: false,
    hasNewer: false
  }
})

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

const open = () => effectScope().run(() => useChatMentionSearch(() => GROUP))!

describe('useChatMentionSearch', () => {
  it('offers senders on screen at once, then members without repeats', async () => {
    const s = open()
    s.search('ku')
    expect(s.items.value.map((u) => u.id)).toEqual(['3'])
    expect(calls).toEqual([])
    await vi.advanceTimersByTimeAsync(250)
    expect(calls).toEqual(['?q=ku'])
    expect(s.items.value.map((u) => u.id)).toEqual(['3', '8'])
    expect(s.loading.value).toBe(false)
  })

  it('asks once for quick typing and nothing after closing', async () => {
    const s = open()
    s.search('k')
    s.search('ku')
    await vi.advanceTimersByTimeAsync(250)
    expect(calls).toEqual(['?q=ku'])
    s.search('kur')
    s.search(null)
    await vi.advanceTimersByTimeAsync(1000)
    expect(calls).toHaveLength(1)
    expect(s.items.value).toEqual([])
  })
})
