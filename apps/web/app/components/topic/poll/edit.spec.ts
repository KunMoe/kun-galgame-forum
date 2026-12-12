// @vitest-environment nuxt
import { afterEach, describe, expect, it, vi } from 'vitest'
import { mountSuspended, mockNuxtImport } from '@nuxt/test-utils/runtime'
import type { VueWrapper } from '@vue/test-utils'
import type { Poll } from '#shared/utils/api/schemas'
import TopicPollModal from './Modal.vue'

const { api, alert } = vi.hoisted(() => ({
  api: { PATCH: vi.fn() },
  alert: vi.fn()
}))

mockNuxtImport('useApiClient', () => () => api)
mockNuxtImport('useComponentMessageStore', () => () => ({ alert }))
mockNuxtImport('useCloudPreferences', () => () => ({
  sync: async () => {},
  flush: async () => {}
}))

const author = {
  object: 'user' as const,
  id: '1',
  name: 'u1',
  avatar: null,
  avatar_frame: null
}

const poll: Poll = {
  object: 'poll',
  id: '7',
  topic_id: '42',
  title: 'route',
  description: '',
  choice_type: 'single',
  min_choice: 1,
  max_choice: 1,
  closes_at: null,
  result_visibility: 'always',
  is_anonymous: false,
  can_change_vote: true,
  author,
  options: [
    { object: 'poll_option', id: '11', text: 'o1' },
    { object: 'poll_option', id: '12', text: 'o2' },
    { object: 'poll_option', id: '13', text: 'o3' }
  ],
  results: {
    total_vote_count: 3,
    voter_count: 3,
    options: [
      { option_id: '11', vote_count: 3 },
      { option_id: '12', vote_count: 0 },
      { option_id: '13', vote_count: 0 }
    ],
    sample_voters: []
  },
  created_at: '2026-12-01T00:00:00Z',
  updated_at: '2026-12-01T00:00:00Z',
  viewer: null
}

const bodies: Record<string, unknown>[] = []
api.PATCH.mockImplementation(
  async (_path: string, init: { body: Record<string, unknown> }) => {
    bodies.push(init.body)
    return { data: poll, response: new Response(null, { status: 200 }) }
  }
)

let wrapper: VueWrapper | undefined

const optionInputs = () =>
  [...document.body.querySelectorAll<HTMLInputElement>('input')].filter(
    (input) => input.placeholder.startsWith('选项')
  )

const deleteButtons = () => [
  ...document.body.querySelectorAll<HTMLButtonElement>(
    'button[aria-label="删除选项"]'
  )
]

const save = () =>
  [...document.body.querySelectorAll('button')]
    .find((button) => (button.textContent ?? '').trim() === '保存更改')!
    .click()

const open = async () => {
  usePersistUserStore().id = 1
  wrapper = await mountSuspended(TopicPollModal, {
    props: { topicId: '42', modelValue: false, initialData: poll }
  })
  await wrapper.setProps({ modelValue: true })
}

afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
  bodies.length = 0
  alert.mockReset()
  usePersistUserStore().resetUser()
})

describe('editing a poll that already holds votes', () => {
  it('locks the label of a voted option for its author', async () => {
    await open()
    const [voted, unvoted] = optionInputs()
    expect(voted!.disabled).toBe(true)
    expect(unvoted!.disabled).toBe(false)
  })

  it('lets staff relabel a voted option', async () => {
    usePersistUserStore().roles = ['moderator']
    await open()
    expect(optionInputs()[0]!.disabled).toBe(false)
  })

  it('sends no options when they are untouched', async () => {
    await open()
    save()
    await vi.waitFor(() => expect(bodies).toHaveLength(1))
    expect(bodies[0]).not.toHaveProperty('options')
    expect(bodies[0]).not.toHaveProperty('option_changes')
  })

  it('removes an unvoted option without asking and sends the whole list', async () => {
    await open()
    deleteButtons()[1]!.click()
    await vi.waitFor(() => expect(optionInputs()).toHaveLength(2))
    expect(alert).not.toHaveBeenCalled()
    save()
    await vi.waitFor(() => expect(bodies).toHaveLength(1))
    expect(bodies[0]!.options).toEqual([
      { option_id: '11', text: 'o1' },
      { option_id: '13', text: 'o3' }
    ])
  })

  it('asks before removing a voted option and keeps it when refused', async () => {
    await open()
    alert.mockResolvedValueOnce(false)
    deleteButtons()[0]!.click()
    await vi.waitFor(() => expect(alert).toHaveBeenCalledTimes(1))
    expect(optionInputs()).toHaveLength(3)

    alert.mockResolvedValueOnce(true)
    deleteButtons()[0]!.click()
    await vi.waitFor(() => expect(optionInputs()).toHaveLength(2))
    save()
    await vi.waitFor(() => expect(bodies).toHaveLength(1))
    expect(bodies[0]!.options).toEqual([
      { option_id: '12', text: 'o2' },
      { option_id: '13', text: 'o3' }
    ])
  })
})
