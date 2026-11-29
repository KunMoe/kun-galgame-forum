// @vitest-environment nuxt
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { mountSuspended } from '@nuxt/test-utils/runtime'
import { clearNuxtData, usePersistSettingsStore, useRouter } from '#imports'
import EngineContainer from '~/components/galgame/engine/Container.vue'
import OfficialContainer from '~/components/galgame/official/Container.vue'
import SeriesContainer from '~/components/galgame/series/Container.vue'
import TagContainer from '~/components/galgame/tag/Container.vue'
import TraitSearch from '~/components/galgame/trait/Search.vue'
import WebsiteContainer from '~/components/website/Container.vue'

const requests: URL[] = []
let items: Record<string, unknown>[] = []
let status = 200
let held: Promise<void> | undefined

const searches = (path: string) =>
  requests
    .filter((url) => url.pathname.endsWith(path))
    .map((url) => Object.fromEntries(url.searchParams))

const named = {
  id: '7',
  display_name: 'Seven',
  latin: null,
  localized: {},
  aliases: [],
  parents: [],
  sample_works: []
}

let wrapper: VueWrapper | undefined

const open = async (component: unknown, route: string) => {
  wrapper = (await mountSuspended(component as never, {
    route,
    shallow: false,
    global: {
      stubs: {
        FilterBar: true,
        GalgameOfficialCard: true,
        GalgameSeriesCard: true,
        GalgameTagCard: true,
        GalgameEngineCard: true,
        WebsiteCard: true,
        WebsiteModalWebsite: true
      }
    }
  })) as unknown as VueWrapper
  await flushPromises()
  return wrapper
}

const box = () => wrapper!.find('input').element as HTMLInputElement
const type = async (text: string) => {
  await wrapper!.find('input').setValue(text)
}
const pause = async (ms: number) => {
  await vi.advanceTimersByTimeAsync(ms)
  await flushPromises()
}
const shows = (name: string) => wrapper!.findAllComponents({ name }).length > 0
const loading = () =>
  wrapper!
    .findAllComponents({ name: 'KunLoading' })
    .some((one) => one.props('loading') || !one.vm.$slots.default)
const query = () => useRouter().currentRoute.value.query

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
  items = []
  status = 200
  held = undefined
  requests.length = 0
  vi.stubGlobal('fetch', async (input: Request | string) => {
    const url = new URL(
      typeof input === 'string' ? input : input.url,
      'http://localhost'
    )
    requests.push(url)
    await held
    return new Response(
      JSON.stringify({
        object: 'list',
        items,
        total: items.length || 300,
        next_cursor: null
      }),
      { status, headers: { 'content-type': 'application/json' } }
    )
  })
})

