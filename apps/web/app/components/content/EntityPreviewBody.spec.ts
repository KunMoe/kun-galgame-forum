// @vitest-environment nuxt
import { describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime'
import type { EntityTarget, Work } from '#shared/utils/api/schemas'
import EntityPreviewBody from './EntityPreviewBody.vue'

const { api } = vi.hoisted(() => ({ api: { GET: vi.fn(), POST: vi.fn() } }))

mockNuxtImport('useApiClient', () => () => api)

const author = {
  object: 'user' as const,
  id: '9',
  name: 'shin',
  avatar: null,
  avatar_frame: null
}

const rating: EntityTarget = {
  object: 'rating',
  id: '1',
  work: null,
  author,
  overall: 9,
  short_summary: '好玩',
  has_spoilers: false,
  created_at: '2026-10-01T00:00:00Z'
}

describe('EntityPreviewBody', () => {
  it('draws the rating radar from the rating it loads', async () => {
    api.GET.mockResolvedValue({
      data: {
        aspect_scores: {
          art: 10,
          story: 8,
          music: 8,
          character: 10,
          route: 2,
          system: 10,
          voice: 9,
          replay_value: 6
        }
      },
      response: new Response(null, { status: 200 })
    })
    const wrapper = await mountSuspended(EntityPreviewBody, {
      props: { target: rating }
    })
    await flushPromises()
    expect(api.GET.mock.calls[0]![0]).toBe('/ratings/{rating_id}')
    expect(wrapper.find('svg polygon').exists()).toBe(true)
    expect(wrapper.text()).toContain('画面')
  })

  it('shows what a reader picks a work by, without spoiler tags', async () => {
    const name = (display_name: string) => ({
      display_name,
      latin: null,
      localized: {}
    })
    const shot = (hash: string, sexual: string) => ({
      object: 'work_screenshot',
      caption: '',
      site: 'vndb',
      sort_order: 0,
      image: { url: `https://img/${hash}.webp`, hash, thumbhash: null, sexual }
    })
    const work = {
      id: '42',
      intros: [{ locale: 'zh-Hans', value: '一段简介' }],
      rating_score: 8.6,
      rating_count: 12,
      release_date: '2020-05-29',
      release_date_precision: 'day',
      playtimes: [{ site: 'vndb', minutes: 1800, vote_count: 40 }],
      resource_types: ['game', 'patch'],
      resource_languages: ['zh-Hans'],
      resource_platforms: ['windows'],
      screenshots: [shot('a', 'safe'), shot('b', 'explicit')],
      tags: [
        { id: '1', ...name('纯爱'), spoiler: 'none', is_sexual: false },
        { id: '2', ...name('真结局是梦'), spoiler: 'major', is_sexual: false }
      ],
      series: [{ id: '7', ...name('星空系列'), catalog_work_count: 3 }],
      related_works: [
        {
          id: '43',
          ...name('星空 FD'),
          object: 'work',
          medium: 'galgame',
          is_nsfw: false,
          cover: null,
          cover_sfw: null,
          relations: [{ phrase: '有 Fandisc' }]
        }
      ],
      roster: []
    } as unknown as Work
    api.GET.mockReset()
    api.GET.mockResolvedValue({
      data: work,
      response: new Response(null, { status: 200 })
    })
    const target: EntityTarget = {
      object: 'work',
      id: '42',
      ...name('星空'),
      cover: null,
      cover_sfw: null,
      is_nsfw: false,
      maker: null,
      release_date: '2020-05-29',
      release_date_precision: 'day',
      top_tags: []
    }
    const wrapper = await mountSuspended(EntityPreviewBody, {
      props: { target }
    })
    await flushPromises()

    expect(api.GET.mock.calls[0]![0]).toBe('/works/{work_id}')
    expect(api.GET.mock.calls[0]![1].params.query).toHaveProperty(
      'include_nsfw'
    )
    const text = wrapper.text()
    expect(text).toContain('8.6')
    expect(text).toContain('一段简介')
    expect(text).toContain('纯爱')
    expect(text).not.toContain('真结局是梦')
    expect(text).toContain('星空系列')
    expect(text).toContain('FD')
    expect(text).toContain('共 1 张')
  })
})
