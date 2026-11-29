// @vitest-environment nuxt
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { mountSuspended } from '@nuxt/test-utils/runtime'
import { defineComponent, h, ref } from 'vue'
import { matchedRouteKey } from 'vue-router'
import { useRouter } from '#imports'
import { useSearchQuery } from './useSearchQuery'

let search: ReturnType<typeof useSearchQuery>
let wrapper: { unmount: () => void }
let options: Parameters<typeof useSearchQuery>[0]

const Probe = defineComponent({
  setup: () => {
    search = useSearchQuery(options)
    return () => h('div')
  }
})

const open = async (route: string) => {
  const record = ref(useRouter().resolve(route).matched.at(-1))
  wrapper = await mountSuspended(Probe, {
    route,
    global: { provide: { [matchedRouteKey as symbol]: record } }
  })
}
const pause = async (ms: number) => {
  await vi.advanceTimersByTimeAsync(ms)
  await flushPromises()
}
const query = () => useRouter().currentRoute.value.query

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
})

afterEach(() => {
  options = undefined
  wrapper.unmount()
  vi.useRealTimers()
})

describe('useSearchQuery', () => {
  it('starts from the words in the URL', async () => {
    await open('/website?q=soft')
    expect(search.keyword.value).toBe('soft')
    expect(search.q.value).toBe('soft')
  })

  it('replaces the entry, so back leaves the list', async () => {
    await open('/website')
    const push = vi.spyOn(useRouter(), 'push')
    search.keyword.value = 'soft'
    await pause(500)
    expect(query()).toEqual({ q: 'soft' })
    expect(push).not.toHaveBeenCalled()
    push.mockRestore()
  })

  it('leaves the rest of the query alone', async () => {
    await open('/website?page=3&q=a')
    search.keyword.value = 'b'
    await pause(500)
    expect(query()).toEqual({ page: '3', q: 'b' })
  })

  it('follows a link to the list without the words', async () => {
    await open('/website?q=soft')
    await useRouter().push('/website')
    await pause(0)
    expect(search.keyword.value).toBe('')
    await pause(1000)
    expect(query()).toEqual({})
  })

  it('follows a link away from the words and straight back', async () => {
    await open('/website?q=soft')
    await useRouter().push('/website')
    await pause(100)
    await useRouter().push('/website?q=soft')
    await pause(0)
    expect(search.keyword.value).toBe('soft')
  })

  it('writes nothing back when it only followed a link', async () => {
    await open('/website?q=soft')
    const replace = vi.spyOn(useRouter(), 'replace')
    await useRouter().push('/website?q=other')
    await pause(1000)
    expect(search.keyword.value).toBe('other')
    expect(replace).not.toHaveBeenCalled()
    replace.mockRestore()
  })

  it('leaves the URL as it is for words it already holds', async () => {
    await open('/website?q=soft')
    const replace = vi.spyOn(useRouter(), 'replace')
    search.keyword.value = 'soft '
    await pause(500)
    expect(replace).not.toHaveBeenCalled()
    replace.mockRestore()
  })

  it('empties the URL when what was written is still on its way', async () => {
    await open('/website')
    let go = () => {}
    const stop = useRouter().beforeEach(
      () => new Promise<void>((resolve) => (go = resolve))
    )
    search.keyword.value = 'so'
    await pause(500)
    stop()
    search.keyword.value = ''
    await pause(500)
    go()
    await pause(0)
    expect(query()).toEqual({})
  })

  it('follows back to words it wrote itself', async () => {
    await open('/website')
    search.keyword.value = 'soft'
    await pause(500)
    await useRouter().push('/website')
    await pause(500)
    await useRouter().push('/website?q=soft')
    await pause(0)
    expect(search.keyword.value).toBe('soft')
  })

  it('keeps what is typed while its own write is under way', async () => {
    await open('/website')
    let go = () => {}
    const stop = useRouter().beforeEach(
      () => new Promise<void>((resolve) => (go = resolve))
    )
    search.keyword.value = 'so'
    await pause(500)
    search.keyword.value = 'soft'
    stop()
    go()
    await pause(0)
    expect(query()).toEqual({ q: 'so' })
    expect(search.keyword.value).toBe('soft')
    await pause(500)
    expect(query()).toEqual({ q: 'soft' })
  })

  it('keeps the space being typed between two words', async () => {
    await open('/website')
    search.keyword.value = 'key '
    await pause(500)
    expect(query()).toEqual({ q: 'key' })
    expect(search.keyword.value).toBe('key ')
  })

  describe('while the next page is still loading', () => {
    let load = () => {}
    let fail = (_error: Error) => {}
    let removeRoute = () => {}
    let opened: Promise<unknown>

    const leave = async () => {
      removeRoute = useRouter().addRoute({
        path: '/slow',
        component: () =>
          new Promise((resolve, reject) => {
            load = () => resolve({ template: '<div />' })
            fail = reject
          })
      })
      await open('/website')
      search.keyword.value = 'soft'
      opened = useRouter()
        .push('/slow')
        .catch(() => {})
      await pause(500)
    }

    afterEach(() => removeRoute())

    it('does not cancel the navigation the reader asked for', async () => {
      await leave()
      load()
      await opened
      expect(useRouter().currentRoute.value.fullPath).toBe('/slow')
    })

    it('writes again when the page could not be opened and more is typed', async () => {
      await leave()
      fail(new Error('chunk'))
      await opened
      expect(query()).toEqual({})
      search.keyword.value = 'sof'
      await pause(100)
      search.keyword.value = 'soft'
      await pause(500)
      expect(query()).toEqual({ q: 'soft' })
    })
  })

  it('takes another key and sends the list back to its first page', async () => {
    options = { key: 'keywords', pageKey: 'page' }
    await open('/website?page=3&sort=new')
    search.keyword.value = 'soft'
    await pause(500)
    expect(query()).toEqual({ sort: 'new', keywords: 'soft' })
  })

  it('writes words not yet in the URL into the entry it leaves', async () => {
    await open('/website?page=3')
    const replace = vi.spyOn(useRouter().options.history, 'replace')
    search.keyword.value = 'soft '
    await pause(100)
    await useRouter().push('/')
    expect(replace).toHaveBeenCalledExactlyOnceWith('/website?page=3&q=soft')
    replace.mockRestore()
  })

  it('comes back to those words', async () => {
    await open('/website')
    search.keyword.value = 'soft'
    await pause(100)
    await useRouter().push('/')
    useRouter().back()
    await pause(0)
    expect(useRouter().currentRoute.value.fullPath).toBe('/website?q=soft')
  })

  it('leaves the entry alone when the URL already has the words', async () => {
    await open('/website?q=soft')
    const replace = vi.spyOn(useRouter().options.history, 'replace')
    await useRouter().push('/')
    expect(replace).not.toHaveBeenCalled()
    replace.mockRestore()
  })
})