afterEach(() => {
  wrapper?.unmount()
  clearNuxtData()
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe.each([
  ['/companies', OfficialContainer, '/galgame/official', '100'],
  ['/tags', TagContainer, '/galgame/tag', '20'],
  ['/series', SeriesContainer, '/galgame/series', '100'],
  ['/traits', TraitSearch, '/galgame/trait', '30']
])('search on the list of %s', (path, component, route, limit) => {
  it('asks for the words in the URL, and for nothing else', async () => {
    await open(component, `${route}?q=soft`)
    expect(box().value).toBe('soft')
    expect(searches(path).filter((s) => 'q' in s)).toEqual([
      expect.objectContaining({ q: 'soft', limit })
    ])
  })

  it('puts the typed words in the URL and asks once', async () => {
    await open(component, route)
    requests.length = 0
    await type(' so')
    await pause(400)
    await type(' soft ')
    await pause(499)
    expect(query()).toEqual({})
    await pause(1)
    expect(query()).toEqual({ q: 'soft' })
    expect(searches(path).map(({ q }) => q)).toEqual(['soft'])
  })

  it('writes a first search within a second of steady typing', async () => {
    await open(component, route)
    for (const text of ['s', 'so', 'sof', 'soft']) {
      await type(text)
      await pause(300)
    }
    expect(query()).toEqual({ q: 'soft' })
  })

  it('says it is loading until the results are in', async () => {
    await open(component, `${route}?q=a`)
    expect(loading()).toBe(false)
    let answer = () => {}
    held = new Promise((resolve) => (answer = resolve))
    await type('soft')
    await pause(500)
    expect(loading()).toBe(true)
    answer()
    await pause(0)
    expect(loading()).toBe(false)
  })

  it('asks for nothing when the box is emptied', async () => {
    await open(component, `${route}?q=soft`)
    requests.length = 0
    await type('')
    await pause(500)
    expect(query()).toEqual({})
    expect(requests).toEqual([])
  })

  it.each(['soft%20', '%20soft', 'soft+'])(
    'reads %s as the words alone',
    async (words) => {
      await open(component, `${route}?q=${words}`)
      expect(box().value).toBe('soft')
      expect(loading()).toBe(false)
      expect(searches(path).flatMap(({ q }) => q ?? [])).toEqual(['soft'])
    }
  )

  it('takes a blank for no search', async () => {
    await open(component, `${route}?q=%20%20`)
    expect(box().value).toBe('')
    expect(searches(path).filter((s) => 'q' in s)).toEqual([])
  })
})

describe.each([
  ['/companies', OfficialContainer, '/galgame/official', 'GalgameOfficialCard'],
  ['/tags', TagContainer, '/galgame/tag', 'GalgameTagCard'],
  ['/series', SeriesContainer, '/galgame/series', 'GalgameSeriesCard']
])('the list of %s', (path, component, route, card) => {
  const paged = () => shows('KunPagination')
  const empty = () => shows('KunNull')

  it('has pages', async () => {
    await open(component, route)
    expect(paged()).toBe(true)
    expect(empty()).toBe(path === '/tags')
  })

  it('is drawn when nothing is searched', async () => {
    items = [named]
    await open(component, route)
    expect(wrapper!.findAllComponents({ name: card })).toHaveLength(1)
  })

  it('has no pages and says so when a search finds nothing', async () => {
    await open(component, `${route}?q=soft`)
    expect(paged()).toBe(false)
    expect(empty()).toBe(true)
  })

  it('is back at once, with no request to fail, when the box is emptied', async () => {
    await open(component, `${route}?q=soft`)
    status = 503
    held = new Promise(() => {})
    await type('')
    await pause(500)
    expect(wrapper!.text()).not.toContain('搜索结果')
    expect(paged()).toBe(true)
  })

  it('does not draw one search as the result of the next', async () => {
    items = [named]
    await open(component, `${route}?q=sev`)
    const cards = () => wrapper!.findAllComponents({ name: card }).length
    expect(cards()).toBe(1)
    held = new Promise(() => {})
    await type('eight')
    await pause(500)
    expect(cards()).toBe(0)
    expect(empty()).toBe(false)
    expect(loading()).toBe(true)
  })

  it('has no skeleton while only the list is still on its way', async () => {
    const answer = fetch
    vi.stubGlobal('fetch', (input: Request) => {
      const search = new URL(input.url).searchParams.has('q')
      return search ? answer(input) : new Promise(() => {})
    })
    items = [named]
    await open(component, `${route}?q=sev`)
    expect(wrapper!.findAllComponents({ name: card })).toHaveLength(1)
  })

  it('reads as page 1 while it shows a search', async () => {
    await open(component, `${route}?page=3`)
    const label = () => wrapper!.findComponent({ name: 'KunPageLabel' })
    expect(label().props('page')).toBe(3)
    await type('soft')
    await pause(500)
    expect(label().props('page')).toBe(1)
  })

  it('still shows the list, not an empty one, until the words are sent', async () => {
    await open(component, route)
    const before = empty()
    await type('soft')
    await pause(400)
    expect(empty()).toBe(before)
    expect(paged()).toBe(true)
  })
})

describe('the count above the list', () => {
  it('tells the companies and the series found from all of them', async () => {
    await open(OfficialContainer, '/galgame/official')
    expect(wrapper!.text()).toContain('总计 300 个会社')
    await type('soft')
    await pause(500)
    expect(wrapper!.text()).toContain('搜索结果: 0 个会社')
    expect(wrapper!.text()).not.toContain('总计')
    wrapper!.unmount()
    await open(SeriesContainer, '/galgame/series?q=soft')
    expect(wrapper!.text()).toContain('搜索结果: 0 个系列')
  })
})

describe('adult entries', () => {
  it.each([
    ['/tags', TagContainer, '/galgame/tag'],
    ['/series', SeriesContainer, '/galgame/series'],
    ['/traits', TraitSearch, '/galgame/trait']
  ])(
    'of %s are searched again when they are let in',
    async (path, component, route) => {
      const settings = usePersistSettingsStore()
      settings.showKUNGalgameContentLimit = 'sfw'
      await open(component, `${route}?q=soft`)
      settings.showKUNGalgameContentLimit = 'nsfw'
      await pause(0)
      const asked = searches(path).filter((s) => 'q' in s)
      settings.showKUNGalgameContentLimit = 'sfw'
      await pause(0)
      expect(asked.map((s) => s.include_nsfw)).toEqual(['false', 'true'])
    }
  )
})

describe('the trait search', () => {
  it('shows nothing before a search', async () => {
    await open(TraitSearch, '/galgame/trait')
    expect(loading()).toBe(false)
    expect(wrapper!.find('p').exists()).toBe(false)
  })

  it('is loading from the first letter', async () => {
    await open(TraitSearch, '/galgame/trait')
    await type('a')
    expect(loading()).toBe(true)
  })

  it('is not loading once the box is emptied', async () => {
    await open(TraitSearch, '/galgame/trait?q=a')
    await type('')
    expect(loading()).toBe(false)
  })

  it('lists what it found until the box has stayed empty', async () => {
    items = [{ ...named, character_count: 3 }]
    await open(TraitSearch, '/galgame/trait?q=sev')
    await type('')
    await pause(499)
    expect(wrapper!.text()).toContain('3 名角色')
    await pause(1)
    expect(wrapper!.text()).not.toContain('3 名角色')
    expect(wrapper!.find('p').exists()).toBe(false)
  })

  it.each([
    [200, '没有找到匹配的属性'],
    [500, '属性搜索没能完成']
  ])('after a %i says %s', async (code, text) => {
    status = code
    await open(TraitSearch, '/galgame/trait?q=a')
    expect(wrapper!.find('p').text()).toContain(text)
  })
})

describe('the results of the words in the URL', () => {
  it.each([
    [OfficialContainer, '/galgame/official', 'GalgameOfficialCard'],
    [TagContainer, '/galgame/tag', 'GalgameTagCard'],
    [SeriesContainer, '/galgame/series', 'GalgameSeriesCard']
  ])('are drawn as cards %#', async (component, route, card) => {
    items = [named]
    await open(component, `${route}?q=sev`)
    expect(wrapper!.findAllComponents({ name: card })).toHaveLength(1)
    expect(shows('KunNull')).toBe(false)
  })

  it('are drawn as links to the traits', async () => {
    items = [{ ...named, character_count: 3 }]
    await open(TraitSearch, '/galgame/trait?q=sev')
    expect(wrapper!.text()).toContain('3 名角色')
  })
})

describe('the page under a search', () => {
  it.each([
    ['/companies', OfficialContainer, '/galgame/official'],
    ['/tags', TagContainer, '/galgame/tag'],
    ['/series', SeriesContainer, '/galgame/series']
  ])(
    'is still there when %s is searched no more',
    async (path, component, route) => {
      await open(component, `${route}?page=3`)
      await type('soft')
      await pause(500)
      expect(query()).toEqual({ page: '3', q: 'soft' })
      await type('')
      await pause(500)
      expect(query()).toEqual({ page: '3' })
      expect(searches(path).flatMap((s) => s.page ?? [])).toEqual(['3'])
    }
  )

  it('asks for the first tags while Galgame of picked ones are paged', async () => {
    await open(TagContainer, '/galgame/tag?tag_ids=627&page=2')
    expect(searches('/tags').filter((s) => 'page' in s)).toEqual([
      expect.objectContaining({ page: '1', limit: '100' })
    ])
  })

  it('keeps the picked tags', async () => {
    await open(TagContainer, '/galgame/tag?tag_ids=627&page=2')
    await type('soft')
    await pause(500)
    expect(query()).toEqual({ tag_ids: '627', page: '2', q: 'soft' })
    expect(wrapper!.findComponent({ name: 'KunPageLabel' }).props('page')).toBe(
      2
    )
  })
})

describe('lists filtered in the browser', () => {
  const engine = (id: string, name: string) => ({
    object: 'engine',
    id,
    display_name: name,
    description: '',
    latin: null,
    localized: {},
    aliases: [name],
    catalog_work_count: Number(id),
    catalog_rater_count: 10 - Number(id),
    catalog_rated_work_count: 1
  })

  it('filters the engines by the words in the URL', async () => {
    items = [engine('1', 'KiriKiri'), engine('2', 'YU-RIS')]
    await open(EngineContainer, '/galgame/engine?q=kiri')
    expect(box().value).toBe('kiri')
    expect(wrapper!.text()).toContain('搜索结果: ')
    expect(
      wrapper!.findAllComponents({ name: 'GalgameEngineCard' })
    ).toHaveLength(1)
  })

  it('filters the engines at once and writes the words after the pause', async () => {
    items = [engine('1', 'KiriKiri'), engine('2', 'YU-RIS')]
    await open(EngineContainer, '/galgame/engine')
    await type('kiri')
    expect(
      wrapper!.findAllComponents({ name: 'GalgameEngineCard' })
    ).toHaveLength(1)
    expect(query()).toEqual({})
    await pause(500)
    expect(query()).toEqual({ q: 'kiri' })
  })

  it('keeps the order of the engines in the URL', async () => {
    items = [engine('1', 'KiriKiri'), engine('2', 'YU-RIS')]
    const order = () =>
      wrapper!
        .findAllComponents({ name: 'GalgameEngineCard' })
        .map((card) => (card.props('engine') as { id: number }).id)
    items.reverse()
    await open(EngineContainer, '/galgame/engine?sort=count')
    expect(order()).toEqual([2, 1])
    wrapper!
      .findComponent({ name: 'KunTab' })
      .vm.$emit('update:modelValue', 'popularity')
    await pause(0)
    expect(query()).toEqual({})
    expect(order()).toEqual([1, 2])
  })

  it('falls back to the popular engines for an order it does not know', async () => {
    items = [engine('2', 'YU-RIS'), engine('1', 'KiriKiri')]
    await open(EngineContainer, '/galgame/engine?sort=zzz')
    expect(
      wrapper!
        .findAllComponents({ name: 'GalgameEngineCard' })
        .map((card) => (card.props('engine') as { id: number }).id)
    ).toEqual([1, 2])
  })

  const website = (id: string, title: string) => ({
    object: 'website',
    id,
    title,
    description: '',
    host: `${id}.example`,
    state: 'open',
    score: 0,
    website_category: { object: 'website_category', id: '1' },
    label: 'all',
    slug: 'all'
  })
  const titles = () =>
    wrapper!
      .findAllComponents({ name: 'WebsiteCard' })
      .map((card) => (card.props('website') as { title: string }).title)

  it('filters the websites by the words in the URL', async () => {
    items = [website('1', 'Alpha'), website('2', 'Beta')]
    await open(WebsiteContainer, '/website?q=alp')
    expect(box().value).toBe('alp')
    expect(titles()).toEqual(['Alpha'])
  })

  it('filters the websites by what is typed, as back will filter them', async () => {
    items = [website('1', 'Alpha'), website('2', 'Beta')]
    await open(WebsiteContainer, '/website')
    await type(' BET ')
    expect(titles()).toEqual(['Beta'])
    await pause(500)
    expect(query()).toEqual({ q: 'BET' })
  })
})
